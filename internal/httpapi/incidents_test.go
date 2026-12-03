package httpapi

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ishantanu/nines/internal/features"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
)

func TestIncidentRoutesRolesAndGate(t *testing.T) {
	for _, gated := range []bool{true, false} {
		gates := features.All()
		if !gated {
			gates, _ = features.Parse("none")
		}
		svc := service.New(store.NewMemory(), nil)
		svc.IncidentsEnabled = gated
		grants := []tenancy.Grant{{Token: "editor", Role: "editor"}, {Token: "agent", Role: "agent"}, {Token: "viewer", Role: "viewer"}}
		h, err := NewMulti([]Workspace{{Features: gates, ID: "alpha", Name: "Alpha", Service: svc, Grants: grants}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil {
			t.Fatal(err)
		}
		call := func(token, method, path, body string) *httptest.ResponseRecorder {
			r := httptest.NewRequest(method, path, strings.NewReader(body))
			r.Header.Set("Authorization", "Bearer "+token)
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w
		}
		if !gated {
			if w := call("editor", "GET", "/api/burns", ""); w.Code != 404 || !strings.Contains(w.Body.String(), "feature_disabled") {
				t.Fatal("incidents served with the gate off", w.Code)
			}
			continue
		}
		opened, err := svc.IngestSignals(t.Context(), "pagerduty", []service.Signal{{Source: "pagerduty", Key: "P1", Firing: true, Title: "Checkout errors", URL: "https://pagerduty.example/incidents/P1"}})
		if err != nil || len(opened) != 1 {
			t.Fatal(opened, err)
		}
		id := opened[0].Incident
		links := `{"incident":"https://pagerduty.example/incidents/P1","postmortem":"https://docs.example/pm","postmortemPublished":true,"expectedRevision":1}`
		for _, token := range []string{"agent", "viewer"} {
			if w := call(token, "POST", "/api/burns/"+id+"/links", links); w.Code != 403 {
				t.Fatalf("%s set incident links: %d", token, w.Code)
			}
			if w := call(token, "POST", "/api/burns/"+id+"/action-items", `{"items":[],"expectedRevision":1}`); w.Code != 403 {
				t.Fatalf("%s set action items: %d", token, w.Code)
			}
		}
		if w := call("editor", "POST", "/api/burns/"+id+"/links", `{"incident":"https://x.example"}`); w.Code != 400 {
			t.Fatal("links without expectedRevision accepted", w.Code)
		}
		if w := call("editor", "POST", "/api/burns/"+id+"/links", links); w.Code != 200 || !strings.Contains(w.Body.String(), `"postmortemPublished":true`) {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call("editor", "POST", "/api/burns/"+id+"/links", links); w.Code != 409 {
			t.Fatal("stale links accepted", w.Code)
		}
		items := `{"items":[{"id":"define-slo","title":"Define an SLO that would have caught this","kind":"detect","owner":"ana","due":"2026-12-01"}],"expectedRevision":2}`
		if w := call("editor", "POST", "/api/burns/"+id+"/action-items", `{"items":[],"expectedRevision":2}`); w.Code != 400 {
			t.Fatal("standing action item removed", w.Code)
		}
		if w := call("editor", "POST", "/api/burns/"+id+"/action-items", items); w.Code != 200 || !strings.Contains(w.Body.String(), `"owner":"ana"`) {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call("viewer", "GET", "/api/action-items?slo=a&journey=b", ""); w.Code != 400 {
			t.Fatal("two action item filters accepted", w.Code)
		}
		if w := call("viewer", "GET", "/api/action-items?journey=checkout", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"items":[]`) {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call("viewer", "GET", "/api/burns?limit=0", ""); w.Code != 400 {
			t.Fatal("bad limit accepted", w.Code)
		}
	}
}

func TestIncidentAlertIntakeAcceptsAlertmanager(t *testing.T) {
	svc := service.New(store.NewMemory(), nil)
	svc.IncidentsEnabled = true
	grants := []tenancy.Grant{{Token: "alertmanager", Role: "editor"}, {Token: "agent", Role: "agent"}, {Token: "viewer", Role: "viewer"}}
	h, err := NewMulti([]Workspace{{Features: features.All(), ID: "alpha", Name: "Alpha", Service: svc, Grants: grants}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	post := func(token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/burns/alerts", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	webhook := `{"version":"4","groupKey":"{}:{alertname=\"PostgresDown\"}","status":"firing","receiver":"nines","groupLabels":{"alertname":"PostgresDown"},"commonLabels":{"alertname":"PostgresDown","severity":"critical","nines_journey":"purchase"},"commonAnnotations":{"summary":"Postgres primary is down"},"externalURL":"https://alertmanager.example","alerts":[{"status":"firing","labels":{},"annotations":{},"startsAt":"2026-11-22T12:00:00Z","generatorURL":"https://prometheus.example/graph"}]}`
	for _, token := range []string{"agent", "viewer"} {
		if w := post(token, webhook); w.Code != 403 {
			t.Fatalf("%s sent alerts: %d", token, w.Code)
		}
	}
	w := post("alertmanager", webhook)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"outcome":"opened"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	list, err := svc.ListIncidents(t.Context(), 10)
	if err != nil || len(list) != 1 || list[0].Title != "Postgres primary is down" || list[0].Signals[0].URL != "https://alertmanager.example" || list[0].DetectedBySLO {
		t.Fatal(list, err)
	}
	generic := `{"signals":[{"source":"pagerduty","key":"P123","status":"firing","title":"Payments degraded"}]}`
	if w := post("alertmanager", generic); w.Code != 200 || !strings.Contains(w.Body.String(), `"outcome":"opened"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, bad := range []string{`not json`, `{"signals":[{"source":"x","key":"k","status":"maybe"}]}`, `{"signals":[{"source":"x","key":"k","status":"firing","extra":1}]}`, `{"version":"4","alerts":[]}`} {
		if w := post("alertmanager", bad); w.Code != 400 {
			t.Fatalf("%s accepted: %d", bad, w.Code)
		}
	}
}

// An alerts credential sends alerts and nothing else, so a leaked
// Alertmanager token cannot read the tenant or change a definition.
func TestAlertsRoleOnlySendsAlerts(t *testing.T) {
	svc := service.New(store.NewMemory(), nil)
	svc.IncidentsEnabled = true
	grants := []tenancy.Grant{{Token: "alertmanager", Role: AlertsRole}}
	h, err := NewMulti([]Workspace{{Features: features.All(), ID: "alpha", Name: "Alpha", Service: svc, Grants: grants}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string) int {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer alertmanager")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if code := call("POST", "/api/burns/alerts", `{"signals":[{"source":"pagerduty","key":"P1","status":"firing","title":"Payments degraded"}]}`); code != 200 {
		t.Fatal("alerts token could not send alerts", code)
	}
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/slos", ""},
		{"GET", "/api/burns", ""},
		{"POST", "/api/resources/apply", "apiVersion: nines.dev/v1beta1"},
		{"POST", "/api/burns/x/links", "{}"},
	} {
		if code := call(c.method, c.path, c.body); code != 403 {
			t.Errorf("alerts token reached %s %s: %d", c.method, c.path, code)
		}
	}
}
