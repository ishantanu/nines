package rules

import (
	"maps"
	"strconv"
	"strings"
	"testing"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
)

// Interval history is fenced by what is measured: a changed query starts new
// interval series, while an edit that keeps the measurement, such as a new
// target, keeps them, so coverage and burn alerts continue across the edit.
func TestIntervalHistoryFollowsTheMeasurementNotTheRevision(t *testing.T) {
	base := model.SLO{ID: "editable", Project: "p", Service: "api", Name: "API", Target: .99, WindowSeconds: 3600, StepSeconds: 60, GoodQuery: "vector(99)", TotalQuery: "vector(100)", Revision: 1, Policy: &model.Policy{ShortWindowSeconds: 300, LongWindowSeconds: 900, BurnRate: 4, MinCoverage: 0.8}}
	key := func(s model.SLO) (string, model.SLO) {
		group, err := GenerateOwned(s, "commerce", "stable-uid")
		if err != nil {
			t.Fatal(err)
		}
		var found string
		for _, rule := range group.Rules {
			switch {
			case strings.HasSuffix(rule.Record, ":interval"):
				if _, ok := rule.Labels["nines_revision"]; ok {
					t.Fatal("interval series carry the revision", rule.Labels)
				}
				found = rule.Labels["nines_measurement_key"]
			case rule.Record != "" && rule.Record != model.RuleOutputMetric:
				if rule.Labels["nines_revision"] != strconv.FormatInt(s.Revision, 10) {
					t.Fatal("window series lack the current revision", rule.Record, rule.Labels)
				}
			}
			if strings.Contains(rule.Expr, "nines:sli_good:interval{") && !strings.Contains(rule.Expr, `nines_measurement_key="`+MeasurementKey(s)+`"`) {
				t.Fatal("a window reads another measurement's intervals", rule.Expr)
			}
		}
		if found == "" {
			t.Fatal("no interval series")
		}
		return found, s
	}
	first, _ := key(base)

	retargeted := base
	retargeted.Revision, retargeted.Target, retargeted.Name = 2, 0.995, "API availability"
	if same, _ := key(retargeted); same != first {
		t.Fatal("a target and name edit started new interval history")
	}
	remeasured := base
	remeasured.Revision, remeasured.GoodQuery = 3, "vector(95)"
	if other, _ := key(remeasured); other == first {
		t.Fatal("a changed query kept the old interval history")
	}
	restepped := base
	restepped.Revision, restepped.StepSeconds = 4, 30
	if other, _ := key(restepped); other == first {
		t.Fatal("a changed step kept the old interval history")
	}
}

// Missing data is unknown, not silence: every SLO with burn alerts also gets
// an alert when its shortest window is mostly unmeasured or absent.
func TestMeasurementMissingAlert(t *testing.T) {
	s := model.SLO{ID: "checkout", Project: "p", Service: "api", Name: "Checkout", Target: .99, WindowSeconds: 86400, StepSeconds: 60, GoodQuery: "vector(99)", TotalQuery: "vector(100)", Revision: 1, Policies: []model.Policy{
		{Name: "fast", Severity: "critical", ShortWindowSeconds: 300, LongWindowSeconds: 3600, BurnRate: 14.4, MinCoverage: 0.8},
		{Name: "slow", Severity: "warning", ShortWindowSeconds: 1800, LongWindowSeconds: 21600, BurnRate: 6, MinCoverage: 0.8},
	}}
	group, err := GenerateOwned(s, "commerce", "uid")
	if err != nil {
		t.Fatal(err)
	}
	var missing *Rule
	for i := range group.Rules {
		if group.Rules[i].Alert == "NinesSLOMeasurementMissing" {
			missing = &group.Rules[i]
		}
	}
	if missing == nil {
		t.Fatal("no measurement-missing alert")
	}
	if !strings.Contains(missing.Expr, `window="300s"} < 0.5) or absent(`) || missing.For != "900s" || missing.Labels["severity"] != "warning" {
		t.Fatalf("%+v", *missing)
	}
	s.Policies = nil
	if group, err = GenerateOwned(s, "commerce", "uid"); err != nil {
		t.Fatal(err)
	}
	for _, r := range group.Rules {
		if r.Alert != "" {
			t.Fatal("an SLO without burn alerts got an alert", r.Alert)
		}
	}
}

// Alerts route on the SLO's service and owner, link the runbook, and keep one
// identity across edits: they evaluate the current revision without
// carrying it, so Alertmanager sees the same alert before and after.
func TestAlertsRouteAndKeepTheirIdentityAcrossEdits(t *testing.T) {
	s := model.SLO{ID: "checkout", Project: "p", Service: "checkout-api", Name: "Checkout", Target: .99, WindowSeconds: 86400, StepSeconds: 60, GoodQuery: "vector(99)", TotalQuery: "vector(100)", Revision: 4,
		ErrorBudgetPolicy: &v1.ErrorBudgetPolicy{Owner: "payments", RunbookURL: "https://runbooks.example/checkout"},
		Policies:          []model.Policy{{Name: "fast", Severity: "critical", ShortWindowSeconds: 300, LongWindowSeconds: 3600, BurnRate: 14.4, MinCoverage: 0.8}}}
	alerts := func(s model.SLO) map[string]Rule {
		group, err := GenerateOwned(s, "commerce", "uid")
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]Rule{}
		for _, r := range group.Rules {
			if r.Alert != "" {
				out[r.Alert] = r
			}
		}
		return out
	}
	before := alerts(s)
	for name, r := range before {
		if r.Labels["service"] != "checkout-api" || r.Labels["owner"] != "payments" || r.Annotations["runbook_url"] != "https://runbooks.example/checkout" {
			t.Fatalf("%s: %+v %+v", name, r.Labels, r.Annotations)
		}
		if _, ok := r.Labels["nines_revision"]; ok || !strings.Contains(r.Expr, `nines_revision="4"`) || !strings.HasPrefix(r.Expr, "max without (nines_revision, window) (") {
			t.Fatalf("%s identity: %+v %s", name, r.Labels, r.Expr)
		}
	}
	s.Revision, s.Target = 5, 0.995
	for name, r := range alerts(s) {
		if !maps.Equal(r.Labels, before[name].Labels) {
			t.Fatalf("%s changed identity across an edit: %v -> %v", name, before[name].Labels, r.Labels)
		}
	}
}
