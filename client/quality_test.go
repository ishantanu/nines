package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

func TestOperationalEvidenceClientPinsScopeAndRejectsMismatchedResponses(t *testing.T) {
	for _, bad := range []bool{false, true} {
		t.Run(map[bool]string{false: "valid", true: "cross-tenant"}[bad], func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.Header.Get("X-Nines-Tenant") != "alpha" || r.Header.Get("Authorization") != "Bearer fixture" || r.URL.Query().Get("expectedRevision") != "2" {
					t.Error("request lost scope", r.URL)
				}
				tenant := "alpha"
				if bad {
					tenant = "beta"
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": v1.APIVersion, "tenant": tenant, "sloId": "api", "revision": 2, "state": "usable"})
			}))
			defer server.Close()
			c, err := New(Config{URL: server.URL, Tenant: "alpha", Token: "fixture"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = c.MeasurementQuality(context.Background(), "api", 2, true); (err != nil) != bad {
				t.Fatal(err)
			}
			if _, err = c.ErrorBudgetDecision(context.Background(), "api", 2); (err != nil) != bad {
				t.Fatal(err)
			}
		})
	}
}

func TestEvidenceLinksClientSendsTheRangeAndChecksScope(t *testing.T) {
	tenant := "alpha"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/slos/api/evidence-links" || r.URL.Query().Get("from") != "2026-01-02T03:00:00Z" || r.URL.Query().Has("to") {
			t.Error("unexpected request", r.Method, r.URL)
		}
		_ = json.NewEncoder(w).Encode(v1.EvidenceLinks{APIVersion: v1.APIVersion, Tenant: tenant, SLOID: "api", Links: []v1.EvidenceLink{{Name: "Logs", URL: "https://logs.example.test/"}}})
	}))
	defer server.Close()
	c, err := New(Config{URL: server.URL, Tenant: "alpha", Token: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	out, err := c.EvidenceLinks(context.Background(), "api", from, time.Time{})
	if err != nil || len(out.Links) != 1 {
		t.Fatal(out, err)
	}
	tenant = "beta"
	if _, err = c.EvidenceLinks(context.Background(), "api", from, time.Time{}); err == nil {
		t.Fatal("accepted another tenant's links")
	}
}
