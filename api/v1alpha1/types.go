// Package v1alpha1 contains public YAML resource types shared by the server and clients.
package v1alpha1

const APIVersion = "nines.dev/v1alpha1"
const SLOKind = "ServiceLevelObjective"
const JourneyKind = "CriticalUserJourney"

type Metadata struct {
	Name    string `json:"name" yaml:"name"`
	Project string `json:"project" yaml:"project"`
}
type ServiceLevelObjective struct {
	APIVersion string   `json:"apiVersion" yaml:"apiVersion"`
	Kind       string   `json:"kind" yaml:"kind"`
	Metadata   Metadata `json:"metadata" yaml:"metadata"`
	Spec       SLOSpec  `json:"spec" yaml:"spec"`
}

// ProviderWindow evaluates counter increases over each complete requested window.
// Selectors identify cumulative counters; aggregation happens after reset handling.
type ProviderWindow struct {
	// GoodSelector is empty for a session measurement, where good is the
	// total minus the BadSelector counter.
	GoodSelector          string `json:"goodSelector" yaml:"goodSelector"`
	TotalSelector         string `json:"totalSelector" yaml:"totalSelector"`
	BadSelector           string `json:"badSelector,omitempty" yaml:"badSelector,omitempty"`
	ScrapeIntervalSeconds int64  `json:"scrapeIntervalSeconds" yaml:"scrapeIntervalSeconds"`
}

// SLOLifecycle separates measurement maturity from paging commitments.
// An omitted lifecycle retains committed behavior.
type SLOLifecycle string

const (
	LifecycleExperimental SLOLifecycle = "experimental"
	LifecycleAspirational SLOLifecycle = "aspirational"
	LifecycleCommitted    SLOLifecycle = "committed"
	LifecycleDeprecated   SLOLifecycle = "deprecated"
)

func (l SLOLifecycle) Effective() SLOLifecycle {
	if l == "" {
		return LifecycleCommitted
	}
	return l
}
func (l SLOLifecycle) Valid() bool {
	switch l.Effective() {
	case LifecycleExperimental, LifecycleAspirational, LifecycleCommitted, LifecycleDeprecated:
		return true
	default:
		return false
	}
}

// BadIntervalPolicy changes what the SLI counts: instead of events, the SLO
// counts judged intervals (one per step, a "minute" when the step is 60s).
// Set exactly one judging rule:
//   - ErrorRate (good-minute): an interval is bad when its error rate exceeds
//     ErrorRate, so a steady noise floor below that line cannot consume the
//     budget while real incidents do. Intervals with fewer than MinEvents
//     events (and at least one) are not judged.
//   - MinGoodEvents (throughput): every observed interval is judged, and it
//     is good when it records at least MinGoodEvents good events, so a stalled
//     or slowed pipeline spends budget even though nothing failed.
type BadIntervalPolicy struct {
	ErrorRate     float64 `json:"errorRate,omitempty" yaml:"errorRate,omitempty"`
	MinEvents     float64 `json:"minEvents,omitempty" yaml:"minEvents,omitempty"`
	MinGoodEvents float64 `json:"minGoodEvents,omitempty" yaml:"minGoodEvents,omitempty"`
}

// Throughput reports whether the policy judges intervals by volume.
func (b BadIntervalPolicy) Throughput() bool { return b.MinGoodEvents > 0 }

type SLOSpec struct {
	// Customers opts the SLO into per-customer reporting for an explicit allowlist.
	Customers   *CustomerPolicy    `json:"customers,omitempty" yaml:"customers,omitempty"`
	BadInterval *BadIntervalPolicy `json:"badInterval,omitempty" yaml:"badInterval,omitempty"`
	// Labels classify an SLO for roll-ups and filtering (for example team,
	// feature_area, product). They never change measurement, alerting or rules.
	Labels             map[string]string         `json:"labels,omitempty" yaml:"labels,omitempty"`
	QueryLanguage      string                    `json:"queryLanguage,omitempty" yaml:"queryLanguage,omitempty"`
	ErrorBudgetPolicy  *ErrorBudgetPolicy        `json:"errorBudgetPolicy,omitempty" yaml:"errorBudgetPolicy,omitempty"`
	Quality            *MeasurementQualityPolicy `json:"quality,omitempty" yaml:"quality,omitempty"`
	Lifecycle          SLOLifecycle              `json:"lifecycle,omitempty" yaml:"lifecycle,omitempty"`
	Measurement        *MeasurementSpec          `json:"measurement,omitempty" yaml:"measurement,omitempty"`
	Intent             *IntentSpec               `json:"intent,omitempty" yaml:"intent,omitempty"`
	ProviderWindow     *ProviderWindow           `json:"providerWindow,omitempty" yaml:"providerWindow,omitempty"`
	MeasurementBinding *BindingReference         `json:"measurementBinding,omitempty" yaml:"measurementBinding,omitempty"`
	Source             string                    `json:"source,omitempty" yaml:"source,omitempty"`
	DisplayName        string                    `json:"displayName" yaml:"displayName"`
	Service            string                    `json:"service" yaml:"service"`
	Target             float64                   `json:"target" yaml:"target"`
	WindowSeconds      int64                     `json:"windowSeconds" yaml:"windowSeconds"`
	StepSeconds        int64                     `json:"stepSeconds" yaml:"stepSeconds"`
	GoodQuery          string                    `json:"goodQuery,omitempty" yaml:"goodQuery,omitempty"`
	TotalQuery         string                    `json:"totalQuery,omitempty" yaml:"totalQuery,omitempty"`
	Policies           []BurnRatePolicy          `json:"policies,omitempty" yaml:"policies,omitempty"`
	Policy             *BurnRatePolicy           `json:"policy,omitempty" yaml:"policy,omitempty"`
}

