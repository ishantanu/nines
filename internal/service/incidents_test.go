package service_test

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
)

type incidentFixture struct {
	t   *testing.T
	svc *service.Service
	now time.Time
}

func newIncidentFixture(t *testing.T) *incidentFixture {
	t.Helper()
	f := &incidentFixture{t: t, svc: service.New(store.NewMemory(), nil), now: time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)}
	f.svc.Now = func() time.Time { return f.now }
	f.svc.IncidentsEnabled = true
	return f
}

// slo creates an SLO with critical and warning policies and a 1-hour window.
func (f *incidentFixture) slo(id string) {
	f.t.Helper()
	critical := model.Policy{Name: "fast-burn", Severity: "critical", ShortWindowSeconds: 300, LongWindowSeconds: 3600, BurnRate: 14.4, MinCoverage: 1}
	warning := model.Policy{Name: "slow-burn", Severity: "warning", ShortWindowSeconds: 600, LongWindowSeconds: 3600, BurnRate: 2, MinCoverage: 1}
	if err := f.svc.Create(context.Background(), model.SLO{ID: id, Project: "shop", Name: id, Service: "api", Target: 0.99, WindowSeconds: 3600, StepSeconds: 60, Policies: []model.Policy{critical, warning}}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *incidentFixture) journey(id string, slos ...string) {
	f.t.Helper()
	links := ""
	steps := ""
	for _, s := range slos {
		links += "    - {id: " + s + ", dimension: availability, required: true}\n"
		steps += s + ","
	}
	manifest := "apiVersion: nines.dev/v1alpha1\nkind: CriticalUserJourney\nmetadata: {name: " + id + ", project: shop}\nspec:\n  displayName: " + id + "\n  description: Buy.\n  owner: team\n  criticality: high\n  slos:\n" + links + "  steps:\n    - {id: buy, name: Buy, actor: user, sloRefs: [" + steps[:len(steps)-1] + "]}\n"
	d, err := model.ParseDefinition([]byte(manifest))
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err = f.svc.ApplyDefinition(context.Background(), d, 0); err != nil {
		f.t.Fatal(err)
	}
}

// alert sets a policy's alert phase, as the engine would, and reconciles.
func (f *incidentFixture) alert(id, policy string, firing bool) {
	f.t.Helper()
	at := f.now
	if err := f.svc.Store.Update(context.Background(), id, func(r *model.Record) error {
		if r.Alert.Policies == nil {
			r.Alert.Policies = map[string]model.AlertState{}
		}
		state := model.AlertState{Phase: "inactive", Policy: policy}
		if firing {
			state.Phase, state.FiringSince = "firing", &at
		}
		for _, p := range r.SLO.Policies {
			if p.Name == policy {
				state.Severity = p.Severity
			}
		}
		r.Alert.Policies[policy] = state
		return nil
	}); err != nil {
		f.t.Fatal(err)
	}
	if err := f.svc.ReconcileIncidents(context.Background(), id); err != nil {
		f.t.Fatal(err)
	}
}

// open opens an incident from a page that names the SLO, and returns it.
func (f *incidentFixture) open(slo string) service.IncidentView {
	f.t.Helper()
	sig := page("P-"+slo, true)
	sig.SLOs = []string{slo}
	if _, err := f.svc.IngestSignals(context.Background(), "pagerduty", []service.Signal{sig}); err != nil {
		f.t.Fatal(err)
	}
	return f.incidents()[0]
}

func (f *incidentFixture) incidents() []service.IncidentView {
	f.t.Helper()
	list, err := f.svc.ListIncidents(context.Background(), 50)
	if err != nil {
		f.t.Fatal(err)
	}
	return list
}

func TestCriticalAlertOpensOneIncidentAndWarningsDoNot(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	f.journey("purchase", "checkout")
	f.alert("checkout", "slow-burn", true)
	if len(f.incidents()) != 0 {
		t.Fatal("a warning alert opened an incident")
	}
	f.alert("checkout", "fast-burn", true)
	f.now = f.now.Add(time.Minute)
	f.alert("checkout", "fast-burn", true) // Reconciling again changes nothing.
	list := f.incidents()
	if len(list) != 1 {
		t.Fatalf("%d incidents", len(list))
	}
	i := list[0]
	if i.Source != "alert" || i.State != model.IncidentDetected || i.Revision != 1 || !i.OpenedAt.Equal(f.now.Add(-time.Minute)) {
		t.Fatalf("%+v", i.Incident)
	}
	// The revisions in force are recorded.
	if i.SLOs[0].ConfigRevision != 1 || i.SLOs[0].Policy != "fast-burn" || len(i.Journeys) != 1 || i.Journeys[0].ID != "purchase" || i.Journeys[0].Revision != 1 {
		t.Fatalf("%+v %+v", i.SLOs, i.Journeys)
	}
}

func TestOverlappingAlertsGroupByJourney(t *testing.T) {
	f := newIncidentFixture(t)
	for _, id := range []string{"checkout", "payments", "search"} {
		f.slo(id)
	}
	f.journey("purchase", "checkout", "payments")
	f.journey("browse", "search")
	f.alert("checkout", "fast-burn", true)
	f.alert("payments", "fast-burn", true)
	f.alert("search", "fast-burn", true)
	list := f.incidents()
	if len(list) != 2 {
		t.Fatalf("want one incident for purchase and one for browse, got %d", len(list))
	}
	for _, i := range list {
		if i.HasSLO("checkout") && (!i.HasSLO("payments") || len(i.Impact) != 2) {
			t.Fatal("alerts sharing a journey did not join one incident", i.SLOs)
		}
		if i.HasSLO("search") && len(i.SLOs) != 1 {
			t.Fatal("an unrelated alert joined", i.SLOs)
		}
	}
}

func TestFlappingAlertStaysOneIncident(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	f.alert("checkout", "fast-burn", true)
	for range 3 {
		f.now = f.now.Add(5 * time.Minute)
		f.alert("checkout", "fast-burn", false)
		if i := f.incidents()[0]; i.State != model.IncidentMonitoring || i.Firing() {
			t.Fatalf("cleared alert left %s", i.State)
		}
		f.now = f.now.Add(5 * time.Minute)
		f.alert("checkout", "fast-burn", true)
		if i := f.incidents()[0]; i.State != model.IncidentDetected || !i.Firing() {
			t.Fatalf("refired alert left %s", i.State)
		}
	}
	list := f.incidents()
	if len(list) != 1 || list[0].Revision != 7 {
		t.Fatalf("%d incidents at revision %d", len(list), list[0].Revision)
	}
}

// An incident closes itself once every alert has stayed clear for an hour;
// a burn after that opens a new one.
func TestIncidentClosesAfterAQuietHour(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	f.alert("checkout", "fast-burn", true)
	f.now = f.now.Add(10 * time.Minute)
	f.alert("checkout", "fast-burn", false)
	f.now = f.now.Add(59 * time.Minute)
	f.alert("checkout", "slow-burn", false)
	if i := f.incidents()[0]; i.State != model.IncidentMonitoring {
		t.Fatalf("closed after 59 quiet minutes: %s", i.State)
	}
	f.now = f.now.Add(time.Minute)
	f.alert("checkout", "slow-burn", false)
	i := f.incidents()[0]
	if i.State != model.IncidentResolved || i.ResolvedAt == nil || i.Timeline[len(i.Timeline)-1].Kind != "closed" {
		t.Fatalf("%s %v", i.State, i.Timeline)
	}
	f.alert("checkout", "fast-burn", true)
	if len(f.incidents()) != 2 {
		t.Fatal("a burn after closing did not open a new incident")
	}
}

// Links and action items are kept at a revision. An incident no SLO detected
// keeps the item to define one.
func TestIncidentLinksAndActionItems(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	ctx := context.Background()
	if _, err := f.svc.IngestSignals(ctx, "pagerduty", []service.Signal{page("P1", true)}); err != nil {
		t.Fatal(err)
	}
	i := f.incidents()[0]
	if len(i.ActionItems) != 1 || i.ActionItems[0].ID != v1.DefineSLOAction {
		t.Fatalf("%+v", i.ActionItems)
	}
	if _, err := f.svc.SaveIncidentLinks(ctx, i.ID, i.Revision, "ana", model.IncidentLinks{PostmortemPublished: true}); err == nil {
		t.Fatal("published without a postmortem link")
	}
	if _, err := f.svc.SaveIncidentLinks(ctx, i.ID, i.Revision, "ana", model.IncidentLinks{Postmortem: "https://user:pw@docs.example/pm"}); err == nil {
		t.Fatal("link with credentials accepted")
	}
	got, err := f.svc.SaveIncidentLinks(ctx, i.ID, i.Revision, "ana", model.IncidentLinks{Incident: i.Links.Incident, Postmortem: "https://docs.example/pm", PostmortemPublished: true})
	if err != nil || got.Timeline[len(got.Timeline)-1].Message != "The postmortem was published." {
		t.Fatal(got.Timeline, err)
	}
	if _, err = f.svc.SaveIncidentLinks(ctx, i.ID, i.Revision, "ben", model.IncidentLinks{}); !errors.Is(err, model.ErrRevisionConflict) {
		t.Fatal("stale links accepted", err)
	}
	if _, err = f.svc.SaveIncidentActionItems(ctx, i.ID, got.Revision, "ana", nil); err == nil {
		t.Fatal("the standing action item was removed")
	}
	items := []v1.ActionItem{
		{ID: v1.DefineSLOAction, Title: "Define an SLO", Kind: v1.ActionDetect, Done: true},
		{ID: "retry-budget", Title: "Cap retries", Kind: v1.ActionPrevent, Owner: "ana", Due: "2026-11-01", SLOs: []string{"checkout"}},
		{ID: "runbook", Title: "Write the runbook", Kind: v1.ActionMitigate, SLOs: []string{"checkout"}},
	}
	if _, err = f.svc.SaveIncidentActionItems(ctx, i.ID, got.Revision, "ana", append(items, v1.ActionItem{ID: "x", Title: "x", Kind: v1.ActionPrevent, SLOs: []string{"missing"}})); err == nil {
		t.Fatal("unknown SLO accepted")
	}
	if _, err = f.svc.SaveIncidentActionItems(ctx, i.ID, got.Revision, "ana", items); err != nil {
		t.Fatal(err)
	}
	open, err := f.svc.OpenActionItems(ctx, "checkout", "")
	if err != nil || len(open) != 2 || open[0].Item.ID != "retry-budget" || !open[0].Overdue || open[1].Overdue {
		t.Fatalf("%+v %v", open, err)
	}
	// The budget decision lists only the overdue one, with or without a policy.
	d, err := f.svc.ErrorBudgetDecision(ctx, "checkout", 0)
	if err != nil || len(d.OverdueActionItems) != 1 || d.OverdueActionItems[0].ID != "retry-budget" || d.OverdueActionItems[0].BurnID != i.ID || d.OverdueActionItems[0].Owner != "ana" {
		t.Fatalf("%+v %v", d.OverdueActionItems, err)
	}
}

// Impact uses the same arithmetic as status: bad events during the incident
// over the budget the window allowed at its end. Missing data is unknown.
func TestIncidentImpactMatchesStatusArithmetic(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	// One hour of 1000 requests a minute. 20 bad a minute for the last 10
	// minutes: the window allows 600 bad events, the incident had 200.
	var points []model.Point
	start := f.now.Add(-time.Hour)
	for m := 1; m <= 60; m++ {
		good := 1000.0
		if m > 50 {
			good = 980
		}
		points = append(points, model.Point{Time: start.Add(time.Duration(m) * time.Minute), Good: good, Total: 1000})
	}
	if err := f.svc.Ingest(context.Background(), "checkout", points); err != nil {
		t.Fatal(err)
	}
	declared := f.open("checkout")
	// Backdate the opening to the start of the bad minutes.
	f.now = f.now.Add(0)
	if err := f.svc.Store.(store.IncidentStore).UpdateIncidents(context.Background(), func(open []model.Incident) ([]model.Incident, error) {
		i := open[0]
		i.OpenedAt = start.Add(50 * time.Minute)
		i.Revision++
		return []model.Incident{i}, nil
	}); err != nil {
		t.Fatal(err)
	}
	v, err := f.svc.Incident(context.Background(), declared.ID)
	if err != nil {
		t.Fatal(err)
	}
	impact := v.Impact[0]
	if impact.BadEvents == nil || *impact.BadEvents != 200 || impact.BudgetConsumedFraction == nil || math.Abs(*impact.BudgetConsumedFraction-200.0/600) > 1e-9 {
		t.Fatalf("%+v", impact)
	}
	status, err := f.svc.Status(context.Background(), "checkout", f.now)
	if err != nil || math.Abs(*status.BudgetAllowed-600) > 1e-9 {
		t.Fatal("status disagrees on the budget", status.BudgetAllowed, err)
	}
	// A minute of missing data during the incident makes the impact unknown.
	if err := f.svc.Store.Update(context.Background(), "checkout", func(r *model.Record) error {
		delete(r.Points, start.Add(55*time.Minute).Unix())
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	v, _ = f.svc.Incident(context.Background(), declared.ID)
	// Bad events become a floor (missing minutes can only add more); the
	// budget fraction stays unknown because missing traffic shrinks the
	// budget too.
	if got := v.Impact[0]; got.BudgetConsumedFraction != nil || got.Reason != "1 of 10 intervals during the incident have no data" || !got.BadEventsAtLeast || got.BadEvents == nil || *got.BadEvents != 180 {
		t.Fatalf("%+v", got)
	}
}

// Impact starts when the bad intervals that led to the alert began, not when
// the alert fired, and timestamps are whole seconds.
func TestIncidentImpactStartsBeforeTheAlert(t *testing.T) {
	f := newIncidentFixture(t)
	f.now = f.now.Add(123456789 * time.Nanosecond)
	f.slo("checkout")
	start := f.now.Truncate(time.Minute).Add(-time.Hour)
	var points []model.Point
	for m := 1; m <= 60; m++ {
		good := 1000.0
		if m > 45 {
			good = 950 // 5% errors: well over the 1% the SLO allows.
		}
		points = append(points, model.Point{Time: start.Add(time.Duration(m) * time.Minute), Good: good, Total: 1000})
	}
	if err := f.svc.Ingest(context.Background(), "checkout", points); err != nil {
		t.Fatal(err)
	}
	fired := start.Add(52 * time.Minute)
	if err := f.svc.Store.Update(context.Background(), "checkout", func(r *model.Record) error {
		r.Alert.Policies = map[string]model.AlertState{"fast-burn": {Phase: "firing", Severity: "critical", FiringSince: &fired}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ReconcileIncidents(context.Background(), "checkout"); err != nil {
		t.Fatal(err)
	}
	v := f.incidents()[0]
	got := v.Impact[0]
	// Minutes 46-52 burned before the alert; minute 45 was healthy.
	if got.ImpactStartedAt == nil || !got.ImpactStartedAt.Equal(start.Add(45*time.Minute)) || !got.From.Equal(start.Add(45*time.Minute)) {
		t.Fatalf("impact start %v from %v", got.ImpactStartedAt, got.From)
	}
	if got.BadEvents == nil || *got.BadEvents != 15*50 {
		t.Fatalf("bad events %v", got.BadEvents)
	}
	f.alert("checkout", "fast-burn", false)
	v = f.incidents()[0]
	for _, e := range v.Timeline {
		if e.Time.Nanosecond() != 0 {
			t.Fatal("timeline time has sub-second precision", e.Time)
		}
	}
	if v.SLOs[0].ClearedAt == nil || v.SLOs[0].ClearedAt.Nanosecond() != 0 {
		t.Fatal("cleared time has sub-second precision")
	}
}

func TestIncidentsNeedTheGate(t *testing.T) {
	f := newIncidentFixture(t)
	f.svc.IncidentsEnabled = false
	f.slo("checkout")
	if err := f.svc.Store.Update(context.Background(), "checkout", func(r *model.Record) error {
		at := f.now
		r.Alert.Policies = map[string]model.AlertState{"fast-burn": {Phase: "firing", Severity: "critical", FiringSince: &at}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Evaluate(context.Background(), "checkout"); err != nil {
		t.Fatal(err)
	}
	if len(f.incidents()) != 0 {
		t.Fatal("incident opened with the feature off")
	}
}

func page(key string, firing bool) service.Signal {
	return service.Signal{Source: "alertmanager", Key: key, Firing: firing, Title: "Database primary unreachable", Severity: "critical", URL: "https://user:secret@alerts.example/x"}
}

// An alert from another tool opens an incident no SLO detected; repeats are
// no-ops, and resolution moves it to monitoring like an SLO alert.
func TestExternalAlertOpensAnIncidentNoSLODetected(t *testing.T) {
	f := newIncidentFixture(t)
	ctx := context.Background()
	results, err := f.svc.IngestSignals(ctx, "alertmanager-bot", []service.Signal{page("group-1", true)})
	if err != nil || results[0].Outcome != "opened" {
		t.Fatal(results, err)
	}
	v := f.incidents()[0]
	if v.Source != "external" || v.DetectedBySLO || v.State != model.IncidentDetected || len(v.Impact) != 0 {
		t.Fatalf("%+v", v)
	}
	if v.Signals[0].URL != "" {
		t.Fatal("a link with embedded credentials was kept", v.Signals[0].URL)
	}
	for range 3 {
		if results, _ = f.svc.IngestSignals(ctx, "alertmanager-bot", []service.Signal{page("group-1", true)}); results[0].Outcome != "unchanged" {
			t.Fatal("a repeated notification changed the incident", results)
		}
	}
	if results, _ = f.svc.IngestSignals(ctx, "alertmanager-bot", []service.Signal{page("group-1", false)}); results[0].Outcome != "updated" {
		t.Fatal(results)
	}
	if v = f.incidents()[0]; v.State != model.IncidentMonitoring || v.Revision != 2 || len(f.incidents()) != 1 {
		t.Fatalf("%s at revision %d", v.State, v.Revision)
	}
	warning := page("group-2", true)
	warning.Severity = "warning"
	if results, _ = f.svc.IngestSignals(ctx, "alertmanager-bot", []service.Signal{warning, page("group-3", false)}); results[0].Outcome == "opened" || results[1].Outcome == "opened" {
		t.Fatal("a warning or a resolved alert opened an incident", results)
	}
	if len(f.incidents()) != 1 {
		t.Fatal("unexpected incidents")
	}
}

// An external alert naming a journey groups with SLO burns on that journey.
func TestExternalAlertJoinsWithSLOBurnsOnItsJourney(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	f.journey("purchase", "checkout")
	sig := page("db", true)
	sig.Journeys = []string{"purchase"}
	if _, err := f.svc.IngestSignals(context.Background(), "alertmanager-bot", []service.Signal{sig}); err != nil {
		t.Fatal(err)
	}
	f.alert("checkout", "fast-burn", true)
	list := f.incidents()
	if len(list) != 1 || !list[0].HasSLO("checkout") || len(list[0].Signals) != 1 || len(list[0].Impact) != 1 {
		t.Fatalf("SLO burn did not join the external incident: %d incidents", len(list))
	}
	// It started from another tool, but an SLO now sees it too.
	if !list[0].DetectedBySLO {
		t.Fatal("an SLO alert fired, so the incident is detected by an SLO")
	}
	// It stays detected while either the SLO or the external alert fires.
	if _, err := f.svc.IngestSignals(context.Background(), "alertmanager-bot", []service.Signal{page("db", false)}); err != nil {
		t.Fatal(err)
	}
	if v := f.incidents()[0]; v.State != model.IncidentDetected {
		t.Fatal("moved to monitoring while an SLO alert still fires", v.State)
	}
}

// postmortemFixture is an SLO with a 99% target over one hour and a policy
// requiring a postmortem above a quarter of the budget: 1000 requests a minute
// allow 600 bad events an hour, so the threshold is 150.
func postmortemFixture(t *testing.T, badPerMinute []float64) (*incidentFixture, string) {
	t.Helper()
	f := newIncidentFixture(t)
	f.slo("checkout")
	ctx := context.Background()
	if err := f.svc.Store.Update(ctx, "checkout", func(r *model.Record) error {
		r.SLO.ErrorBudgetPolicy = &v1.ErrorBudgetPolicy{Owner: "team", RunbookURL: "https://runbooks.example/checkout", ReviewBelow: 0.5, PostmortemAbove: 0.25}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var points []model.Point
	start := f.now.Add(-time.Hour)
	for m := 1; m <= 60; m++ {
		bad := 0.0
		if n := m - (60 - len(badPerMinute)) - 1; n >= 0 {
			bad = badPerMinute[n]
		}
		points = append(points, model.Point{Time: start.Add(time.Duration(m) * time.Minute), Good: 1000 - bad, Total: 1000})
	}
	if err := f.svc.Ingest(ctx, "checkout", points); err != nil {
		t.Fatal(err)
	}
	declared := f.open("checkout")
	if err := f.svc.Store.(store.IncidentStore).UpdateIncidents(ctx, func(open []model.Incident) ([]model.Incident, error) {
		i := open[0]
		i.OpenedAt = start.Add(time.Duration(60-len(badPerMinute)) * time.Minute)
		i.Revision++
		return []model.Incident{i}, nil
	}); err != nil {
		t.Fatal(err)
	}
	return f, declared.ID
}

func TestPostmortemRequiredAboveThePolicyThreshold(t *testing.T) {
	for name, tc := range map[string]struct {
		bad      []float64
		required bool
	}{
		"below": {[]float64{50, 50, 49}, false},
		"at":    {[]float64{50, 50, 50}, false},
		"above": {[]float64{50, 50, 51}, true},
	} {
		t.Run(name, func(t *testing.T) {
			f, id := postmortemFixture(t, tc.bad)
			v, err := f.svc.Incident(context.Background(), id)
			if err != nil || v.PostmortemRequirement == nil {
				t.Fatal(v.PostmortemRequirement, err)
			}
			if v.PostmortemRequirement.Required != tc.required {
				t.Fatalf("required = %v at %v of the budget", v.PostmortemRequirement.Required, *v.Impact[0].BudgetConsumedFraction)
			}
			if tc.required && (v.PostmortemRequirement.Reasons[0].Threshold != 0.25 || v.PostmortemRequirement.Reasons[0].SLOID != "checkout") {
				t.Fatalf("%+v", v.PostmortemRequirement.Reasons)
			}
		})
	}
}

// An incident longer than the SLO's window can consume more than the window
// allows; it is measured against the budget at its end, and still required.
func TestPostmortemRequiredForAnIncidentSpanningTheWindow(t *testing.T) {
	bad := make([]float64, 60)
	for n := range bad {
		bad[n] = 12 // 720 bad in the hour: 1.2 of a 600 budget.
	}
	f, id := postmortemFixture(t, bad)
	v, _ := f.svc.Incident(context.Background(), id)
	if v.PostmortemRequirement == nil || !v.PostmortemRequirement.Required || *v.Impact[0].BudgetConsumedFraction <= 1 {
		t.Fatalf("%+v %v", v.PostmortemRequirement, v.Impact[0].BudgetConsumedFraction)
	}
}

// Required postmortems show in the SLO's budget decision until published, and
// missing data leaves the requirement unknown rather than satisfied.
func TestRequiredPostmortemsInTheBudgetDecision(t *testing.T) {
	f, id := postmortemFixture(t, []float64{100, 100})
	ctx := context.Background()
	d, err := f.svc.ErrorBudgetDecision(ctx, "checkout", 0)
	if err != nil || len(d.RequiredPostmortems) != 1 || d.RequiredPostmortems[0].BurnID != id || d.State == "" {
		t.Fatal(d.RequiredPostmortems, err)
	}
	v, _ := f.svc.Incident(ctx, id)
	saved, err := f.svc.SaveIncidentLinks(ctx, id, v.Revision, "ana", model.IncidentLinks{Postmortem: "https://docs.example/pm"})
	if err != nil {
		t.Fatal(err)
	}
	if d, _ = f.svc.ErrorBudgetDecision(ctx, "checkout", 0); len(d.RequiredPostmortems) != 1 {
		t.Fatal("a draft satisfied the requirement")
	}
	if _, err = f.svc.SaveIncidentLinks(ctx, id, saved.Revision, "ana", model.IncidentLinks{Postmortem: "https://docs.example/pm", PostmortemPublished: true}); err != nil {
		t.Fatal(err)
	}
	if d, _ = f.svc.ErrorBudgetDecision(ctx, "checkout", 0); len(d.RequiredPostmortems) != 0 {
		t.Fatal("still required after publishing", d.RequiredPostmortems)
	}
	v, _ = f.svc.Incident(ctx, id)
	if !v.PostmortemRequirement.Published || v.Timeline[len(v.Timeline)-1].Kind != "links_updated" {
		t.Fatal(v.PostmortemRequirement, v.Timeline)
	}
	// A gap in the data makes the requirement unknown, never satisfied.
	g, gid := postmortemFixture(t, []float64{100, 100, 100})
	if err := g.svc.Store.Update(ctx, "checkout", func(r *model.Record) error {
		delete(r.Points, g.now.Add(-time.Minute).Unix())
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	v, _ = g.svc.Incident(ctx, gid)
	if v.PostmortemRequirement.Required || len(v.PostmortemRequirement.Unknown) != 1 {
		t.Fatalf("%+v", v.PostmortemRequirement)
	}
}

// Impact ends when the alert cleared or the incident was mitigated, so an
// incident left open after recovery keeps the impact it had.
func TestIncidentImpactEndsWhenTheAlertClears(t *testing.T) {
	f, id := postmortemFixture(t, []float64{100, 100})
	ctx := context.Background()
	before, _ := f.svc.Incident(ctx, id)
	cleared := f.now
	if err := f.svc.Store.(store.IncidentStore).UpdateIncident(ctx, id, func(i *model.Incident) error {
		i.SLOs[0].Firing, i.SLOs[0].ClearedAt = false, &cleared
		i.Revision++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// A day later, with no data since, nobody resolved it.
	f.now = f.now.Add(24 * time.Hour)
	after, _ := f.svc.Incident(ctx, id)
	if after.Impact[0].BudgetConsumedFraction == nil || *after.Impact[0].BudgetConsumedFraction != *before.Impact[0].BudgetConsumedFraction || !after.Impact[0].To.Equal(cleared) {
		t.Fatalf("impact kept growing after the alert cleared: %+v", after.Impact[0])
	}
}

// A changed definition makes the requirement unknown rather than dropping it.
func TestPostmortemRequirementUnknownAfterADefinitionChange(t *testing.T) {
	f, id := postmortemFixture(t, []float64{100, 100})
	ctx := context.Background()
	if err := f.svc.Store.Update(ctx, "checkout", func(r *model.Record) error {
		r.SLO.Revision++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	v, _ := f.svc.Incident(ctx, id)
	if v.PostmortemRequirement == nil || v.PostmortemRequirement.Required || len(v.PostmortemRequirement.Unknown) != 1 {
		t.Fatalf("%+v", v.PostmortemRequirement)
	}
}

// A page that names an SLO whose alerts stayed quiet is a gap in alerting,
// not in coverage: its impact is measured, and it keeps an item to tune the
// SLO's alerts. A page no SLO covers keeps an item to define one.
func TestCoverageGapsKeepTheirOwnActionItem(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	silent := f.open("checkout")
	if silent.Coverage != "silent" || len(silent.Impact) != 1 || len(silent.ActionItems) != 1 || silent.ActionItems[0].ID != v1.TuneAlertsAction || silent.ActionItems[0].SLOs[0] != "checkout" {
		t.Fatalf("%s %+v %+v", silent.Coverage, silent.Impact, silent.ActionItems)
	}
	if _, err := f.svc.SaveIncidentActionItems(context.Background(), silent.ID, silent.Revision, "ana", nil); err == nil || !strings.Contains(err.Error(), "tune") {
		t.Fatal("the tune-alerts item was removed", err)
	}
	g := newIncidentFixture(t)
	if _, err := g.svc.IngestSignals(context.Background(), "pagerduty", []service.Signal{page("P9", true)}); err != nil {
		t.Fatal(err)
	}
	if u := g.incidents()[0]; u.Coverage != "uncovered" || u.ActionItems[0].ID != v1.DefineSLOAction {
		t.Fatalf("%s %+v", u.Coverage, u.ActionItems)
	}
	f.alert("checkout", "fast-burn", true)
	if c := f.incidents()[0].Coverage; c != "alerted" {
		t.Fatal("an SLO alert did not mark the burn alerted", c)
	}
}

// Workflows hear a burn open once and close once, after it is stored.
func TestBurnEventsReachWorkflows(t *testing.T) {
	f := newIncidentFixture(t)
	f.slo("checkout")
	var events []service.BurnEvent
	f.svc.OnBurnEvent = func(_ context.Context, e service.BurnEvent) { events = append(events, e) }
	f.alert("checkout", "fast-burn", true)
	f.alert("checkout", "fast-burn", true)
	f.now = f.now.Add(5 * time.Minute)
	f.alert("checkout", "fast-burn", false)
	f.now = f.now.Add(time.Hour)
	f.alert("checkout", "slow-burn", false)
	id := f.incidents()[0].ID
	if len(events) != 2 || events[0] != (service.BurnEvent{Kind: "burnOpened", Burn: id}) || events[1] != (service.BurnEvent{Kind: "burnClosed", Burn: id}) {
		t.Fatalf("%+v", events)
	}
	if _, err := f.svc.IngestSignals(context.Background(), "pagerduty", []service.Signal{page("P7", true)}); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[2].Kind != "burnOpened" {
		t.Fatalf("a page did not open a burn event: %+v", events)
	}
}
