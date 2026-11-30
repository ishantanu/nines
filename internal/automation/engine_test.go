package automation_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/automation"
	"github.com/ishantanu/nines/internal/investigation"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
)

type notifier struct {
	mu   sync.Mutex
	sent []automation.Notification
	fail int
}

func (n *notifier) Notify(_ context.Context, x automation.Notification) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.fail > 0 {
		n.fail--
		return errors.New("receiver unavailable")
	}
	n.sent = append(n.sent, x)
	return nil
}

type fixture struct {
	t        *testing.T
	now      time.Time
	svc      *service.Service
	reviews  *investigation.Service
	engine   *automation.Engine
	notifier *notifier
	ana, ben context.Context
}

func person(subject, name, role string) context.Context {
	return tenancy.WithPrincipal(context.Background(), tenancy.Principal{TenantID: "alpha", Role: role, Subject: subject, Name: name, Kind: "user"})
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, now: time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC), notifier: &notifier{}}
	st := store.NewMemory()
	f.svc = service.New(st, nil)
	f.svc.TenantID = "alpha"
	f.svc.Now = func() time.Time { return f.now }
	f.svc.IncidentsEnabled, f.svc.WorkflowsEnabled = true, true
	critical := model.Policy{Name: "fast-burn", Severity: "critical", ShortWindowSeconds: 300, LongWindowSeconds: 3600, BurnRate: 14.4, MinCoverage: 1}
	if err := f.svc.Create(context.Background(), model.SLO{ID: "checkout", Project: "shop", Name: "Checkout", Service: "api", Target: 0.99, WindowSeconds: 3600, StepSeconds: 60, Policies: []model.Policy{critical}}); err != nil {
		t.Fatal(err)
	}
	f.reviews = investigation.New(f.svc, investigation.NewMemory())
	f.reviews.AuthorizeRun = func(ctx context.Context, actor v1.InvestigationActor) error {
		return automation.AuthorizeWorkflow(ctx, f.svc, actor)
	}
	f.engine = &automation.Engine{Tenant: "alpha", Service: f.svc, Runs: st, Reviews: f.reviews, Notifier: f.notifier, Now: func() time.Time { return f.now }}
	f.svc.OnBurnEvent = f.engine.OnBurn
	f.ana, f.ben = person("u-ana", "Ana", "editor"), person("u-ben", "Ben", "editor")
	return f
}

// save applies a definition as Ana and approves it as Ben.
func (f *fixture) save(manifest string) {
	f.t.Helper()
	d, err := model.ParseDefinition([]byte(manifest))
	if err != nil {
		f.t.Fatal(err)
	}
	r, err := f.svc.ApplyDefinition(f.ana, d, 0)
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err = f.svc.ApproveAutomation(f.ben, d.Kind(), d.Metadata().Name, r.Revision, r.Digest, "Reviewed."); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) burn(firing bool) {
	f.t.Helper()
	at := f.now
	if err := f.svc.Store.Update(context.Background(), "checkout", func(r *model.Record) error {
		state := model.AlertState{Phase: "inactive", Policy: "fast-burn", Severity: "critical"}
		if firing {
			state.Phase, state.FiringSince = "firing", &at
		}
		r.Alert.Policies = map[string]model.AlertState{"fast-burn": state}
		return nil
	}); err != nil {
		f.t.Fatal(err)
	}
	if err := f.svc.ReconcileIncidents(context.Background(), "checkout"); err != nil {
		f.t.Fatal(err)
	}
}

// settle runs the engine and the review worker until nothing moves.
func (f *fixture) settle() {
	f.t.Helper()
	worker := investigation.Worker{Service: f.reviews}
	for range 40 {
		f.engine.Work(context.Background())
		if _, err := worker.WorkOne(context.Background()); err != nil {
			f.t.Fatal(err)
		}
		f.now = f.now.Add(5 * time.Second)
	}
}

func (f *fixture) runs() []v1.WorkflowRun {
	f.t.Helper()
	list, err := f.engine.Runs.WorkflowRuns(context.Background(), "", 50)
	if err != nil {
		f.t.Fatal(err)
	}
	return list
}

const triage = `apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: triage, project: shop}
spec:
  displayName: Triage checkout burns
  trigger:
    burnOpened: {slos: [checkout]}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: review
      runSkill: {skill: evidence-check, question: 'Is checkout within target?'}
    - id: approve
      if: {step: review, outcome: findings}
      requireApproval: {reason: Check the review before paging.}
    - id: follow-up
      addActionItem: {title: Review checkout alert thresholds, kind: detect, owner: payments}
    - id: tell
      notify: {message: Checkout triage finished.}
`

