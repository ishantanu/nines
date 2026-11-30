package model

import (
	"strings"
	"time"

	"github.com/ishantanu/nines/api/v1alpha1"
)

// Incident states. Nines keeps an error-budget ledger, not an incident
// response process: the incident tool runs the response. An incident is
// burning while any alert fires (detected), recovering once all have cleared
// (monitoring), and closed when every alert has stayed clear for
// IncidentQuietPeriod (resolved). An alert that fires again before then
// continues the same incident.
const (
	IncidentDetected   = "detected"
	IncidentMonitoring = "monitoring"
	IncidentResolved   = "resolved"
	// IncidentMitigated is kept to read incidents recorded before the
	// lifecycle became automatic.
	IncidentMitigated = "mitigated"
)

// IncidentQuietPeriod is how long every alert must stay clear before an
// incident closes.
const IncidentQuietPeriod = time.Hour

// Incident is one entry in the error-budget ledger: a span of user-visible
// reliability loss, the SLOs and journeys it hit and the revisions in force.
// Impact is computed on read from stored samples, never stored, so it always
// uses the current arithmetic.
type Incident struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Title    string `json:"title"`
	// Source is "alert" when a critical burn alert opened it, "manual" when a
	// person declared it.
	Source      string        `json:"source"`
	State       string        `json:"state"`
	DeclaredBy  string        `json:"declaredBy,omitempty"`
	OpenedAt    time.Time     `json:"openedAt"`
	MitigatedAt *time.Time    `json:"mitigatedAt,omitempty"`
	ResolvedAt  *time.Time    `json:"resolvedAt,omitempty"`
	SLOs        []IncidentSLO `json:"slos"`
	// Signals are alerts from other tools, such as Alertmanager, that opened
	// or joined the incident.
	Signals  []IncidentSignal  `json:"signals,omitempty"`
	Journeys []IncidentJourney `json:"journeys"`
	Timeline []IncidentEvent   `json:"timeline"`
	// Links point to the incident and its postmortem in the team's own tools.
	Links IncidentLinks `json:"links"`
	// ActionItems are the follow-up work that changes SLOs and journeys.
	ActionItems []v1alpha1.ActionItem `json:"actionItems"`
}

// IncidentLinks point to where the response and its postmortem live.
type IncidentLinks struct {
	// Incident is the incident in the team's incident tool.
	Incident string `json:"incident,omitempty"`
	// Postmortem is the postmortem in the team's own tool.
	Postmortem string `json:"postmortem,omitempty"`
	// PostmortemPublished satisfies an error budget policy's postmortem
	// requirement.
	PostmortemPublished bool `json:"postmortemPublished,omitempty"`
}

// IncidentSLO is an affected SLO with the definition revision in force when
// it joined the incident, and its critical alert's firing span.
type IncidentSLO struct {
	ID             string     `json:"id"`
	ConfigRevision int64      `json:"configRevision"`
	Policy         string     `json:"policy,omitempty"`
	FiringSince    *time.Time `json:"firingSince,omitempty"`
	ClearedAt      *time.Time `json:"clearedAt,omitempty"`
	Firing         bool       `json:"firing"`
}

// IncidentSignal is an alert from another tool. Key identifies it across
// repeated notifications (an Alertmanager group key, or the sender's key).
type IncidentSignal struct {
	Source      string     `json:"source"`
	Key         string     `json:"key"`
	Title       string     `json:"title"`
	URL         string     `json:"url,omitempty"`
	FiringSince *time.Time `json:"firingSince,omitempty"`
	ClearedAt   *time.Time `json:"clearedAt,omitempty"`
	Firing      bool       `json:"firing"`
}

// IncidentJourney is an affected critical user journey at its revision then.
type IncidentJourney struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

