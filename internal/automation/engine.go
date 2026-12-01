// Package automation runs tenant Workflows: it starts runs from their
// triggers and executes their steps durably.
//
// A run pins the workflow revision that was active when its trigger fired,
// and the revision of each team skill it uses. Runs live in the tenant's
// store; a worker leases one run at a time, so replicas never execute the
// same step twice, and every step is safe to retry. Nothing a model returns
// is trusted: a skill's review is recorded as findings for people to read,
// and only people approve.
package automation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/observability"
	rm "github.com/ishantanu/nines/internal/reviewmodel"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
	"github.com/ishantanu/nines/reviewskills"
)

// Reviews is the review runner a runSkill step uses.
type Reviews interface {
	Create(ctx context.Context, in v1.CreateInvestigation) (v1.Investigation, error)
	CreateRun(ctx context.Context, id string, in v1.CreateInvestigationRun) (v1.InvestigationRun, error)
	ReadRun(ctx context.Context, review, id string) (v1.InvestigationRun, error)
}

// Notification is what a notify step sends.
type Notification struct {
	ID       string
	Tenant   string
	Workflow string
	Run      string
	Step     string
	Burn     string
	Message  string
	At       time.Time
}

// Notifier delivers a notify step's event to the tenant's workflow webhook.
type Notifier interface {
	Notify(ctx context.Context, n Notification) error
}

// Engine runs one tenant's workflows.
type Engine struct {
	Tenant   string
	Service  *service.Service
	Runs     store.WorkflowRunStore
	Reviews  Reviews
	Notifier Notifier
	// Model returns the tenant's review model, if one is configured; skill
	// evaluations use it.
	Model func() rm.Model
	Now   func() time.Time
	Log   *slog.Logger

	mu       sync.Mutex
	baseline map[string]string // workflow/SLO -> last budget state seen
}

const (
	lease       = time.Minute
	maxAttempts = 5
	evidenceMax = 64 << 10
)

var errNoRun = errors.New("no run to execute")

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now().UTC().Truncate(time.Second)
	}
	return time.Now().UTC().Truncate(time.Second)
}

func (e *Engine) log() *slog.Logger {
	if e.Log != nil {
		return e.Log
	}
	return slog.Default()
}

type active struct {
	name, displayName string
	revision          int64
	digest            string
	spec              v1.WorkflowSpec
}

func (e *Engine) activeWorkflows(ctx context.Context) ([]active, error) {
	list, err := e.Service.Automations(ctx, v1.WorkflowKind)
	if err != nil {
		return nil, err
	}
	out := []active{}
	for _, r := range list {
		if r.Active == nil {
			continue
		}
		b, err := json.Marshal(r.Active.Manifest)
		if err != nil {
			return nil, err
		}
		var w v1.Workflow
		if err = json.Unmarshal(b, &w); err != nil {
			return nil, err
		}
		out = append(out, active{name: r.Name, displayName: w.Spec.DisplayName, revision: r.Active.Revision, digest: r.Active.Digest, spec: w.Spec})
	}
	return out, nil
}

// pinSkills records the active revision of each team skill the workflow
// runs. A skill with no approved revision stops the run from starting.
func (e *Engine) pinSkills(ctx context.Context, spec v1.WorkflowSpec) ([]v1.PinnedSkill, error) {
	out := []v1.PinnedSkill{}
	for _, s := range spec.Steps {
		if s.RunSkill == nil || slices.Contains(model.BuiltinReviewSkills, s.RunSkill.Skill) || slices.ContainsFunc(out, func(p v1.PinnedSkill) bool { return p.Name == s.RunSkill.Skill }) {
			continue
		}
		revs, err := e.Service.AutomationRevisions(ctx, v1.SkillKind, s.RunSkill.Skill)
		if err != nil {
			return nil, fmt.Errorf("skill %s: %w", s.RunSkill.Skill, err)
		}
		pinned := false
		for _, r := range revs {
			if r.Approval != nil {
				out = append(out, v1.PinnedSkill{Name: r.Name, Revision: r.Revision, Digest: r.Digest})
				pinned = true
				break
			}
		}
		if !pinned {
			return nil, model.Invalid("skill %s has no approved revision", s.RunSkill.Skill)
		}
	}
	return out, nil
}

