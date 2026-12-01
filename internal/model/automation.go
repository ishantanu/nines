package model

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	v1alpha1 "github.com/ishantanu/nines/api/v1alpha1"
)

type Skill v1alpha1.Skill
type Workflow v1alpha1.Workflow

// BuiltinReviewSkills can be run by a workflow without a tenant Skill.
var BuiltinReviewSkills = []string{"reliability-review", "measurement-review", "evidence-check"}

var budgetStates = []string{"proceed", "review_required", "blocked", "insufficient_evidence", "not_configured"}
var coverages = []string{"alerted", "silent", "uncovered"}
var outcomes = []string{"succeeded", "failed", "findings"}

func text(v string, min, max int) bool {
	n := len(strings.TrimSpace(v))
	return utf8.ValidString(v) && n >= min && len(v) <= max
}

func ids(field string, list []string) error {
	if len(list) > 20 {
		return Invalid("%s: at most 20", field)
	}
	seen := map[string]bool{}
	for _, id := range list {
		if !identifier.MatchString(id) || seen[id] {
			return Invalid("%s: each ID must be unique, lowercase letters, digits and hyphens", field)
		}
		seen[id] = true
	}
	return nil
}

func eachOnce(field string, list, allowed []string) error {
	seen := map[string]bool{}
	for _, v := range list {
		if !slices.Contains(allowed, v) || seen[v] {
			return Invalid("%s: use each of %s at most once", field, strings.Join(allowed, ", "))
		}
		seen[v] = true
	}
	return nil
}

func validMetadata(kind string, m ResourceMetadata) error {
	if !identifier.MatchString(m.Name) {
		return Invalid("%s metadata.name must be lowercase letters, digits and hyphens, at most 63", kind)
	}
	if m.Project != "" && !identifier.MatchString(m.Project) {
		return Invalid("%s metadata.project must be lowercase letters, digits and hyphens", kind)
	}
	return nil
}

func (s Skill) Validate() error {
	if s.APIVersion != APIVersion || s.Kind != v1alpha1.SkillKind {
		return Invalid("expected apiVersion %s and kind %s", APIVersion, v1alpha1.SkillKind)
	}
	if err := validMetadata("Skill", s.Metadata); err != nil {
		return err
	}
	if slices.Contains(BuiltinReviewSkills, s.Metadata.Name) {
		return Invalid("Skill %s is built in; choose another name", s.Metadata.Name)
	}
	if !text(s.Spec.DisplayName, 1, 120) || !text(s.Spec.Description, 0, 500) {
		return Invalid("a Skill needs a displayName of at most 120 bytes and a description of at most 500")
	}
	if len(s.Spec.ScopeKinds) == 0 {
		return Invalid("scopeKinds: name ServiceLevelObjective, CriticalUserJourney or both")
	}
	if err := eachOnce("scopeKinds", s.Spec.ScopeKinds, []string{SLOKind, JourneyKind}); err != nil {
		return err
	}
	if err := eachOnce("tools", s.Spec.Tools, v1alpha1.SkillTools); err != nil {
		return err
	}
	if !text(s.Spec.Instructions, 1, 4000) {
		return Invalid("instructions: 1 to 4000 bytes")
	}
	return validEvals(s.Spec.Evals)
}

func validEvals(evals []v1alpha1.SkillEval) error {
	if len(evals) > 20 {
		return Invalid("evals: at most 20")
	}
	seen := map[string]bool{}
	for n, e := range evals {
		where := "eval " + strconv.Itoa(n+1)
		if !identifier.MatchString(e.Name) || seen[e.Name] {
			return Invalid("%s: each eval needs a unique name of lowercase letters, digits and hyphens", where)
		}
		seen[e.Name] = true
		if !text(e.Question, 1, 4000) {
			return Invalid("eval %s: question: 1 to 4000 bytes", e.Name)
		}
		b, err := json.Marshal(e.Evidence)
		if err != nil || len(e.Evidence) == 0 || len(b) > 12<<10 {
			return Invalid("eval %s: evidence: a captured SLO context of at most 12 KiB", e.Name)
		}
		var ctx struct {
			Resource struct {
				ID string `json:"id"`
			} `json:"resource"`
		}
		if json.Unmarshal(b, &ctx) != nil || !identifier.MatchString(ctx.Resource.ID) {
			return Invalid("eval %s: evidence.resource.id must name the SLO it describes", e.Name)
		}
		phrases := append(append([]string{}, e.Expect.MustSay...), e.Expect.MustNotSay...)
		if len(phrases) == 0 || len(e.Expect.MustSay) > 10 || len(e.Expect.MustNotSay) > 10 {
			return Invalid("eval %s: expect: name at least one phrase, and at most 10 each in mustSay and mustNotSay", e.Name)
		}
		for _, p := range phrases {
			if !text(p, 1, 200) {
				return Invalid("eval %s: expect: each phrase is 1 to 200 bytes", e.Name)
			}
		}
	}
	return nil
}

