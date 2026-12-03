// Package rules generates tenant/connection-scoped Prometheus recording rules.
package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/promqlvalidate"
	"github.com/ishantanu/nines/internal/tenancy"
)

type Rule struct {
	Record      string            `json:"record,omitempty" yaml:"record,omitempty"`
	Alert       string            `json:"alert,omitempty" yaml:"alert,omitempty"`
	Expr        string            `json:"expr" yaml:"expr"`
	For         string            `json:"for,omitempty" yaml:"for,omitempty"`
	Labels      map[string]string `json:"labels" yaml:"labels"`
	Annotations map[string]string `json:"annotations,omitempty" yaml:"annotations,omitempty"`
}
type Group struct {
	Name     string `json:"name" yaml:"name"`
	Interval string `json:"interval" yaml:"interval"`
	Rules    []Rule `json:"rules" yaml:"rules"`
}
type File struct {
	Groups []Group `json:"groups" yaml:"groups"`
}

func ConnectionID(s model.SLO) string {
	if s.Source == "" {
		return "primary"
	}
	return s.Source
}
func Generate(s model.SLO, tenant string) (Group, error) { return generate(s, tenant, "") }

// GenerateOwned isolates an operator resource's intermediate recordings as well
// as its ownership labels, including when a dataset has several ruler namespaces.
func GenerateOwned(s model.SLO, tenant, uid string) (Group, error) {
	if uid == "" || len(uid) > 128 {
		return Group{}, model.Invalid("a bounded resource UID is required")
	}
	return generate(s, tenant, uid)
}
func generate(s model.SLO, tenant, ownerUID string) (Group, error) {
	group, err := compile(s, tenant, ownerUID)
	if err != nil {
		return Group{}, err
	}
	group = withOutputMarker(group, s, tenant, ownerUID)
	if err := validateExpressions(group); err != nil {
		return Group{}, err
	}
	return group, nil
}

// Validate every final expression, including compiler-produced window and alert
// expressions, before a caller can export or deploy the group.
func validateExpressions(group Group) error {
	for _, rule := range group.Rules {
		name := rule.Record
		if name == "" {
			name = rule.Alert
		}
		if _, err := promqlvalidate.InstantVector(rule.Expr); err != nil {
			return model.Invalid("generated rule %s: %v", name, err)
		}
	}
	return nil
}