func steps(run v1.WorkflowRun) string {
	out := []string{}
	for _, s := range run.Steps {
		out = append(out, s.ID+"="+s.State)
	}
	return strings.Join(out, " ")
}

// A burn opens; the workflow captures evidence, runs a real review, waits
// for a person because the review reported something, then adds an action
// item to the burn and notifies the team.
func TestBurnRunsTheWorkflowEndToEnd(t *testing.T) {
	f := newFixture(t)
	f.save(triage)
	f.burn(true)
	f.burn(true)
	list := f.runs()
	if len(list) != 1 || list[0].Trigger.Kind != "burnOpened" || list[0].Revision != 1 || list[0].State != "queued" {
		t.Fatalf("%d runs: %+v", len(list), list)
	}
	f.settle()
	run := f.runs()[0]
	if run.State != "waiting_approval" || steps(run) != "evidence=succeeded review=succeeded approve=waiting_approval follow-up=pending tell=pending" {
		t.Fatalf("%s: %s %q", run.State, steps(run), run.Steps[1].Message)
	}
	if run.Steps[0].EvidenceDigest == "" || !run.Steps[1].Findings || run.Steps[1].Review == "" {
		t.Fatalf("%+v", run.Steps[:2])
	}
	review, err := f.reviews.Read(f.ana, run.Steps[1].Review)
	if err != nil || review.Scope.ResourceID != "checkout" {
		t.Fatal("the review is not readable by people", review, err)
	}
	workflow := tenancy.WithPrincipal(context.Background(), tenancy.Principal{TenantID: "alpha", Role: "editor", Subject: "workflow:triage", Kind: "workflow"})
	if _, err = f.engine.Approve(workflow, run.ID, "approve", run.Version, ""); err == nil {
		t.Fatal("a workflow approved its own step")
	}
	if _, err = f.engine.Approve(person("u-cy", "Cy", "viewer"), run.ID, "approve", run.Version, ""); err == nil {
		t.Fatal("a viewer approved a step")
	}
	if _, err = f.engine.Approve(f.ben, run.ID, "approve", run.Version-1, ""); !errors.Is(err, model.ErrRevisionConflict) {
		t.Fatal("a stale approval was accepted", err)
	}
	if _, err = f.engine.Approve(f.ben, run.ID, "approve", run.Version, "Looked at it."); err != nil {
		t.Fatal(err)
	}
	f.settle()
	run = f.runs()[0]
	if run.State != "succeeded" || run.Steps[2].ApprovedBy != "Ben" {
		t.Fatalf("%s: %s", run.State, steps(run))
	}
	burn, err := f.svc.Incident(context.Background(), run.Trigger.Burn)
	if err != nil {
		t.Fatal(err)
	}
	added := 0
	for _, a := range burn.ActionItems {
		if a.Title == "Review checkout alert thresholds" && a.Owner == "payments" && a.SLOs[0] == "checkout" {
			added++
		}
	}
	if added != 1 {
		t.Fatalf("action items: %+v", burn.ActionItems)
	}
	if len(f.notifier.sent) != 1 || f.notifier.sent[0].Message != "Checkout triage finished." || f.notifier.sent[0].Burn != run.Trigger.Burn {
		t.Fatalf("%+v", f.notifier.sent)
	}
}

// A step whose condition is not met is skipped; a failed step fails the run
// but later steps still run, and a delivery that keeps failing gives up.
func TestSkippedStepsAndFailures(t *testing.T) {
	f := newFixture(t)
	f.notifier.fail = 100
	f.save(strings.Replace(triage, "outcome: findings", "outcome: failed", 1))
	f.burn(true)
	for range 10 {
		f.settle()
		f.now = f.now.Add(10 * time.Minute)
	}
	run := f.runs()[0]
	if run.State != "failed" || run.Steps[2].State != "skipped" || run.Steps[3].State != "succeeded" || run.Steps[4].State != "failed" || run.Steps[4].Attempts != 5 {
		t.Fatalf("%s: %s %+v", run.State, steps(run), run.Steps[4])
	}
}