func (t v1alpha1Trigger) count() int {
	n := 0
	for _, set := range []bool{t.Manual != nil, t.BurnOpened != nil, t.BurnClosed != nil, t.BudgetState != nil, t.Schedule != nil} {
		if set {
			n++
		}
	}
	return n
}

type v1alpha1Trigger v1alpha1.WorkflowTrigger

func validBurnTrigger(b *v1alpha1.BurnTrigger) error {
	if err := ids("trigger SLOs", b.SLOs); err != nil {
		return err
	}
	if err := ids("trigger journeys", b.Journeys); err != nil {
		return err
	}
	return eachOnce("trigger coverage", b.Coverage, coverages)
}

func (t v1alpha1Trigger) validate() error {
	if t.count() != 1 {
		return Invalid("trigger: set exactly one of manual, burnOpened, burnClosed, budgetState or schedule")
	}
	switch {
	case t.BurnOpened != nil:
		return validBurnTrigger(t.BurnOpened)
	case t.BurnClosed != nil:
		return validBurnTrigger(t.BurnClosed)
	case t.BudgetState != nil:
		if len(t.BudgetState.States) == 0 {
			return Invalid("budgetState.states: name at least one of %s", strings.Join(budgetStates, ", "))
		}
		if err := eachOnce("budgetState.states", t.BudgetState.States, budgetStates); err != nil {
			return err
		}
		return ids("budgetState.slos", t.BudgetState.SLOs)
	case t.Schedule != nil:
		if _, err := ParseCron(t.Schedule.Cron); err != nil {
			return err
		}
		if len(t.Schedule.SLOs) == 0 && len(t.Schedule.Journeys) == 0 {
			return Invalid("schedule: name the SLOs or journeys a scheduled run reviews")
		}
		if err := ids("schedule.slos", t.Schedule.SLOs); err != nil {
			return err
		}
		return ids("schedule.journeys", t.Schedule.Journeys)
	}
	return nil
}

func stepActions(s v1alpha1.WorkflowStep) int {
	n := 0
	for _, set := range []bool{s.CaptureEvidence != nil, s.RunSkill != nil, s.RequireApproval != nil, s.AddActionItem != nil, s.Notify != nil} {
		if set {
			n++
		}
	}
	return n
}