func stepAction(s v1.WorkflowStep) string {
	switch {
	case s.CaptureEvidence != nil:
		return "captureEvidence"
	case s.RunSkill != nil:
		return "runSkill"
	case s.RequireApproval != nil:
		return "requireApproval"
	case s.AddActionItem != nil:
		return "addActionItem"
	case s.Notify != nil:
		return "notify"
	}
	return ""
}

func (e *Engine) start(ctx context.Context, w active, trigger v1.WorkflowRunTrigger) (v1.WorkflowRun, bool, error) {
	skills, err := e.pinSkills(ctx, w.spec)
	if err != nil {
		return v1.WorkflowRun{}, false, err
	}
	now := e.now()
	run := v1.WorkflowRun{ID: model.NewID(), Workflow: w.name, Revision: w.revision, Digest: w.digest, Trigger: trigger, State: "queued", Spec: w.spec, Skills: skills, CreatedAt: now, UpdatedAt: now}
	for _, s := range w.spec.Steps {
		run.Steps = append(run.Steps, v1.WorkflowRunStep{ID: s.ID, Action: stepAction(s), State: "pending"})
	}
	return e.Runs.CreateWorkflowRun(ctx, run)
}

// StartManual starts a workflow's active revision by hand. A burn gives the
// run the same context as if that burn had triggered it.
func (e *Engine) StartManual(ctx context.Context, name, burn string, slos, journeys []string) (v1.WorkflowRun, error) {
	p, ok := tenancy.FromContext(ctx)
	if !ok || (p.Role != "owner" && p.Role != "editor") {
		return v1.WorkflowRun{}, model.Invalid("starting a workflow needs the owner or editor role")
	}
	list, err := e.activeWorkflows(ctx)
	if err != nil {
		return v1.WorkflowRun{}, err
	}
	for _, w := range list {
		if w.name != name {
			continue
		}
		trigger := v1.WorkflowRunTrigger{Kind: "manual", EventKey: "manual:" + model.NewID(), SLOs: slos, Journeys: journeys, StartedBy: displayName(p)}
		if burn != "" {
			view, err := e.Service.Incident(ctx, burn)
			if err != nil {
				return v1.WorkflowRun{}, model.Invalid("burn %s not found", burn)
			}
			trigger.Burn = burn
			trigger.SLOs, trigger.Journeys = burnSLOs(view), burnJourneys(view)
		}
		if err = idsKnown(ctx, e.Service, trigger.SLOs, trigger.Journeys); err != nil {
			return v1.WorkflowRun{}, err
		}
		run, _, err := e.start(ctx, w, trigger)
		return run, err
	}
	return v1.WorkflowRun{}, model.Invalid("workflow %s has no approved revision to run", name)
}

func displayName(p tenancy.Principal) string {
	if p.Name != "" {
		return p.Name
	}
	return p.Subject
}

func idsKnown(ctx context.Context, svc *service.Service, slos, journeys []string) error {
	if len(slos) > 20 || len(journeys) > 20 {
		return model.Invalid("name at most 20 SLOs and 20 journeys")
	}
	for _, id := range slos {
		if _, err := svc.Store.Read(ctx, id); err != nil {
			return model.Invalid("unknown SLO %s", id)
		}
	}
	for _, id := range journeys {
		if svc.Journeys == nil {
			return model.Invalid("journeys are not available")
		}
		if _, err := svc.Journeys.JourneyRevision(ctx, id, 0); err != nil {
			return model.Invalid("unknown journey %s", id)
		}
	}
	return nil
}

func burnSLOs(v service.IncidentView) []string {
	out := []string{}
	for _, s := range v.SLOs {
		out = append(out, s.ID)
	}
	return out
}

func burnJourneys(v service.IncidentView) []string {
	out := []string{}
	for _, j := range v.Journeys {
		out = append(out, j.ID)
	}
	return out
}

func intersects(filter, have []string) bool {
	if len(filter) == 0 {
		return true
	}
	for _, x := range filter {
		if slices.Contains(have, x) {
			return true
		}
	}
	return false
}