func compile(s model.SLO, tenant, ownerUID string) (Group, error) {
	if s.QueryLanguage != "" && s.QueryLanguage != "promql" {
		return Group{}, model.Invalid("recording rule generation requires PromQL; this provider does not support rule deployment")
	}
	if err := s.Validate(); err != nil {
		return Group{}, err
	}
	if !tenancy.ValidID(tenant) {
		return Group{}, model.Invalid("tenant is required for recording rules")
	}
	if !s.HasQueries() {
		return Group{}, model.Invalid("recording rules require both interval-count queries")
	}
	if s.ProviderWindow != nil {
		return generateWindows(s, tenant, ownerUID)
	}
	connection := ConnectionID(s)
	hash := sha256.Sum256([]byte(tenant + "/" + connection))
	g := Group{Name: "nines-" + s.ID + "-" + hex.EncodeToString(hash[:5]), Interval: fmt.Sprintf("%ds", s.StepSeconds)}
	base := map[string]string{"nines_managed": "true", "nines_tenant": tenant, "nines_source": connection, "nines_slo": s.ID, "nines_revision": strconv.FormatInt(model.ConfigRevision(s), 10)}
	if ownerUID != "" {
		base["nines_resource_uid"] = ownerUID
	}
	labels := func(window int64) map[string]string {
		x := map[string]string{}
		for k, v := range base {
			x[k] = v
		}
		if window > 0 {
			x["window"] = fmt.Sprintf("%ds", window)
		}
		return x
	}
	selector := fmt.Sprintf("nines_tenant=%q,nines_source=%q,nines_slo=%q,nines_resource_uid=%q,nines_revision=%q", tenant, connection, s.ID, ownerUID, strconv.FormatInt(model.ConfigRevision(s), 10))
	add := func(name, expr string, window int64) {
		g.Rules = append(g.Rules, Rule{Record: name, Expr: expr, Labels: labels(window)})
	}
	// Interval series are the history every window is computed from. They
	// are keyed on what they measure, not on the SLO revision, so an edit
	// that keeps the measurement, such as a new target or name, keeps their
	// history and coverage. Window series below carry the revision and are
	// recomputed from the intervals at every evaluation.
	measured := MeasurementKey(s)
	intervalLabels := map[string]string{"nines_measurement_key": measured}
	for k, v := range base {
		if k != "nines_revision" {
			intervalLabels[k] = v
		}
	}
	intervals := fmt.Sprintf("nines_tenant=%q,nines_source=%q,nines_slo=%q,nines_resource_uid=%q,nines_measurement_key=%q", tenant, connection, s.ID, ownerUID, measured)
	addInterval := func(name, expr string) {
		g.Rules = append(g.Rules, Rule{Record: name, Expr: expr, Labels: intervalLabels})
	}
	// Both interval series are present only when both input expressions return
	// data. Queries must each return one aggregated interval-count series.
	// Evaluate source counts on the same completed UTC intervals as collection.
	// Group schedules have a fractional phase and can coincide with in-flight
	// scrapes. A one-step delayed, step-aligned subquery avoids inconsistent
	// numerator/denominator guards and keeps each count interval disjoint.
	stable := func(query string) string {
		return fmt.Sprintf("last_over_time((%s)[%ds:%ds] offset %ds)", query, s.StepSeconds, s.StepSeconds, s.StepSeconds)
	}
	// Printing parsed expressions removes comments safely before nesting them in
	// larger expressions. A trailing comment must not swallow generated syntax.
	good, err := promqlvalidate.InstantVector(s.GoodQuery)
	if err != nil {
		return Group{}, model.Invalid("goodQuery: %v", err)
	}
	total, err := promqlvalidate.InstantVector(s.TotalQuery)
	if err != nil {
		return Group{}, model.Invalid("totalQuery: %v", err)
	}
	goodQuery, totalQuery := stable(good.String()), stable(total.String())
	goodValue := "sum((" + goodQuery + "))"
	totalValue := "sum((" + totalQuery + "))"
	validInput := fmt.Sprintf("(count((%s)) == 1) and (count((%s)) == 1) and (%s >= 0) and (%s >= %s) and (%s <= 1e18) and ((%s == 0) or (%s >= 1e-9))", goodQuery, totalQuery, goodValue, totalValue, goodValue, totalValue, totalValue, totalValue)
	goodExpr := goodValue + " and on() (" + validInput + ")"
	totalExpr := totalValue + " and on() (" + validInput + ")"
	if b := s.BadInterval; b != nil {
		// Record judged intervals instead of events, exactly as model.ClassifyInterval
		// does: 1 when the interval has enough events, and good when its error
		// ratio is at most the configured rate. Unjudged intervals record 0 so
		// coverage still counts every observed step.
		if b.Throughput() {
			// Throughput: every valid interval is judged; it is good when it
			// recorded at least minGoodEvents good events.
			least := strconv.FormatFloat(b.MinGoodEvents, 'g', -1, 64)
			goodExpr = fmt.Sprintf("(%s >= bool %s) and on() (%s)", goodValue, least, validInput)
			totalExpr = fmt.Sprintf("(%s >= bool 0) and on() (%s)", totalValue, validInput)
		} else {
			floor := strconv.FormatFloat(model.JudgingFloor(b.MinEvents), 'g', -1, 64)
			rate := strconv.FormatFloat(b.ErrorRate, 'g', -1, 64)
			judged := fmt.Sprintf("(%s >= bool %s)", totalValue, floor)
			goodExpr = fmt.Sprintf("(%s * (((%s - %s) / %s) <= bool %s)) and on() (%s)", judged, totalValue, goodValue, totalValue, rate, validInput)
			totalExpr = fmt.Sprintf("%s and on() (%s)", judged, validInput)
		}
	}
	addInterval("nines:sli_good:interval", goodExpr)
	addInterval("nines:sli_total:interval", totalExpr)
	add("nines:slo_target:ratio", "vector("+strconv.FormatFloat(s.Target, 'g', -1, 64)+")", 0)
	windows := []int64{s.WindowSeconds}
	for _, p := range s.AlertPolicies() {
		windows = append(windows, p.ShortWindowSeconds, p.LongWindowSeconds)
	}
	seen := map[int64]bool{}
	for _, window := range windows {
		if seen[window] {
			continue
		}
		seen[window] = true
		// Aggregations drop the interval key, so window series carry only
		// the labels added below.
		good := fmt.Sprintf("sum(sum_over_time(nines:sli_good:interval{%s}[%ds] offset %ds))", intervals, window, s.StepSeconds)
		total := fmt.Sprintf("sum(sum_over_time(nines:sli_total:interval{%s}[%ds] offset %ds))", intervals, window, s.StepSeconds)
		valid := fmt.Sprintf(" and (%s > 0) and (%s >= 0) and (%s <= %s)", total, good, good, total)
		ratio := fmt.Sprintf("(%s / %s)%s", good, total, valid)
		burn := fmt.Sprintf("((%s - %s) / %s / %s)%s", total, good, total, strconv.FormatFloat(1-s.Target, 'g', -1, 64), valid)
		add("nines:sli:ratio", ratio, window)
		add("nines:slo_burn_rate:ratio", burn, window)
		coverage := fmt.Sprintf("sum(count_over_time(nines:sli_good:interval{%s}[%ds] offset %ds)) / %d", intervals, window, s.StepSeconds, window/s.StepSeconds)
		add("nines:slo_coverage:ratio", coverage, window)
		add("nines:slo_events:total", total, window)
		add("nines:slo_budget_remaining:ratio", "1 - ("+burn+")", window)
	}
	for _, p := range s.AlertingPolicies() {
		join := " on(nines_tenant,nines_source,nines_slo,nines_resource_uid,nines_revision) "
		expr := fmt.Sprintf("(nines:slo_burn_rate:ratio{%s,window=%q} >= %g) and%s(nines:slo_burn_rate:ratio{%s,window=%q} >= %g) and%s(nines:slo_coverage:ratio{%s,window=%q} >= %g) and%s(nines:slo_coverage:ratio{%s,window=%q} >= %g)", selector, fmt.Sprintf("%ds", p.ShortWindowSeconds), p.BurnRate, join, selector, fmt.Sprintf("%ds", p.LongWindowSeconds), p.BurnRate, join, selector, fmt.Sprintf("%ds", p.ShortWindowSeconds), p.MinCoverage, join, selector, fmt.Sprintf("%ds", p.LongWindowSeconds), p.MinCoverage)
		if p.MinEvents > 0 {
			for _, window := range []int64{p.ShortWindowSeconds, p.LongWindowSeconds} {
				expr += fmt.Sprintf(" and%s(nines:slo_events:total{%s,window=%q} >= %g)", join, selector, fmt.Sprintf("%ds", window), p.MinEvents)
			}
		}
		if p.Confidence > 0 {
			// Same threshold the engine applies: P + z*sqrt(P*(1-P)/N), per window.
			errorRate := strconv.FormatFloat(p.BurnRate*(1-s.Target), 'g', -1, 64)
			z := strconv.FormatFloat(model.ZScore(p.Confidence), 'g', -1, 64)
			for _, window := range []int64{p.ShortWindowSeconds, p.LongWindowSeconds} {
				expr += fmt.Sprintf(" and%s((nines:slo_burn_rate:ratio{%s,window=%q} * %s) >%s(%s + %s * sqrt(%s * (1 - %s) / nines:slo_events:total{%s,window=%q})))", join, selector, fmt.Sprintf("%ds", window), strconv.FormatFloat(1-s.Target, 'g', -1, 64), join, errorRate, z, errorRate, errorRate, selector, fmt.Sprintf("%ds", window))
			}
		}
		alertLabels := labels(0)
		if p.Name != "" {
			alertLabels["nines_policy"] = p.Name
		}
		if p.Severity != "" {
			alertLabels["severity"] = p.Severity
		}
		g.Rules = append(g.Rules, Rule{Alert: "NinesSLOBurnRate", Expr: alertExpr(expr), For: fmt.Sprintf("%ds", p.ForSeconds), Labels: routed(alertLabels, s), Annotations: annotated(s, map[string]string{"summary": "SLO " + s.ID + " exceeds both burn-rate thresholds", "description": "Tenant " + tenant + ", connection " + connection + ". Requires sufficient coverage and nonzero traffic."})})
	}
	if policies := s.AlertingPolicies(); len(policies) > 0 {
		// Missing data is unknown, never silence: when the shortest alert
		// window has less than half its intervals, or none at all, say so.
		// A new or remeasured SLO fills that window long before the alert's
		// waiting time ends.
		shortest := policies[0].ShortWindowSeconds
		for _, p := range policies[1:] {
			shortest = min(shortest, p.ShortWindowSeconds)
		}
		coverage := fmt.Sprintf("nines:slo_coverage:ratio{%s,window=%q}", selector, fmt.Sprintf("%ds", shortest))
		missing := labels(0)
		missing["severity"] = "warning"
		g.Rules = append(g.Rules, Rule{
			Alert:  "NinesSLOMeasurementMissing",
			Expr:   alertExpr(fmt.Sprintf("(%s < 0.5) or absent(%s)", coverage, coverage)),
			For:    fmt.Sprintf("%ds", max(int64(900), 3*shortest)),
			Labels: routed(missing, s),
			Annotations: annotated(s, map[string]string{
				"summary":     "SLO " + s.ID + " is not being measured",
				"description": "Tenant " + tenant + ", connection " + connection + ". Fewer than half of the last " + fmt.Sprintf("%ds", shortest) + " of intervals were recorded, so burn alerts cannot fire. Check the queries, the scrape target and rule evaluation.",
			}),
		})
	}
	return g, nil
}

