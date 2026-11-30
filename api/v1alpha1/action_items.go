package v1alpha1

// Action item kinds.
const (
	ActionPrevent  = "prevent"
	ActionDetect   = "detect"
	ActionMitigate = "mitigate"
)

// ActionItem is follow-up work from an incident. Open items show on the SLOs
// and journeys they link until they are done.
type ActionItem struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Owner    string   `json:"owner"`
	Due      string   `json:"due,omitempty"` // YYYY-MM-DD
	Kind     string   `json:"kind"`
	SLOs     []string `json:"slos,omitempty"`
	Journeys []string `json:"journeys,omitempty"`
	Done     bool     `json:"done"`
}

// DefineSLOAction is the standing action item on a burn no SLO covers.
// TuneAlertsAction is the one on a burn whose SLOs did not alert. Either can
// be marked done, not removed.
const (
	DefineSLOAction  = "define-slo"
	TuneAlertsAction = "tune-alerts"
)

// OpenActionItem is an open action item with the incident it came from.
type OpenActionItem struct {
	BurnID    string     `json:"burnId"`
	BurnTitle string     `json:"burnTitle"`
	Overdue   bool       `json:"overdue"`
	Item      ActionItem `json:"item"`
}