// DefaultMinCoverage is the share of each alert window that must have
// measured intervals before a burn alert may fire, when a policy does not
// say. Requiring every interval would silence paging after any missed
// rule evaluation; 0.8 tolerates one missed interval in a five-minute
// window at the usual one-minute step.
const DefaultMinCoverage = 0.8

type BurnRatePolicy struct {
	Name               string  `json:"name,omitempty" yaml:"name,omitempty"`
	Severity           string  `json:"severity,omitempty" yaml:"severity,omitempty"`
	ShortWindowSeconds int64   `json:"shortWindowSeconds" yaml:"shortWindowSeconds"`
	LongWindowSeconds  int64   `json:"longWindowSeconds" yaml:"longWindowSeconds"`
	BurnRate           float64 `json:"burnRate" yaml:"burnRate"`
	ForSeconds         int64   `json:"forSeconds" yaml:"forSeconds"`
	MinCoverage        float64 `json:"minCoverage" yaml:"minCoverage"`
	// MinEvents gates both windows by observed count, not statistical confidence.
	MinEvents float64 `json:"minEvents,omitempty" yaml:"minEvents,omitempty"`
	// Confidence, when set (0.5 to 0.9999), raises the error rate each window
	// must reach as traffic falls, so a handful of failures cannot page by
	// chance. Zero keeps the plain burn-rate threshold.
	Confidence float64 `json:"confidence,omitempty" yaml:"confidence,omitempty"`
}

type CriticalUserJourney struct {
	APIVersion string      `json:"apiVersion" yaml:"apiVersion"`
	Kind       string      `json:"kind" yaml:"kind"`
	Metadata   Metadata    `json:"metadata" yaml:"metadata"`
	Spec       JourneySpec `json:"spec" yaml:"spec"`
}

type JourneySpec struct {
	DisplayName string           `json:"displayName" yaml:"displayName"`
	Description string           `json:"description" yaml:"description"`
	Owner       string           `json:"owner" yaml:"owner"`
	Criticality string           `json:"criticality" yaml:"criticality"`
	SLOs        []JourneySLO     `json:"slos" yaml:"slos"`
	Steps       []JourneyStep    `json:"steps" yaml:"steps"`
	Agentic     *AgenticContract `json:"agentic,omitempty" yaml:"agentic,omitempty"`
	// RunObjective measures the journey from its recorded runs (agentic journeys only).
	RunObjective *RunObjective `json:"runObjective,omitempty" yaml:"runObjective,omitempty"`
}
type JourneySLO struct {
	ID        string `json:"id" yaml:"id"`
	Dimension string `json:"dimension" yaml:"dimension"`
	Required  bool   `json:"required" yaml:"required"`
}
type JourneyStep struct {
	ID        string   `json:"id" yaml:"id"`
	Name      string   `json:"name" yaml:"name"`
	Actor     string   `json:"actor" yaml:"actor"`
	DependsOn []string `json:"dependsOn,omitempty" yaml:"dependsOn,omitempty"`
	SLORefs   []string `json:"sloRefs" yaml:"sloRefs"`
}
type AgenticContract struct {
	SuccessDefinition  string   `json:"successDefinition" yaml:"successDefinition"`
	MaxDurationSeconds int64    `json:"maxDurationSeconds,omitempty" yaml:"maxDurationSeconds,omitempty"`
	MaxCostUSD         *float64 `json:"maxCostUSD,omitempty" yaml:"maxCostUSD,omitempty"`
	MaxSteps           int      `json:"maxSteps,omitempty" yaml:"maxSteps,omitempty"`
	ApprovalRequired   bool     `json:"approvalRequired" yaml:"approvalRequired"`
}

// Resource is a versioned declarative definition accepted by plan/apply.
type Resource interface{ ResourceKind() string }

func (s ServiceLevelObjective) ResourceKind() string { return s.Kind }
func (j CriticalUserJourney) ResourceKind() string   { return j.Kind }
func NewSLO(name, project string, spec SLOSpec) ServiceLevelObjective {
	return ServiceLevelObjective{APIVersion: APIVersion, Kind: SLOKind, Metadata: Metadata{Name: name, Project: project}, Spec: spec}
}
func NewJourney(name, project string, spec JourneySpec) CriticalUserJourney {
	return CriticalUserJourney{APIVersion: APIVersion, Kind: JourneyKind, Metadata: Metadata{Name: name, Project: project}, Spec: spec}
}