// OnBurn starts the workflows whose burn trigger matches a burn that opened
// or closed. One burn event starts at most one run per workflow.
func (e *Engine) OnBurn(ctx context.Context, ev service.BurnEvent) {
	list, err := e.activeWorkflows(ctx)
	if err != nil {
		e.log().Warn("workflow triggers unavailable", "error_class", observability.ErrorClass(err))
		return
	}
	view, err := e.Service.Incident(ctx, ev.Burn)
	if err != nil {
		e.log().Warn("burn for workflow trigger unavailable", "error_class", observability.ErrorClass(err))
		return
	}
	slos, journeys := burnSLOs(view), burnJourneys(view)
	for _, w := range list {
		filter := w.spec.Trigger.BurnOpened
		if ev.Kind == "burnClosed" {
			filter = w.spec.Trigger.BurnClosed
		}
		if filter == nil || !intersects(filter.SLOs, slos) || !intersects(filter.Journeys, journeys) || (len(filter.Coverage) > 0 && !slices.Contains(filter.Coverage, view.Coverage)) {
			continue
		}
		trigger := v1.WorkflowRunTrigger{Kind: ev.Kind, EventKey: ev.Kind + ":" + ev.Burn, Burn: ev.Burn, SLOs: slos, Journeys: journeys}
		if _, _, err := e.start(ctx, w, trigger); err != nil {
			e.log().Warn("workflow run not started", "workflow", w.name, "error_class", observability.ErrorClass(err))
		}
	}
}

// Tick fires schedule and budget-state triggers for the minute at now.
func (e *Engine) Tick(ctx context.Context) {
	now := e.now()
	minute := now.Truncate(time.Minute)
	list, err := e.activeWorkflows(ctx)
	if err != nil {
		e.log().Warn("workflow triggers unavailable", "error_class", observability.ErrorClass(err))
		return
	}
	for _, w := range list {
		t := w.spec.Trigger
		if t.Schedule != nil {
			c, err := model.ParseCron(t.Schedule.Cron)
			if err == nil && cronMatches(c, minute) {
				trigger := v1.WorkflowRunTrigger{Kind: "schedule", EventKey: "schedule:" + minute.Format(time.RFC3339), SLOs: t.Schedule.SLOs, Journeys: t.Schedule.Journeys}
				if _, _, err := e.start(ctx, w, trigger); err != nil {
					e.log().Warn("workflow run not started", "workflow", w.name, "error_class", observability.ErrorClass(err))
				}
			}
		}
		if t.BudgetState != nil {
			e.budgetTick(ctx, w, minute)
		}
	}
}

func cronMatches(c model.Cron, t time.Time) bool {
	return c.Minute[t.Minute()] && c.Hour[t.Hour()] && c.Day[t.Day()] && c.Month[int(t.Month())] && c.Weekday[int(t.Weekday())]
}

// budgetTick starts a run when an SLO's error budget decision enters one of
// the trigger's states. The first observation after a start only sets the
// baseline, so a restart does not fire for a state that was already there.
func (e *Engine) budgetTick(ctx context.Context, w active, minute time.Time) {
	slos := w.spec.Trigger.BudgetState.SLOs
	if len(slos) == 0 {
		objectives, err := e.Service.Store.List(ctx)
		if err != nil {
			return
		}
		for _, o := range objectives {
			slos = append(slos, o.ID)
		}
	}
	for _, id := range slos {
		d, err := e.Service.ErrorBudgetDecision(ctx, id, 0)
		if err != nil {
			continue
		}
		key := w.name + "/" + id
		e.mu.Lock()
		if e.baseline == nil {
			e.baseline = map[string]string{}
		}
		previous, seen := e.baseline[key]
		e.baseline[key] = d.State
		e.mu.Unlock()
		if !seen || previous == d.State || !slices.Contains(w.spec.Trigger.BudgetState.States, d.State) {
			continue
		}
		trigger := v1.WorkflowRunTrigger{Kind: "budgetState", EventKey: "budget:" + id + ":" + previous + ">" + d.State + ":" + minute.Format(time.RFC3339), SLOs: []string{id}, Message: fmt.Sprintf("%s went from %s to %s.", id, strings.ReplaceAll(previous, "_", " "), strings.ReplaceAll(d.State, "_", " "))}
		if _, _, err := e.start(ctx, w, trigger); err != nil {
			e.log().Warn("workflow run not started", "workflow", w.name, "error_class", observability.ErrorClass(err))
		}
	}
}

