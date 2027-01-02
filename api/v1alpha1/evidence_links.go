package v1alpha1

import "time"

// EvidenceLinkTemplate is a named link from an SLO to its logs, traces or
// dashboard in another tool. URL is HTTPS and may contain placeholders such as
// ${service}, ${label.team} and ${from}.
type EvidenceLinkTemplate struct {
	Name string `json:"name" yaml:"name"`
	URL  string `json:"url" yaml:"url"`
}

// EvidenceLink is one template filled in for an SLO and time range. URL is
// empty, and Missing names the placeholders, when the SLO has no usable value
// for one.
type EvidenceLink struct {
	Name    string   `json:"name"`
	URL     string   `json:"url,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

// EvidenceLinks are the links of an SLO's telemetry connection for one range.
// Nines builds them; it never reads or stores what they open.
type EvidenceLinks struct {
	APIVersion string         `json:"apiVersion"`
	Tenant     string         `json:"tenant"`
	SLOID      string         `json:"sloId"`
	Revision   int64          `json:"revision"`
	Connection string         `json:"connection"`
	From       time.Time      `json:"from"`
	To         time.Time      `json:"to"`
	Links      []EvidenceLink `json:"links"`
}
