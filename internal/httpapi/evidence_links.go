package httpapi

import (
	"net/http"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/evidencelink"
	"github.com/ishantanu/nines/internal/model"
)

// evidenceLinks fills the link templates of an SLO's telemetry connection. It
// reads only the SLO's definition; nothing is fetched from the linked tools.
func (a *Server) evidenceLinks(w http.ResponseWriter, r *http.Request) {
	from, to := time.Time{}, a.Service.Now().UTC().Truncate(time.Second)
	for key, values := range r.URL.Query() {
		target := map[string]*time.Time{"from": &from, "to": &to}[key]
		if target == nil || len(values) != 1 {
			a.fail(w, r, model.Invalid("only from and to are supported"))
			return
		}
		at, err := time.Parse(time.RFC3339, values[0])
		if err != nil {
			a.fail(w, r, model.Invalid("%s must be an RFC3339 time", key))
			return
		}
		*target = at.UTC()
	}
	if from.IsZero() {
		from = to.Add(-time.Hour)
	}
	if from.Unix() < 0 || !from.Before(to) {
		a.fail(w, r, model.Invalid("from must be before to"))
		return
	}
	record, err := a.Service.Store.Read(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, r, err)
		return
	}
	c := record.SLO
	connection := c.Source
	if connection == "" {
		connection = "primary"
	}
	values := evidencelink.Values{Tenant: a.Workspace.ID, SLO: c.ID, Project: c.Project, Service: c.Service, Labels: c.Labels, From: from, To: to}
	write(w, 200, v1.EvidenceLinks{APIVersion: v1.APIVersion, Tenant: a.Workspace.ID, SLOID: c.ID, Revision: model.ConfigRevision(c), Connection: connection, From: from, To: to, Links: evidencelink.Render(a.linkTemplates(connection), values)})
}

func (a *Server) linkTemplates(connection string) []v1.EvidenceLinkTemplate {
	for _, c := range a.Workspace.Connections {
		if c.Name == connection {
			return c.Links
		}
	}
	if connection == "primary" {
		return a.Workspace.Source.Links
	}
	if a.Workspace.ManagedSources != nil {
		return a.Workspace.ManagedSources.Links(connection)
	}
	return nil
}
