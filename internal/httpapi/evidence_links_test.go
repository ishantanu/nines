package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
)

func TestEvidenceLinks(t *testing.T) {
	now := time.Date(2026, 1, 2, 4, 0, 0, 0, time.UTC)
	workspace := func(id string) Workspace {
		svc := service.New(store.NewMemory(), nil)
		svc.TenantID, svc.Now = id, func() time.Time { return now }
		return Workspace{ID: id, Name: id, Service: svc, Grants: []tenancy.Grant{{Token: id + "-viewer", Role: "viewer"}}}
	}
	alpha, beta := workspace("alpha"), workspace("beta")
	links := func(name string) []v1.EvidenceLinkTemplate {
		return []v1.EvidenceLinkTemplate{{Name: name, URL: "https://logs.example.test/${tenant}?s=${service}&t=${label.team}&from=${from.iso}&to=${to.iso}"}}
	}
	alpha.Source = tenancy.Source{Kind: "prometheus", Links: links("Primary")}
	alpha.Connections = []tenancy.Connection{{Name: "eu", Source: tenancy.Source{Kind: "prometheus", Links: links("EU")}}, {Name: "plain", Source: tenancy.Source{Kind: "prometheus"}}}
	alpha.Service.Sources = map[string]service.MetricSource{"eu": {Kind: "prometheus"}, "plain": {Kind: "prometheus"}}
	for id, c := range map[string]model.SLO{
		"main":  {Labels: map[string]string{"team": "pay"}},
		"eu":    {Source: "eu", Labels: map[string]string{"team": "pay"}},
		"bare":  {},
		"plain": {Source: "plain"},
	} {
		c.ID, c.Project, c.Service, c.Name, c.Target, c.WindowSeconds, c.StepSeconds = id, "shop", "checkout", id, .99, 3600, 60
		if err := alpha.Service.Create(context.Background(), c); err != nil {
			t.Fatal(id, err)
		}
	}
	h, err := NewMulti([]Workspace{alpha, beta}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	get := func(tenant, path string, want int) v1.EvidenceLinks {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer "+tenant+"-viewer")
		r.Header.Set(tenancy.Header, tenant)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		var out v1.EvidenceLinks
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	const base = "https://logs.example.test/alpha?s=checkout&t=pay&from="
	if got := get("alpha", "/api/slos/main/evidence-links", 200); got.Connection != "primary" || len(got.Links) != 1 || got.Links[0].Name != "Primary" || got.Links[0].URL != base+"2026-01-02T03%3A00%3A00Z&to=2026-01-02T04%3A00%3A00Z" {
		t.Fatalf("%+v", got)
	}
	if got := get("alpha", "/api/slos/eu/evidence-links?from=2026-01-01T00:00:00Z&to=2026-01-01T01:00:00%2B01:00", 400); got.Links != nil {
		t.Fatalf("%+v", got)
	}
	if got := get("alpha", "/api/slos/eu/evidence-links?from=2026-01-01T00:00:00Z&to=2026-01-01T03:00:00%2B01:00", 200); got.Links[0].Name != "EU" || got.Links[0].URL != base+"2026-01-01T00%3A00%3A00Z&to=2026-01-01T02%3A00%3A00Z" {
		t.Fatalf("%+v", got)
	}
	if got := get("alpha", "/api/slos/bare/evidence-links", 200); got.Links[0].URL != "" || len(got.Links[0].Missing) != 1 || got.Links[0].Missing[0] != "label.team" {
		t.Fatalf("%+v", got)
	}
	if got := get("alpha", "/api/slos/plain/evidence-links", 200); got.Links == nil || len(got.Links) != 0 {
		t.Fatalf("%+v", got)
	}
	get("beta", "/api/slos/main/evidence-links", 404)
	for _, query := range []string{"from=yesterday", "from=2026-01-03T00:00:00Z", "url=https://evil.example.test", "from=2026-01-01T00:00:00Z&from=2026-01-01T00:00:00Z"} {
		get("alpha", "/api/slos/main/evidence-links?"+query, 400)
	}
}