// Work executes runs until none is ready.
func (e *Engine) Work(ctx context.Context) {
	for ctx.Err() == nil {
		if err := e.workOne(ctx); err != nil {
			if !errors.Is(err, errNoRun) {
				e.log().Warn("workflow step not executed", "error_class", observability.ErrorClass(err))
			}
			return
		}
	}
}

// Run starts runs from schedules and budget states every minute and
// executes ready runs every few seconds, until ctx ends.
func (e *Engine) Run(ctx context.Context) {
	work := time.NewTicker(3 * time.Second)
	tick := time.NewTicker(time.Minute)
	defer work.Stop()
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			e.Tick(ctx)
		case <-work.C:
			e.Work(ctx)
		}
	}
}

func (e *Engine) workOne(ctx context.Context) error {
	run, ok, err := e.Runs.ClaimWorkflowRun(ctx, e.now(), lease)
	if err != nil {
		return err
	}
	if !ok {
		return errNoRun
	}
	ctx, span := otel.Tracer("reliability.platform/automation").Start(ctx, "workflow.run", trace.WithAttributes(attribute.String("nines.tenant", e.Tenant), attribute.String("workflow", run.Workflow), attribute.String("workflow.run", run.ID)))
	defer span.End()
	next, leaseUntil := e.advance(e.as(ctx, run), run)
	_, err = e.Runs.UpdateWorkflowRun(ctx, next, leaseUntil)
	if err == nil && next.State != run.State && terminal(next.State) {
		observability.WorkflowRunFinished(ctx, e.Tenant, run.Trigger.Kind, next.State, e.now().Sub(run.CreatedAt))
	}
	return err
}

// as runs a step as the workflow itself: an editor that is not a person,
// so it can record findings and action items but never approve.
func (e *Engine) as(ctx context.Context, run v1.WorkflowRun) context.Context {
	return tenancy.WithPrincipal(ctx, tenancy.Principal{TenantID: e.Tenant, Role: "editor", Subject: "workflow:" + run.Workflow, Kind: "workflow", Name: "Workflow " + run.Workflow})
}

func terminal(state string) bool {
	return state == "succeeded" || state == "failed" || state == "cancelled"
}

func outcome(s v1.WorkflowRunStep) string {
	if s.State == "succeeded" && s.Findings {
		return "findings"
	}
	return s.State
}

func (e *Engine) finishStep(ctx context.Context, s *v1.WorkflowRunStep, state, message string) {
	now := e.now()
	s.State, s.FinishedAt = state, &now
	if message != "" {
		s.Message = message
	}
	started := now
	if s.StartedAt != nil {
		started = *s.StartedAt
	}
	observability.WorkflowStepFinished(ctx, e.Tenant, s.Action, state, now.Sub(started))
}

