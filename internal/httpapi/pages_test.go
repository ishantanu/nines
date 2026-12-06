package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/ishantanu/nines/examples"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
)

var nextLink = regexp.MustCompile(`^<([^>]+)>; rel="next"$`)

// The SLO list pages by ID through Link headers, returning each SLO once, and
// stays a JSON array so a client that reads one page still works.
func TestSLOListPages(t *testing.T) {
	ctx := context.Background()
	svc := service.New(store.NewMemory(), nil)
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("slo-%d", i)
		if err := svc.Create(ctx, model.SLO{ID: id, Name: id, Project: "p", Service: "s", Target: .99, WindowSeconds: 3600, StepSeconds: 60}); err != nil {
			t.Fatal(err)
		}
	}
	h := New(svc, "secret", slog.New(slog.NewTextHandler(io.Discard, nil)))
	get := func(path string) (*httptest.ResponseRecorder, []service.SLOView) {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer secret")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out []service.SLOView
		if w.Code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
		}
		return w, out
	}

	w, all := get("/api/slos")
	if w.Code != 200 || len(all) != 5 || w.Header().Get("Link") != "" {
		t.Fatalf("default page: %d, %d items, Link %q", w.Code, len(all), w.Header().Get("Link"))
	}
	var ids []string
	path := "/api/slos?limit=2"
	for pages := 0; path != ""; pages++ {
		if pages > 5 {
			t.Fatal("paging did not end")
		}
		w, items := get(path)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		for _, v := range items {
			ids = append(ids, v.SLO.ID)
		}
		path = ""
		if m := nextLink.FindStringSubmatch(w.Header().Get("Link")); m != nil {
			path = m[1]
		}
	}
	if fmt.Sprint(ids) != "[slo-1 slo-2 slo-3 slo-4 slo-5]" {
		t.Fatalf("paged IDs = %v", ids)
	}
	for _, bad := range []string{"limit=0", "limit=501", "limit=ten", "cursor=***"} {
		if w, _ := get("/api/slos?" + bad); w.Code != 400 {
			t.Fatalf("%s: status %d, want 400", bad, w.Code)
		}
	}
}

// The journey list pages the same way.
func TestJourneyListPages(t *testing.T) {
	ctx := context.Background()
	svc := service.New(store.NewMemory(), nil)
	for _, id := range []string{"api-availability", "background-jobs"} {
		if err := svc.Create(ctx, model.SLO{ID: id, Name: id, Project: "demo", Service: "s", Target: .99, WindowSeconds: 60, StepSeconds: 60}); err != nil {
			t.Fatal(err)
		}
	}
	h := New(svc, "secret", slog.New(slog.NewTextHandler(io.Discard, nil)))
	do := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		b, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer secret")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, name := range []string{"c-journey", "a-journey", "b-journey"} {
		manifest := strings.Replace(examples.AgentResolution, "name: assisted-resolution", "name: "+name, 1)
		if w := do("POST", "/api/journeys/apply", map[string]any{"manifest": manifest, "expectedRevision": 0}); w.Code != 200 {
			t.Fatalf("apply %s: %d %s", name, w.Code, w.Body)
		}
	}
	var names []string
	path := "/api/journeys?limit=2"
	for pages := 0; path != ""; pages++ {
		if pages > 4 {
			t.Fatal("paging did not end")
		}
		w := do("GET", path, nil)
		var items []service.JourneyView
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &items) != nil {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		for _, v := range items {
			names = append(names, v.Resource.Manifest.Metadata.Name)
		}
		path = ""
		if m := nextLink.FindStringSubmatch(w.Header().Get("Link")); m != nil {
			path = m[1]
		}
	}
	if fmt.Sprint(names) != "[a-journey b-journey c-journey]" {
		t.Fatalf("paged journeys = %v", names)
	}
}
