package client

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

func (c *Client) MeasurementQuality(ctx context.Context, id string, expected int64, cohorts bool) (v1.MeasurementQuality, error) {
	var out v1.MeasurementQuality
	if !identifier.MatchString(id) || expected < 0 {
		return out, fmt.Errorf("invalid quality request")
	}
	q := url.Values{}
	if expected > 0 {
		q.Set("expectedRevision", strconv.FormatInt(expected, 10))
	}
	if cohorts {
		q.Set("cohorts", "true")
	}
	path := "/api/slos/" + id + "/quality"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	err := c.contextRead(ctx, path, &out)
	if err == nil && (out.APIVersion != v1.APIVersion || out.Tenant != c.tenant || out.SLOID != id || out.Revision < 1 || (expected > 0 && out.Revision != expected)) {
		return v1.MeasurementQuality{}, fmt.Errorf("quality response scope or revision changed")
	}
	return out, err
}

func (c *Client) ErrorBudgetDecision(ctx context.Context, id string, expected int64) (v1.ErrorBudgetDecision, error) {
	var out v1.ErrorBudgetDecision
	if !identifier.MatchString(id) || expected < 0 {
		return out, fmt.Errorf("invalid budget decision request")
	}
	path := "/api/slos/" + id + "/budget"
	if expected > 0 {
		path += "?expectedRevision=" + strconv.FormatInt(expected, 10)
	}
	err := c.contextRead(ctx, path, &out)
	if err == nil && (out.APIVersion != v1.APIVersion || out.Tenant != c.tenant || out.SLOID != id || out.Revision < 1 || (expected > 0 && out.Revision != expected)) {
		return v1.ErrorBudgetDecision{}, fmt.Errorf("budget response scope or revision changed")
	}
	return out, err
}

// CustomerReport reads per-customer reliability for the SLO's own allowlist. It
// is an explicit, bounded provider read and never changes a definition.
func (c *Client) CustomerReport(ctx context.Context, id string, expected int64) (v1.CustomerReport, error) {
	var out v1.CustomerReport
	if !identifier.MatchString(id) || expected < 0 {
		return out, fmt.Errorf("invalid customer request")
	}
	path := "/api/slos/" + id + "/customers"
	if expected > 0 {
		path += "?expectedRevision=" + strconv.FormatInt(expected, 10)
	}
	err := c.contextRead(ctx, path, &out)
	if err == nil && (out.APIVersion != v1.APIVersion || out.Tenant != c.tenant || out.SLOID != id || out.Revision < 1 || (expected > 0 && out.Revision != expected)) {
		return v1.CustomerReport{}, fmt.Errorf("customer response scope or revision changed")
	}
	return out, err
}

// EvidenceLinks reads the links to an SLO's logs, traces and dashboards for a
// range. A zero to means now; a zero from means one hour before to.
func (c *Client) EvidenceLinks(ctx context.Context, id string, from, to time.Time) (v1.EvidenceLinks, error) {
	var out v1.EvidenceLinks
	if !identifier.MatchString(id) {
		return out, fmt.Errorf("invalid evidence link request")
	}
	q := url.Values{}
	if !from.IsZero() {
		q.Set("from", from.UTC().Format(time.RFC3339))
	}
	if !to.IsZero() {
		q.Set("to", to.UTC().Format(time.RFC3339))
	}
	path := "/api/slos/" + id + "/evidence-links"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	err := c.contextRead(ctx, path, &out)
	if err == nil && (out.APIVersion != v1.APIVersion || out.Tenant != c.tenant || out.SLOID != id) {
		return v1.EvidenceLinks{}, fmt.Errorf("evidence link response scope changed")
	}
	return out, err
}