// advance executes the next unfinished step, or finishes the run. It returns
// the run to store and the lease to keep: zero releases the run so the next
// pass can pick it up at once; a later time waits before retrying.
func (e *Engine) advance(ctx context.Context, run v1.WorkflowRun) (v1.WorkflowRun, time.Time) {
	run.UpdatedAt = e.now()
	if run.State == "queued" {
		run.State = "running"
	}
	index := -1
	for n, s := range run.Steps {
		if s.State == "pending" || s.State == "running" {
			index = n
			break
		}
	}
	if index < 0 {
		run.State = "succeeded"
		for _, s := range run.Steps {
			if s.State == "failed" {
				run.State = "failed"
			}
		}
		return run, time.Time{}
	}
	step := &run.Steps[index]
	def := run.Spec.Steps[index]
	if step.State == "pending" && def.If != nil {
		for _, earlier := range run.Steps[:index] {
			if earlier.ID == def.If.Step && outcome(earlier) != def.If.Outcome {
				e.finishStep(ctx, step, "skipped", fmt.Sprintf("Skipped: %s did not end with %s.", earlier.ID, def.If.Outcome))
				return run, time.Time{}
			}
		}
	}
	if step.StartedAt == nil {
		now := e.now()
		step.StartedAt = &now
	}
	switch {
	case def.CaptureEvidence != nil:
		e.captureEvidence(ctx, run, step)
	case def.RunSkill != nil:
		return run, e.runSkill(ctx, run, step, def.RunSkill)
	case def.RequireApproval != nil:
		step.State = "waiting_approval"
		step.Message = "Waiting for an owner or editor to approve."
		if def.RequireApproval.Reason != "" {
			step.Message = "Waiting for approval: " + def.RequireApproval.Reason
		}
		run.State = "waiting_approval"
	case def.AddActionItem != nil:
		return run, e.addActionItem(ctx, run, step, def.AddActionItem)
	case def.Notify != nil:
		return run, e.notify(ctx, run, step, def.Notify)
	}
	return run, time.Time{}
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// captureEvidence records the burn and the status of each SLO in the run's
// context, under a digest.
func (e *Engine) captureEvidence(ctx context.Context, run v1.WorkflowRun, step *v1.WorkflowRunStep) {
	evidence := map[string]any{"capturedAt": e.now()}
	if run.Trigger.Burn != "" {
		if view, err := e.Service.Incident(ctx, run.Trigger.Burn); err == nil {
			evidence["burn"] = view
		}
	}
	statuses := map[string]any{}
	for _, id := range run.Trigger.SLOs {
		if snap, err := e.Service.Status(ctx, id, time.Time{}); err == nil {
			statuses[id] = snap
		} else {
			statuses[id] = map[string]string{"error": "status unavailable"}
		}
	}
	evidence["slos"] = statuses
	evidence["journeys"] = run.Trigger.Journeys
	b, err := json.Marshal(evidence)
	if err != nil || len(b) > evidenceMax {
		e.finishStep(ctx, step, "failed", "The evidence is too large to capture.")
		return
	}
	step.EvidenceDigest = digest(b)
	what := fmt.Sprintf("%d SLOs", len(statuses))
	if len(statuses) == 1 {
		what = "1 SLO"
	}
	if run.Trigger.Burn != "" {
		what += " and the burn"
	}
	e.finishStep(ctx, step, "succeeded", "Captured "+what+".")
}

func shortID(parts ...string) string {
	return digest([]byte(strings.Join(parts, "/")))[:20]
}

func (e *Engine) skillFor(ctx context.Context, run v1.WorkflowRun, name string) (v1.ReviewSkillRef, *v1.ReviewSkill, error) {
	if slices.Contains(model.BuiltinReviewSkills, name) {
		var best *v1.ReviewSkill
		for _, s := range reviewskills.Catalog() {
			if s.Metadata.Name == name && (best == nil || s.Metadata.Version > best.Metadata.Version) {
				s := s
				best = &s
			}
		}
		if best == nil {
			return v1.ReviewSkillRef{}, nil, fmt.Errorf("built-in skill %s unavailable", name)
		}
		return reviewskills.Ref(*best), nil, nil
	}
	for _, p := range run.Skills {
		if p.Name != name {
			continue
		}
		revs, err := e.Service.AutomationRevisions(ctx, v1.SkillKind, name)
		if err != nil {
			return v1.ReviewSkillRef{}, nil, err
		}
		for _, r := range revs {
			if r.Revision != p.Revision || r.Digest != p.Digest {
				continue
			}
			b, _ := json.Marshal(r.Manifest)
			var k v1.Skill
			if err = json.Unmarshal(b, &k); err != nil {
				return v1.ReviewSkillRef{}, nil, err
			}
			compiled, err := reviewskills.FromTeam(name, r.Revision, k.Spec)
			if err != nil {
				return v1.ReviewSkillRef{}, nil, err
			}
			return reviewskills.Ref(compiled), &compiled, nil
		}
	}
	return v1.ReviewSkillRef{}, nil, fmt.Errorf("skill %s was not pinned when the run started", name)
}

// runSkill opens a review of the run's first SLO (or journey) and runs the
// skill on it, then waits for that run to end. The review keeps the
// captured evidence and the skill's output; the step records a summary.
func (e *Engine) runSkill(ctx context.Context, run v1.WorkflowRun, step *v1.WorkflowRunStep, def *v1.RunSkillStep) time.Time {
	if e.Reviews == nil {
		e.finishStep(ctx, step, "failed", "Reliability reviews are not available on this server.")
		return time.Time{}
	}
	if step.Review == "" {
		ref, team, err := e.skillFor(ctx, run, def.Skill)
		if err != nil {
			e.finishStep(ctx, step, "failed", err.Error())
			return time.Time{}
		}
		scope, err := e.scope(ctx, run)
		if err != nil {
			e.finishStep(ctx, step, "failed", err.Error())
			return time.Time{}
		}
		skill, err := reviewSkill(ref, team)
		if err != nil {
			e.finishStep(ctx, step, "failed", err.Error())
			return time.Time{}
		}
		if !slices.Contains(skill.Spec.ScopeKinds, scope.Kind) {
			e.finishStep(ctx, step, "failed", fmt.Sprintf("Skill %s does not review a %s.", def.Skill, scope.Kind))
			return time.Time{}
		}
		id := "wf-" + shortID(run.ID, step.ID)
		review, err := e.Reviews.Create(ctx, v1.CreateInvestigation{ID: id, Title: truncate(fmt.Sprintf("Workflow %s: %s", run.Workflow, step.ID), 160), Scope: scope})
		if err != nil {
			e.finishStep(ctx, step, "failed", "The review could not be opened: "+err.Error())
			return time.Time{}
		}
		in := v1.CreateInvestigationRun{ID: "run-" + shortID(run.ID, step.ID), ExpectedVersion: review.Version, Skill: &ref, TeamSkill: team, Mode: skill.Spec.Mode}
		if skill.Spec.Mode == "model" {
			in.Question = def.Question
		}
		r, err := e.Reviews.CreateRun(ctx, review.ID, in)
		if err != nil {
			message := "The skill could not start: " + err.Error()
			if strings.Contains(err.Error(), "model_not_configured") {
				message = "No model is configured for reviews. Team skills and model reviews need one; built-in evidence-check does not."
			}
			e.finishStep(ctx, step, "failed", message)
			return time.Time{}
		}
		step.Review, step.ReviewRun, step.State = review.ID, r.ID, "running"
		step.Message = fmt.Sprintf("Running %s on %s.", def.Skill, scope.ResourceID)
		return e.now().Add(2 * time.Second)
	}
	r, err := e.Reviews.ReadRun(ctx, step.Review, step.ReviewRun)
	if err != nil {
		return e.now().Add(5 * time.Second)
	}
	switch r.Status {
	case "completed":
		state := ""
		if len(r.Steps) > 1 && r.Steps[1].Assessment != nil {
			state = r.Steps[1].Assessment.State
		}
		step.Findings = state != "window_within_target"
		summary := "The review found the SLO within target."
		if step.Findings {
			summary = "The review reported: " + strings.ReplaceAll(state, "_", " ") + "."
		}
		if r.ModelReview != nil && r.ModelReview.Summary != "" {
			summary = truncate(r.ModelReview.Summary, 500)
		}
		e.finishStep(ctx, step, "succeeded", summary)
	case "failed", "cancelled":
		e.finishStep(ctx, step, "failed", "The review run "+r.Status+": "+strings.ReplaceAll(r.ErrorCode, "_", " ")+".")
	default:
		return e.now().Add(3 * time.Second)
	}
	return time.Time{}
}

func reviewSkill(ref v1.ReviewSkillRef, team *v1.ReviewSkill) (v1.ReviewSkill, error) {
	if team != nil {
		return *team, nil
	}
	return reviewskills.Get(ref)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8Start(s[cut]) {
		cut--
	}
	return s[:cut]
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// scope is what a skill reviews: the run's first SLO, else its first
// journey, at the revision in force now.
func (e *Engine) scope(ctx context.Context, run v1.WorkflowRun) (v1.InvestigationScope, error) {
	at := e.now().Add(-time.Second)
	if len(run.Trigger.SLOs) > 0 {
		id := run.Trigger.SLOs[0]
		r, err := e.Service.Store.Read(ctx, id)
		if err != nil {
			return v1.InvestigationScope{}, model.Invalid("SLO %s is unavailable", id)
		}
		return v1.InvestigationScope{Kind: v1.SLOKind, ResourceID: id, ExpectedRevision: model.ConfigRevision(r.SLO), At: at}, nil
	}
	if len(run.Trigger.Journeys) > 0 && e.Service.Journeys != nil {
		id := run.Trigger.Journeys[0]
		j, err := e.Service.Journeys.JourneyRevision(ctx, id, 0)
		if err != nil {
			return v1.InvestigationScope{}, model.Invalid("journey %s is unavailable", id)
		}
		return v1.InvestigationScope{Kind: v1.JourneyKind, ResourceID: id, ExpectedRevision: j.Revision, At: at}, nil
	}
	return v1.InvestigationScope{}, model.Invalid("this run names no SLO or journey to review; no SLO covers its burn")
}

// addActionItem adds the step's action item to the triggering burn once.
func (e *Engine) addActionItem(ctx context.Context, run v1.WorkflowRun, step *v1.WorkflowRunStep, def *v1.AddActionItemStep) time.Time {
	if run.Trigger.Burn == "" {
		e.finishStep(ctx, step, "failed", "This run has no burn to add an action item to.")
		return time.Time{}
	}
	id := "wf-" + shortID(run.ID, step.ID)
	for attempt := 0; attempt < 3; attempt++ {
		view, err := e.Service.Incident(ctx, run.Trigger.Burn)
		if err != nil {
			e.finishStep(ctx, step, "failed", "The burn is unavailable.")
			return time.Time{}
		}
		items := append([]v1.ActionItem{}, view.ActionItems...)
		if slices.ContainsFunc(items, func(a v1.ActionItem) bool { return a.ID == id }) {
			step.ActionItem = id
			e.finishStep(ctx, step, "succeeded", "Added action item: "+def.Title)
			return time.Time{}
		}
		items = append(items, v1.ActionItem{ID: id, Title: def.Title, Kind: def.Kind, Owner: def.Owner, SLOs: burnSLOs(view)})
		_, err = e.Service.SaveIncidentActionItems(ctx, run.Trigger.Burn, view.Revision, "Workflow "+run.Workflow, items)
		if errors.Is(err, model.ErrRevisionConflict) {
			continue
		}
		if err != nil {
			e.finishStep(ctx, step, "failed", "The action item could not be saved: "+err.Error())
			return time.Time{}
		}
		step.ActionItem = id
		e.finishStep(ctx, step, "succeeded", "Added action item: "+def.Title)
		return time.Time{}
	}
	return e.now().Add(5 * time.Second)
}

// notify sends the step's event to the tenant's workflow webhook, retrying
// with backoff; the event ID stays the same so the receiver can deduplicate.
func (e *Engine) notify(ctx context.Context, run v1.WorkflowRun, step *v1.WorkflowRunStep, def *v1.NotifyStep) time.Time {
	if e.Notifier == nil {
		e.finishStep(ctx, step, "failed", "No workflow webhook is configured for this tenant; an operator sets one.")
		return time.Time{}
	}
	message := def.Message
	if message == "" {
		message = fmt.Sprintf("Workflow %s reached step %s.", run.Workflow, step.ID)
	}
	n := Notification{ID: uuidFrom(run.ID, step.ID), Tenant: e.Tenant, Workflow: run.Workflow, Run: run.ID, Step: step.ID, Burn: run.Trigger.Burn, Message: message, At: e.now()}
	step.Attempts++
	if err := e.Notifier.Notify(ctx, n); err != nil {
		if step.Attempts >= maxAttempts {
			e.finishStep(ctx, step, "failed", fmt.Sprintf("The webhook did not accept the event after %d attempts.", step.Attempts))
			return time.Time{}
		}
		step.State = "running"
		step.Message = fmt.Sprintf("Delivery attempt %d failed; retrying.", step.Attempts)
		return e.now().Add(time.Duration(step.Attempts*step.Attempts) * 5 * time.Second)
	}
	e.finishStep(ctx, step, "succeeded", "Sent to the workflow webhook.")
	return time.Time{}
}

// uuidFrom derives a stable version 4 UUID, so a retried delivery keeps its
// event ID.
func uuidFrom(parts ...string) string {
	b := sha256.Sum256([]byte(strings.Join(parts, "/")))
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b[:16])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// Approve continues a run waiting on a requireApproval step. The approver
// is a person with the owner or editor role.
func (e *Engine) Approve(ctx context.Context, runID, stepID string, expected int64, reason string) (v1.WorkflowRun, error) {
	p, ok := tenancy.FromContext(ctx)
	if !ok || (p.Role != "owner" && p.Role != "editor") || p.Kind == "workflow" {
		return v1.WorkflowRun{}, model.Invalid("a person with the owner or editor role approves workflow steps")
	}
	if len(reason) > 500 {
		return v1.WorkflowRun{}, model.Invalid("reason: at most 500 bytes")
	}
	run, err := e.Runs.WorkflowRun(ctx, runID)
	if err != nil {
		return run, err
	}
	if run.Version != expected {
		return run, model.ErrRevisionConflict
	}
	for n := range run.Steps {
		s := &run.Steps[n]
		if s.ID != stepID {
			continue
		}
		if s.State != "waiting_approval" || run.State != "waiting_approval" {
			return run, model.Invalid("step %s is not waiting for approval", stepID)
		}
		s.ApprovedBy = displayName(p)
		message := "Approved by " + s.ApprovedBy + "."
		if strings.TrimSpace(reason) != "" {
			message = "Approved by " + s.ApprovedBy + ": " + strings.TrimSpace(reason)
		}
		e.finishStep(ctx, s, "succeeded", message)
		run.State, run.UpdatedAt = "queued", e.now()
		return e.Runs.UpdateWorkflowRun(ctx, run, time.Time{})
	}
	return run, model.ErrNotFound
}

// Cancel stops a run that has not finished. Steps already done stay done.
func (e *Engine) Cancel(ctx context.Context, runID string, expected int64) (v1.WorkflowRun, error) {
	p, ok := tenancy.FromContext(ctx)
	if !ok || (p.Role != "owner" && p.Role != "editor") {
		return v1.WorkflowRun{}, model.Invalid("cancelling a workflow run needs the owner or editor role")
	}
	run, err := e.Runs.WorkflowRun(ctx, runID)
	if err != nil {
		return run, err
	}
	if run.Version != expected {
		return run, model.ErrRevisionConflict
	}
	if terminal(run.State) {
		return run, model.Invalid("the run already ended")
	}
	for n := range run.Steps {
		if s := &run.Steps[n]; s.State == "pending" || s.State == "running" || s.State == "waiting_approval" {
			s.State, s.Message = "skipped", "Cancelled by "+displayName(p)+"."
		}
	}
	run.State, run.UpdatedAt = "cancelled", e.now()
	out, err := e.Runs.UpdateWorkflowRun(ctx, run, time.Time{})
	if err == nil {
		observability.WorkflowRunFinished(ctx, e.Tenant, run.Trigger.Kind, "cancelled", e.now().Sub(run.CreatedAt))
	}
	return out, err
}

// AuthorizeWorkflow lets a review run that a workflow started keep running
// while that workflow still has an approved revision in this tenant and
// workflows are on. The approval is the workflow's authority; withdrawing
// it stops the reviews it started at their next step.
func AuthorizeWorkflow(ctx context.Context, svc *service.Service, actor v1.InvestigationActor) error {
	name, ok := strings.CutPrefix(actor.Subject, "workflow:")
	if actor.Kind != "workflow" || !ok || !svc.WorkflowsEnabled {
		return errNotAuthorized
	}
	list, err := svc.Automations(ctx, v1.WorkflowKind)
	if err != nil {
		return err
	}
	for _, r := range list {
		if r.Name == name && r.Active != nil {
			return nil
		}
	}
	return errNotAuthorized
}

var errNotAuthorized = errors.New("workflow has no approved revision")
