package rules

import (
	"maps"
	"strings"
	"testing"

	"github.com/ishantanu/nines/internal/model"
)

func TestSLOLinkNeedsAnAbsoluteSafeOrigin(t *testing.T) {
	for publicURL, want := range map[string]string{
		"https://nines.example":         "https://nines.example/tenants/commerce/slos/checkout%20api",
		"https://nines.example/":        "https://nines.example/tenants/commerce/slos/checkout%20api",
		"https://example.com/nines":     "https://example.com/nines/tenants/commerce/slos/checkout%20api",
		"http://127.0.0.1:8080":         "http://127.0.0.1:8080/tenants/commerce/slos/checkout%20api",
		"http://localhost:8080":         "http://localhost:8080/tenants/commerce/slos/checkout%20api",
		"":                              "",
		"http://nines.example":          "",
		"https://user:pw@nines.example": "",
		"https://nines.example?x=1":     "",
		"nines.example":                 "",
		"javascript:alert(1)":           "",
	} {
		if got := SLOLink(publicURL, "commerce", "checkout api"); got != want {
			t.Errorf("SLOLink(%q) = %q, want %q", publicURL, got, want)
		}
	}
}

// The link is an annotation on alerts only: recordings, labels and
// expressions, and so measurement and alert identity, are unchanged.
func TestLinkedAnnotatesAlertsOnly(t *testing.T) {
	s := model.SLO{ID: "checkout", Project: "p", Service: "checkout-api", Name: "Checkout", Target: .99, WindowSeconds: 86400, StepSeconds: 60, GoodQuery: "vector(99)", TotalQuery: "vector(100)", Revision: 4,
		Policies: []model.Policy{{Name: "fast", Severity: "critical", ShortWindowSeconds: 300, LongWindowSeconds: 3600, BurnRate: 14.4, MinCoverage: 0.8}}}
	plain, err := Generate(s, "commerce")
	if err != nil {
		t.Fatal(err)
	}
	link := "https://nines.example/tenants/commerce/slos/checkout"
	linked := Linked(plain, link)
	if len(linked.Rules) != len(plain.Rules) {
		t.Fatalf("rule count changed: %d -> %d", len(plain.Rules), len(linked.Rules))
	}
	alerts := 0
	for n, r := range linked.Rules {
		before := plain.Rules[n]
		if r.Expr != before.Expr || r.Record != before.Record || r.Alert != before.Alert || !maps.Equal(r.Labels, before.Labels) {
			t.Fatalf("rule %d changed beyond its annotations: %+v -> %+v", n, before, r)
		}
		if r.Alert == "" {
			if _, ok := r.Annotations[SLOLinkAnnotation]; ok {
				t.Fatalf("recording %s carries a link", r.Record)
			}
			continue
		}
		alerts++
		if r.Annotations[SLOLinkAnnotation] != link || r.Annotations["summary"] != before.Annotations["summary"] {
			t.Fatalf("%s annotations: %v", r.Alert, r.Annotations)
		}
		if _, ok := before.Annotations[SLOLinkAnnotation]; ok {
			t.Fatal("Linked changed the group it was given")
		}
	}
	if alerts < 2 {
		t.Fatalf("expected burn and missing-measurement alerts, got %d", alerts)
	}
	for _, bad := range []string{"", "http://nines.example/x", "https://nines.example/x?y=1"} {
		for _, r := range Linked(plain, bad).Rules {
			if _, ok := r.Annotations[SLOLinkAnnotation]; ok {
				t.Fatalf("an invalid link %q was added", bad)
			}
		}
	}
}

func TestManagerPlanLinksAlertsWhenConfigured(t *testing.T) {
	s := fixture()
	target := map[string]Target{"production": {Kind: "prometheus", Connection: "production", QueryURL: "http://127.0.0.1:9", Directory: t.TempDir(), Namespace: "nines"}}
	plain, err := (&Manager{Tenant: "commerce", Targets: target}).Plan(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.YAML, SLOLinkAnnotation) {
		t.Fatal("a plan without a public URL links alerts")
	}
	m := &Manager{Tenant: "commerce", Targets: target, Link: func(s model.SLO) string { return SLOLink("https://nines.example", "commerce", s.ID) }}
	linked, err := m.Plan(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(linked.YAML, "slo_url: https://nines.example/tenants/commerce/slos/"+s.ID) || linked.Digest == plain.Digest {
		t.Fatalf("linked plan:\n%s", linked.YAML)
	}
}
