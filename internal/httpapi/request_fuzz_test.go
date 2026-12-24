package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ishantanu/nines/examples"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
)

// fuzzRequests are the requests of the stable core that carry a body, with a
// body each accepts or refuses for a reason worth mutating.
var fuzzRequests = []struct{ path, contentType, body string }{
	{"/api/slos", "application/json", `{"id":"new","project":"demo","service":"s","name":"New","target":0.99,"windowSeconds":3600,"stepSeconds":60}`},
	{"/api/slos/checkout/samples", "application/json", `{"points":[{"time":"2026-10-18T12:00:00Z","good":99,"total":100}]}`},
	{"/api/slos/checkout/collect", "application/json", `{"from":"2026-10-18T11:00:00Z","to":"2026-10-18T12:00:00Z"}`},
	{"/api/slos/compile", "application/json", `{"metadata":{"name":"api","project":"demo"},"spec":{}}`},
	{"/api/slos/checkout/rules/plan", "application/json", `{}`},
	{"/api/slos/checkout/rules/apply", "application/json", `{"digest":"x"}`},
	{"/api/slos/checkout/rules/automation", "application/json", `{"enabled":true}`},
	{"/api/slos/checkout/rules/withdraw", "application/json", `{"digest":"x"}`},
	{"/api/slos/checkout/retirement/apply", "application/json", `{"digest":"x"}`},
	{"/api/resources/validate", "application/yaml", examples.APIAvailability},
	{"/api/resources/plan", "application/yaml", examples.APIAvailability},
	{"/api/resources/apply", "application/yaml", examples.APIAvailability},
	{"/api/journeys/plan", "application/json", `{"manifest":"kind: CriticalUserJourney","expectedRevision":0}`},
	{"/api/journeys/apply", "application/json", `{"manifest":"kind: CriticalUserJourney","expectedRevision":0}`},
	{"/api/migrations/convert", "application/json", `{"tool":"sloth","content":"version: prometheus/v1\nservice: api\nslos: []"}`},
	{"/api/burns/alerts", "application/json", `{"signals":[{"source":"pager","key":"1","status":"firing","title":"Checkout is failing","slos":["checkout"]}]}`},
	{"/api/burns/alerts", "application/json", `{"version":"4","status":"firing","alerts":[{"status":"firing","labels":{"alertname":"Burn","nines_slo":"checkout"},"startsAt":"2026-10-18T12:00:00Z","fingerprint":"a"}]}`},
	{"/api/slo-templates/http-availability/render", "application/yaml", "name: api\n"},
	{"/api/connections", "application/json", `{"id":"metrics","kind":"prometheus","url":"http://127.0.0.1:9090"}`},
	{"/api/gitops/proposals", "application/json", `{"kind":"ServiceLevelObjective","name":"checkout"}`},
	{"/api/dependency-discovery/kubernetes", "application/json", `{"project":"demo"}`},
	{"/api/intents/plan", "application/json", `{"goal":"99% of requests succeed"}`},
}

// FuzzAPIRequest checks that no request body makes the API fail internally:
// bad input is the client's error, never a 500 or a recovered panic.
func FuzzAPIRequest(f *testing.F) {
	for i, r := range fuzzRequests {
		f.Add(uint8(i), r.body) // #nosec G115 -- a short fixed list
	}
	now := time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, route uint8, body string) {
		target := fuzzRequests[int(route)%len(fuzzRequests)]
		svc := service.New(store.NewMemory(), nil)
		svc.Now = func() time.Time { return now }
		if err := svc.Create(context.Background(), model.SLO{ID: "checkout", Name: "Checkout", Project: "demo", Service: "s", Target: .99, WindowSeconds: 3600, StepSeconds: 60}); err != nil {
			t.Fatal(err)
		}
		var logs strings.Builder
		h := New(svc, "", slog.New(slog.NewTextHandler(&logs, nil)))
		r := httptest.NewRequest(http.MethodPost, target.path, strings.NewReader(body))
		r.Header.Set("Content-Type", target.contentType)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code == http.StatusNotFound && w.Body.String() == "404 page not found\n" || w.Code == http.StatusMethodNotAllowed {
			t.Fatalf("%s is not a route", target.path)
		}
		if w.Code == http.StatusInternalServerError {
			t.Fatalf("POST %s failed internally: %s\n%s", target.path, w.Body, logs.String())
		}
	})
}