func (w Workflow) Validate() error {
	if w.APIVersion != APIVersion || w.Kind != v1alpha1.WorkflowKind {
		return Invalid("expected apiVersion %s and kind %s", APIVersion, v1alpha1.WorkflowKind)
	}
	if err := validMetadata("Workflow", w.Metadata); err != nil {
		return err
	}
	if !text(w.Spec.DisplayName, 1, 120) || !text(w.Spec.Description, 0, 500) {
		return Invalid("a Workflow needs a displayName of at most 120 bytes and a description of at most 500")
	}
	trigger := v1alpha1Trigger(w.Spec.Trigger)
	if err := trigger.validate(); err != nil {
		return err
	}
	burn := trigger.BurnOpened != nil || trigger.BurnClosed != nil
	if len(w.Spec.Steps) == 0 || len(w.Spec.Steps) > 20 {
		return Invalid("steps: 1 to 20")
	}
	seen := map[string]bool{}
	for n, s := range w.Spec.Steps {
		where := "step " + strconv.Itoa(n+1)
		if !identifier.MatchString(s.ID) || seen[s.ID] {
			return Invalid("%s: each step needs a unique id of lowercase letters, digits and hyphens", where)
		}
		if stepActions(s) != 1 {
			return Invalid("step %s: set exactly one of captureEvidence, runSkill, requireApproval, addActionItem or notify", s.ID)
		}
		if s.If != nil && (!seen[s.If.Step] || !slices.Contains(outcomes, s.If.Outcome)) {
			return Invalid("step %s: if must name an earlier step and an outcome of %s", s.ID, strings.Join(outcomes, ", "))
		}
		seen[s.ID] = true
		switch {
		case s.RunSkill != nil:
			if !identifier.MatchString(s.RunSkill.Skill) {
				return Invalid("step %s: runSkill.skill must name a Skill", s.ID)
			}
			if !text(s.RunSkill.Question, 1, 4000) {
				return Invalid("step %s: runSkill.question: 1 to 4000 bytes", s.ID)
			}
		case s.RequireApproval != nil:
			if !text(s.RequireApproval.Reason, 0, 500) {
				return Invalid("step %s: requireApproval.reason: at most 500 bytes", s.ID)
			}
		case s.AddActionItem != nil:
			if !burn {
				return Invalid("step %s: addActionItem needs a burnOpened or burnClosed trigger", s.ID)
			}
			a := s.AddActionItem
			if !text(a.Title, 1, 300) || !text(a.Owner, 0, 200) || !slices.Contains([]string{v1alpha1.ActionPrevent, v1alpha1.ActionDetect, v1alpha1.ActionMitigate}, a.Kind) {
				return Invalid("step %s: addActionItem needs a title of at most 300 bytes and a kind of prevent, detect or mitigate", s.ID)
			}
		case s.Notify != nil:
			if !text(s.Notify.Message, 0, 500) {
				return Invalid("step %s: notify.message: at most 500 bytes", s.ID)
			}
		}
	}
	return nil
}

// Cron is a parsed five-field cron expression: minute, hour, day of month,
// month and day of week, in UTC.
type Cron struct {
	Minute, Hour, Day, Month, Weekday []bool
}

// ParseCron accepts numbers, *, ranges (a-b), steps (*/n, a-b/n) and lists.
func ParseCron(expr string) (Cron, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return Cron{}, Invalid("schedule.cron: use five fields, minute hour day-of-month month day-of-week, in UTC")
	}
	limits := [5][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 6}}
	var out [5][]bool
	for i, f := range fields {
		set, ok := cronField(f, limits[i][0], limits[i][1])
		if !ok {
			return Cron{}, Invalid("schedule.cron: field %d (%q) is not valid", i+1, f)
		}
		out[i] = set
	}
	return Cron{out[0], out[1], out[2], out[3], out[4]}, nil
}

func cronField(f string, lo, hi int) ([]bool, bool) {
	set := make([]bool, hi+1)
	for _, part := range strings.Split(f, ",") {
		step := 1
		if base, s, ok := strings.Cut(part, "/"); ok {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > hi {
				return nil, false
			}
			part, step = base, n
		}
		from, to := lo, hi
		if part != "*" {
			a, b, isRange := strings.Cut(part, "-")
			x, err := strconv.Atoi(a)
			if err != nil {
				return nil, false
			}
			from, to = x, x
			if isRange {
				if to, err = strconv.Atoi(b); err != nil {
					return nil, false
				}
			} else if step > 1 {
				to = hi
			}
		}
		if from < lo || to > hi || from > to {
			return nil, false
		}
		for v := from; v <= to; v += step {
			set[v] = true
		}
	}
	return set, true
}

// AutomationRevision is the stored form of one Workflow or Skill revision.
type AutomationRevision struct {
	Kind        string                       `json:"kind"`
	Name        string                       `json:"name"`
	Revision    int64                        `json:"revision"`
	Digest      string                       `json:"digest"`
	Manifest    json.RawMessage              `json:"manifest"`
	SavedAt     time.Time                    `json:"savedAt"`
	SavedBy     string                       `json:"savedBy"`
	SavedByName string                       `json:"savedByName,omitempty"`
	Approval    *v1alpha1.AutomationApproval `json:"approval,omitempty"`
	Evaluations []v1alpha1.SkillEvaluation   `json:"evaluations,omitempty"`
}

// ErrSelfApproval refuses an approval by the revision's author.
var ErrSelfApproval = Invalid("a revision is approved by someone other than the person who saved it")