// alertExpr drops the revision and window from what an alert fires with, so
// an alert keeps one identity in Alertmanager across SLO edits and its
// pending or firing state carries over.
func alertExpr(expr string) string {
	return "max without (nines_revision, window) (" + expr + ")"
}

// routed adds the labels Alertmanager routes on: the SLO's service and, when
// its error budget policy names one, the owner.
func routed(l map[string]string, s model.SLO) map[string]string {
	delete(l, "nines_revision")
	if s.Service != "" {
		l["service"] = s.Service
	}
	if p := s.ErrorBudgetPolicy; p != nil && p.Owner != "" {
		l["owner"] = p.Owner
	}
	return l
}

// annotated links the runbook the error budget policy names.
func annotated(s model.SLO, a map[string]string) map[string]string {
	if p := s.ErrorBudgetPolicy; p != nil && p.RunbookURL != "" {
		a["runbook_url"] = p.RunbookURL
	}
	return a
}

// MeasurementKey identifies what an SLO's interval series measure: its
// connection, queries, step and interval judging. Edits that keep these,
// such as a new target, window or name, keep the same interval history.
func MeasurementKey(s model.SLO) string {
	b, _ := json.Marshal(struct {
		Source      string `json:"source"`
		Good, Total string
		StepSeconds int64
		BadInterval any `json:"badInterval,omitempty"`
	}{ConnectionID(s), s.GoodQuery, s.TotalQuery, s.StepSeconds, s.BadInterval})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:6])
}
func Owned(g Group, tenant, source, slo string) bool {
	if len(g.Rules) == 0 {
		return false
	}
	for _, r := range g.Rules {
		if r.Labels["nines_managed"] != "true" || r.Labels["nines_tenant"] != tenant || r.Labels["nines_source"] != source || r.Labels["nines_slo"] != slo {
			return false
		}
	}
	return true
}

// DurationSeconds accepts human-friendly d/w plus Go h/m/s notation.
func DurationSeconds(value string) (int64, error) {
	if value == "" {
		return 0, model.Invalid("duration is required")
	}
	var seconds int64
	for len(value) > 0 {
		n := 0
		for n < len(value) && value[n] >= '0' && value[n] <= '9' {
			n++
		}
		if n == 0 || n == len(value) {
			return 0, model.Invalid("use whole durations such as 28d, 1h30m or 60s")
		}
		v, err := strconv.ParseInt(value[:n], 10, 64)
		if err != nil {
			return 0, model.Invalid("invalid duration")
		}
		unit := value[n]
		mult := int64(0)
		switch unit {
		case 'w':
			mult = 604800
		case 'd':
			mult = 86400
		case 'h':
			mult = 3600
		case 'm':
			mult = 60
		case 's':
			mult = 1
		default:
			return 0, model.Invalid("unsupported duration unit")
		}
		if v > int64(365*86400)/mult || seconds > 365*86400-v*mult {
			return 0, model.Invalid("duration exceeds one year")
		}
		seconds += v * mult
		value = value[n+1:]
	}
	return seconds, nil
}
