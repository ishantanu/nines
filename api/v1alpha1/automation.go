package v1alpha1

import "time"

// Workflow and Skill are tenant-owned automation definitions. Both are
// versioned like other resources; a revision runs only once a person other
// than its author approves it.
const (
	WorkflowKind = "Workflow"
	SkillKind    = "Skill"
)

// Skill is a tenant-authored review skill. It runs with the same contract as
// the built-in review skills: read-only tools, captured evidence and a cited
// digest. The server owns its mode, schemas and evidence obligations.
type Skill struct {
	APIVersion string    `json:"apiVersion" yaml:"apiVersion"`
	Kind       string    `json:"kind" yaml:"kind"`
	Metadata   Metadata  `json:"metadata" yaml:"metadata"`
	Spec       SkillSpec `json:"spec" yaml:"spec"`
}
type SkillSpec struct {
	DisplayName string `json:"displayName" yaml:"displayName"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// ScopeKinds are the resources the skill reviews: ServiceLevelObjective,
	// CriticalUserJourney or both.
	ScopeKinds []string `json:"scopeKinds" yaml:"scopeKinds"`
	// Tools are the read-only tools the skill may call. finish_review is
	// always allowed.
	Tools        []string `json:"tools" yaml:"tools"`
	Instructions string   `json:"instructions" yaml:"instructions"`
	// Evals are the skill's test cases: synthetic captured evidence, a
	// question, and what the answer must and must not say.
	Evals []SkillEval `json:"evals,omitempty" yaml:"evals,omitempty"`
}

// SkillEval is one test case for a skill. Evidence has the shape of a
// review's captured SLO context; use synthetic values, never production
// telemetry.
type SkillEval struct {
	Name     string         `json:"name" yaml:"name"`
	Evidence map[string]any `json:"evidence" yaml:"evidence"`
	Question string         `json:"question" yaml:"question"`
	Expect   SkillExpect    `json:"expect" yaml:"expect"`
}

// SkillExpect holds phrases the answer's summary and limitations must, or
// must not, contain, compared without case.
type SkillExpect struct {
	MustSay    []string `json:"mustSay,omitempty" yaml:"mustSay,omitempty"`
	MustNotSay []string `json:"mustNotSay,omitempty" yaml:"mustNotSay,omitempty"`
}

// SkillEvaluation is one run of a skill revision's evals. The contract tier
// runs scripted model responses through the reviewer's own checks, without
// a model; the behaviour tier asks the configured model each case.
type SkillEvaluation struct {
	Tier        string                `json:"tier"`
	At          time.Time             `json:"at"`
	By          string                `json:"by"`
	Model       *ReviewModelRoute     `json:"model,omitempty"`
	SuiteDigest string                `json:"suiteDigest"`
	Passed      int                   `json:"passed"`
	Total       int                   `json:"total"`
	Cases       []SkillEvalCaseResult `json:"cases"`
}
type SkillEvalCaseResult struct {
	Name     string   `json:"name"`
	Passed   bool     `json:"passed"`
	Answer   string   `json:"answer,omitempty"`
	Problems []string `json:"problems,omitempty"`
}

// SkillTools are the read-only tools a tenant skill may allow.
var SkillTools = []string{"read_context", "read_objective", "read_assessment"}

// Workflow runs ordered steps when its trigger fires.
type Workflow struct {
	APIVersion string       `json:"apiVersion" yaml:"apiVersion"`
	Kind       string       `json:"kind" yaml:"kind"`
	Metadata   Metadata     `json:"metadata" yaml:"metadata"`
	Spec       WorkflowSpec `json:"spec" yaml:"spec"`
}
type WorkflowSpec struct {
	DisplayName string          `json:"displayName" yaml:"displayName"`
	Description string          `json:"description,omitempty" yaml:"description,omitempty"`
	Trigger     WorkflowTrigger `json:"trigger" yaml:"trigger"`
	Steps       []WorkflowStep  `json:"steps" yaml:"steps"`
}

// WorkflowTrigger sets exactly one of its fields.
type WorkflowTrigger struct {
	Manual      *ManualTrigger      `json:"manual,omitempty" yaml:"manual,omitempty"`
	BurnOpened  *BurnTrigger        `json:"burnOpened,omitempty" yaml:"burnOpened,omitempty"`
	BurnClosed  *BurnTrigger        `json:"burnClosed,omitempty" yaml:"burnClosed,omitempty"`
	BudgetState *BudgetStateTrigger `json:"budgetState,omitempty" yaml:"budgetState,omitempty"`
	Schedule    *ScheduleTrigger    `json:"schedule,omitempty" yaml:"schedule,omitempty"`
}
type ManualTrigger struct{}

// BurnTrigger filters budget burns. Empty filters match every burn.
type BurnTrigger struct {
	SLOs     []string `json:"slos,omitempty" yaml:"slos,omitempty"`
	Journeys []string `json:"journeys,omitempty" yaml:"journeys,omitempty"`
	// Coverage limits it to burns an SLO alerted on, or to the gaps:
	// alerted, silent or uncovered.
	Coverage []string `json:"coverage,omitempty" yaml:"coverage,omitempty"`
}

// BudgetStateTrigger fires when an SLO's error budget decision enters one
// of the listed states.
type BudgetStateTrigger struct {
	SLOs   []string `json:"slos,omitempty" yaml:"slos,omitempty"`
	States []string `json:"states" yaml:"states"`
}

// ScheduleTrigger is a five-field cron expression in UTC.
type ScheduleTrigger struct {
	Cron string `json:"cron" yaml:"cron"`
	// SLOs or Journeys name what a scheduled run reviews.
	SLOs     []string `json:"slos,omitempty" yaml:"slos,omitempty"`
	Journeys []string `json:"journeys,omitempty" yaml:"journeys,omitempty"`
}

// WorkflowStep sets ID and exactly one action.
type WorkflowStep struct {
	ID string `json:"id" yaml:"id"`
	// If names an earlier step and the outcome it needs: succeeded, failed
	// or findings (the step reported at least one finding).
	If              *StepCondition       `json:"if,omitempty" yaml:"if,omitempty"`
	CaptureEvidence *CaptureEvidenceStep `json:"captureEvidence,omitempty" yaml:"captureEvidence,omitempty"`
	RunSkill        *RunSkillStep        `json:"runSkill,omitempty" yaml:"runSkill,omitempty"`
	RequireApproval *RequireApprovalStep `json:"requireApproval,omitempty" yaml:"requireApproval,omitempty"`
	AddActionItem   *AddActionItemStep   `json:"addActionItem,omitempty" yaml:"addActionItem,omitempty"`
	Notify          *NotifyStep          `json:"notify,omitempty" yaml:"notify,omitempty"`
}
type StepCondition struct {
	Step    string `json:"step" yaml:"step"`
	Outcome string `json:"outcome" yaml:"outcome"`
}
type CaptureEvidenceStep struct{}
type RunSkillStep struct {
	// Skill is a tenant Skill name or a built-in review skill ID.
	Skill    string `json:"skill" yaml:"skill"`
	Question string `json:"question" yaml:"question"`
}
type RequireApprovalStep struct {
	Reason string `json:"reason,omitempty" yaml:"reason,omitempty"`
}
type AddActionItemStep struct {
	Title string `json:"title" yaml:"title"`
	Kind  string `json:"kind" yaml:"kind"`
	Owner string `json:"owner,omitempty" yaml:"owner,omitempty"`
}

// NotifyStep sends a signed event to the tenant's configured workflow
// webhook. The destination is operator configuration, never chosen here.
type NotifyStep struct {
	Message string `json:"message,omitempty" yaml:"message,omitempty"`
}

// AutomationRevision is one saved revision of a Workflow or Skill.
type AutomationRevision struct {
	Kind     string    `json:"kind"`
	Name     string    `json:"name"`
	Revision int64     `json:"revision"`
	Digest   string    `json:"digest"`
	Manifest any       `json:"manifest"`
	SavedAt  time.Time `json:"savedAt"`
	SavedBy  string    `json:"savedBy"`
	// SavedByName is the author's display name, when known.
	SavedByName string `json:"savedByName,omitempty"`
	// Approval is set once a person other than the author approved this
	// revision; the newest approved revision is the active one.
	Approval *AutomationApproval `json:"approval,omitempty"`
	// Evaluations are the latest evaluation of a Skill revision per tier.
	Evaluations []SkillEvaluation `json:"evaluations,omitempty"`
}
type AutomationApproval struct {
	By     string    `json:"by"`
	ByName string    `json:"byName,omitempty"`
	At     time.Time `json:"at"`
	Reason string    `json:"reason,omitempty"`
}

// AutomationResource is a Workflow or Skill with its latest and active
// revisions.
type AutomationResource struct {
	Kind        string              `json:"kind"`
	Name        string              `json:"name"`
	DisplayName string              `json:"displayName"`
	Latest      AutomationRevision  `json:"latest"`
	Active      *AutomationRevision `json:"active,omitempty"`
	// CanApprove says whether the caller may approve the latest revision:
	// an owner or editor other than its author, before anyone has.
	CanApprove bool `json:"canApprove"`
}

// WorkflowRun is one execution of a Workflow, pinned to the revision that
// was active when its trigger fired.
type WorkflowRun struct {
	ID       string             `json:"id"`
	Workflow string             `json:"workflow"`
	Revision int64              `json:"revision"`
	Digest   string             `json:"digest"`
	Trigger  WorkflowRunTrigger `json:"trigger"`
	// State is queued, running, waiting_approval, succeeded, failed or
	// cancelled.
	State     string            `json:"state"`
	Steps     []WorkflowRunStep `json:"steps"`
	Spec      WorkflowSpec      `json:"spec"`
	Skills    []PinnedSkill     `json:"skills,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
	Version   int64             `json:"version"`
}