// Only an approved revision runs, a team skill needs an approved revision
// too, and runs pin what was active when they started.
func TestOnlyApprovedRevisionsRun(t *testing.T) {
	f := newFixture(t)
	d, _ := model.ParseDefinition([]byte(triage))
	if _, err := f.svc.ApplyDefinition(f.ana, d, 0); err != nil {
		t.Fatal(err)
	}
	f.burn(true)
	if len(f.runs()) != 0 {
		t.Fatal("an unapproved workflow ran")
	}
	if _, err := f.engine.StartManual(f.ben, "triage", "", []string{"checkout"}, nil); err == nil {
		t.Fatal("an unapproved workflow started by hand")
	}
	skill := `apiVersion: nines.dev/v1beta1
kind: Skill
metadata: {name: checkout-skill, project: shop}
spec:
  displayName: Checkout skill
  scopeKinds: [ServiceLevelObjective]
  tools: [read_context]
  instructions: Cite the digest.
`
	sd, _ := model.ParseDefinition([]byte(skill))
	if _, err := f.svc.ApplyDefinition(f.ana, sd, 0); err != nil {
		t.Fatal(err)
	}
	g := newFixture(t)
	if _, err := g.svc.ApplyDefinition(g.ana, sd, 0); err != nil {
		t.Fatal(err)
	}
	g.save(strings.Replace(strings.Replace(triage, "skill: evidence-check", "skill: checkout-skill", 1), "name: triage", "name: team", 1))
	if _, err := g.engine.StartManual(g.ben, "team", "", []string{"checkout"}, nil); err == nil || !strings.Contains(err.Error(), "no approved revision") {
		t.Fatal("a workflow ran an unapproved team skill", err)
	}
}

// Started by hand, a team skill without a model fails its step with a
// clear reason, and the run reports the failure.
func TestManualRunAndTeamSkillWithoutAModel(t *testing.T) {
	f := newFixture(t)
	f.save(`apiVersion: nines.dev/v1beta1
kind: Skill
metadata: {name: checkout-skill, project: shop}
spec:
  displayName: Checkout skill
  scopeKinds: [ServiceLevelObjective]
  tools: [read_context]
  instructions: Cite the digest.
`)
	f.save(`apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: weekly, project: shop}
spec:
  displayName: Weekly review
  trigger:
    schedule: {cron: "0 9 * * 1", slos: [checkout]}
  steps:
    - id: review
      runSkill: {skill: checkout-skill, question: 'How is checkout doing this week?'}
`)
	if _, err := f.engine.StartManual(person("u-ag", "Agent", "agent"), "weekly", "", []string{"checkout"}, nil); err == nil {
		t.Fatal("an agent started a workflow")
	}
	run, err := f.engine.StartManual(f.ben, "weekly", "", []string{"checkout"}, nil)
	if err != nil || run.Skills[0].Name != "checkout-skill" || run.Trigger.StartedBy != "Ben" {
		t.Fatal(run, err)
	}
	f.settle()
	run = f.runs()[0]
	if run.State != "failed" || !strings.Contains(run.Steps[0].Message, "No model is configured") {
		t.Fatalf("%s: %+v", run.State, run.Steps[0])
	}
}

// A schedule starts one run for its minute, however often the engine ticks.
func TestScheduleStartsOneRunPerMinute(t *testing.T) {
	f := newFixture(t)
	f.save(`apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: weekly, project: shop}
spec:
  displayName: Weekly evidence
  trigger:
    schedule: {cron: "0 9 * * 1", slos: [checkout]}
  steps:
    - id: evidence
      captureEvidence: {}
`)
	f.engine.Tick(context.Background())
	f.engine.Tick(context.Background())
	if list := f.runs(); len(list) != 1 || list[0].Trigger.Kind != "schedule" {
		t.Fatalf("%+v", list)
	}
	f.now = f.now.Add(time.Minute)
	f.engine.Tick(context.Background())
	if len(f.runs()) != 1 {
		t.Fatal("the schedule fired outside its minute")
	}
	f.settle()
	if run := f.runs()[0]; run.State != "succeeded" {
		t.Fatalf("%s: %s", run.State, steps(run))
	}
}

// A cancelled run stops; what it already did stays done.
func TestCancel(t *testing.T) {
	f := newFixture(t)
	f.save(triage)
	f.burn(true)
	f.settle()
	run := f.runs()[0]
	if _, err := f.engine.Cancel(person("u-cy", "Cy", "viewer"), run.ID, run.Version); err == nil {
		t.Fatal("a viewer cancelled a run")
	}
	run, err := f.engine.Cancel(f.ben, run.ID, run.Version)
	if err != nil || run.State != "cancelled" || run.Steps[0].State != "succeeded" || run.Steps[2].State != "skipped" {
		t.Fatalf("%v %s", err, steps(run))
	}
	f.settle()
	if again := f.runs()[0]; again.State != "cancelled" {
		t.Fatal("a cancelled run resumed")
	}
}