// IncidentEvent is one timeline entry. Actor is empty for Nines itself.
type IncidentEvent struct {
	Time    time.Time `json:"time"`
	Kind    string    `json:"kind"`
	Actor   string    `json:"actor,omitempty"`
	SLOID   string    `json:"sloId,omitempty"`
	Message string    `json:"message"`
}

// Open reports whether the incident still accepts alerts and transitions.
func (i Incident) Open() bool { return i.State != IncidentResolved }

// HasSLO reports whether an SLO is already part of the incident.
func (i Incident) HasSLO(id string) bool {
	for _, s := range i.SLOs {
		if s.ID == id {
			return true
		}
	}
	return false
}

// Firing reports whether any affected SLO's critical alert, or any signal
// from another tool, is firing.
func (i Incident) Firing() bool {
	for _, s := range i.SLOs {
		if s.Firing {
			return true
		}
	}
	for _, s := range i.Signals {
		if s.Firing {
			return true
		}
	}
	return false
}

// DetectedBySLO reports whether any SLO's alert fired for the incident. When
// none did, Nines could not see it coming and cannot measure its impact.
func (i Incident) DetectedBySLO() bool {
	if i.Source == "alert" {
		return true
	}
	for _, s := range i.SLOs {
		if s.FiringSince != nil {
			return true
		}
	}
	return false
}

// CloseIfQuiet closes an incident whose alerts have all stayed clear for
// IncidentQuietPeriod, and reports whether it did.
func (i *Incident) CloseIfQuiet(now time.Time) bool {
	if i.State == IncidentResolved || i.Firing() {
		return false
	}
	last := i.OpenedAt
	for _, s := range i.SLOs {
		if s.ClearedAt != nil && s.ClearedAt.After(last) {
			last = *s.ClearedAt
		}
	}
	for _, s := range i.Signals {
		if s.ClearedAt != nil && s.ClearedAt.After(last) {
			last = *s.ClearedAt
		}
	}
	if now.Sub(last) < IncidentQuietPeriod {
		return false
	}
	i.State = IncidentResolved
	i.ResolvedAt = &now
	i.Timeline = append(i.Timeline, IncidentEvent{Time: now, Kind: "closed", Message: "Closed: every alert stayed clear for an hour."})
	return true
}

// EnsureStandingItem keeps the action item for the coverage gap on an incident
// no SLO detected. It can be marked done, never removed.
func (i *Incident) EnsureStandingItem() {
	id := i.StandingItem()
	if id == "" {
		return
	}
	for _, a := range i.ActionItems {
		if a.ID == id {
			return
		}
	}
	item := v1alpha1.ActionItem{ID: id, Title: "Define an SLO that would have detected this", Kind: v1alpha1.ActionDetect}
	if id == v1alpha1.TuneAlertsAction {
		item.Title = "Tune the SLO's target or burn alerts so it alerts before the page"
		item.SLOs = []string{}
		for _, s := range i.SLOs {
			item.SLOs = append(item.SLOs, s.ID)
		}
	}
	i.ActionItems = append(i.ActionItems, item)
}

// Coverage says how SLOs saw the burn: "alerted" when an SLO alert fired,
// "silent" when a page named SLOs whose alerts did not fire, and "uncovered"
// when no SLO measures it.
func (i Incident) Coverage() string {
	switch {
	case i.DetectedBySLO():
		return "alerted"
	case len(i.SLOs) > 0:
		return "silent"
	default:
		return "uncovered"
	}
}

// StandingItem is the action item the burn's coverage gap keeps open, if any.
func (i Incident) StandingItem() string {
	switch i.Coverage() {
	case "silent":
		return v1alpha1.TuneAlertsAction
	case "uncovered":
		return v1alpha1.DefineSLOAction
	}
	return ""
}

// ValidateIncidentTitle bounds a declared incident's title.
func ValidateIncidentTitle(title string) error {
	if n := len(strings.TrimSpace(title)); n == 0 || n > 200 {
		return Invalid("title must be 1 to 200 characters")
	}
	return nil
}