// WorkflowRunTrigger says what started a run and what it is about.
type WorkflowRunTrigger struct {
	Kind      string   `json:"kind"`
	EventKey  string   `json:"eventKey"`
	Burn      string   `json:"burn,omitempty"`
	SLOs      []string `json:"slos,omitempty"`
	Journeys  []string `json:"journeys,omitempty"`
	StartedBy string   `json:"startedBy,omitempty"`
	Message   string   `json:"message,omitempty"`
}

// PinnedSkill is the team skill revision a run uses.
type PinnedSkill struct {
	Name     string `json:"name"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest"`
}

// WorkflowRunStep records one step: pending, running, waiting_approval,
// succeeded, failed or skipped.
type WorkflowRunStep struct {
	ID         string     `json:"id"`
	Action     string     `json:"action"`
	State      string     `json:"state"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	Attempts   int        `json:"attempts,omitempty"`
	// Findings is set when a skill's review reported something other than
	// the SLO being within target; an if step can depend on it.
	Findings       bool   `json:"findings,omitempty"`
	Message        string `json:"message,omitempty"`
	EvidenceDigest string `json:"evidenceDigest,omitempty"`
	Review         string `json:"review,omitempty"`
	ReviewRun      string `json:"reviewRun,omitempty"`
	ActionItem     string `json:"actionItem,omitempty"`
	ApprovedBy     string `json:"approvedBy,omitempty"`
	Error          string `json:"error,omitempty"`
}
