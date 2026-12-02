package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestEveryGetRouteAnswersTheDemo starts the real server in demo mode, finds
// every GET route it registers, fills path parameters from the demo's own
// lists, and requires that none answers with a server error. A 4xx is a
// valid answer for a route that needs something the demo lacks.
func TestEveryGetRouteAnswersTheDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("starts the whole server")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	const token = "route-tour-token-0123456789abcdef"
	t.Setenv("API_TOKEN", token)
	t.Setenv("NINES_FEATURES", "all")
	saved, savedArgs := flag.CommandLine, os.Args
	t.Cleanup(func() { flag.CommandLine, os.Args = saved, savedArgs })
	flag.CommandLine = flag.NewFlagSet("server", flag.ContinueOnError)
	os.Args = []string{"server", "-demo", "-addr", addr}
	done := make(chan error, 1)
	go func() { done <- run(slog.New(slog.NewTextHandler(io.Discard, nil))) }()
	t.Cleanup(func() {
		// run stops on the interrupt it is waiting for.
		_ = syscall.Kill(os.Getpid(), syscall.SIGINT)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("server stopped with %v", err)
			}
		case <-time.After(30 * time.Second):
			t.Error("server did not stop")
		}
	})

	base := "http://" + addr
	client := &http.Client{Timeout: 20 * time.Second}
	get := func(path string) (int, []byte) {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Nines-Tenant", "default")
		res, err := client.Do(req)
		if err != nil {
			return 0, nil
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
		return res.StatusCode, body
	}
	for i := 0; ; i++ {
		if code, _ := get("/healthz"); code == http.StatusOK {
			break
		}
		if i > 200 {
			t.Fatal("the demo server did not start")
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Collection and evaluation run in the background; give the demo its
	// first samples.
	time.Sleep(2 * time.Second)

	seedReview(t, base, token, client)
	routes := getRoutes(t)
	ids := map[string]string{}
	failures := []string{}
	visited := 0
	codes := map[int]int{}
	for _, route := range routes {
		path, ok := fill(route, ids, get)
		if !ok {
			if os.Getenv("ROUTE_TOUR_DEBUG") != "" {
				t.Logf("skipped %s", route)
			}
			continue
		}
		code, body := get(path)
		visited++
		codes[code]++
		if code == 0 || code >= 500 && !deliberate(code, body) {
			failures = append(failures, fmt.Sprintf("%s -> %d %s", path, code, strings.TrimSpace(string(body))))
		}
	}
	t.Logf("visited %d of %d GET routes; status codes %v", visited, len(routes), codes)
	if visited < len(routes)/2 {
		t.Errorf("visited only %d of %d GET routes", visited, len(routes))
	}
	if len(failures) > 0 {
		t.Errorf("server errors:\n%s", strings.Join(failures, "\n"))
	}
}

// seedReview adds what the demo does not start with: a review of an SLO
// with captured evidence and a completed evidence check.
func seedReview(t *testing.T, base, token string, client *http.Client) {
	t.Helper()
	call := func(method, path string, body any, out any) {
		t.Helper()
		var reader io.Reader
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			reader = strings.NewReader(string(b))
		}
		req, err := http.NewRequestWithContext(context.Background(), method, base+path, reader)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Nines-Tenant", "default")
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		raw, _ := io.ReadAll(res.Body)
		if res.StatusCode >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
		}
		if out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				t.Fatal(err)
			}
		}
	}
	var slo struct {
		SLO struct {
			Revision int `json:"revision"`
		} `json:"slo"`
	}
	call(http.MethodGet, "/api/slos/checkout-success", nil, &slo)
	const review = "6f1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f"
	var doc struct {
		Version int `json:"version"`
	}
	call(http.MethodPost, "/api/investigations", map[string]any{
		"id": review, "title": "Route tour",
		"scope": map[string]any{
			"kind": "ServiceLevelObjective", "resourceId": "checkout-success",
			"expectedRevision": slo.SLO.Revision,
			"at":               time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second).Format(time.RFC3339),
		},
	}, &doc)
	call(http.MethodPost, "/api/investigations/"+review+"/evidence", map[string]any{
		"id": "8a1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f", "expectedVersion": doc.Version,
	}, &doc)
	var skills struct {
		Items []struct {
			Metadata struct{ Name, Version string } `json:"metadata"`
			Digest   string                         `json:"digest"`
		} `json:"items"`
	}
	call(http.MethodGet, "/api/review-skills", nil, &skills)
	for _, s := range skills.Items {
		if s.Metadata.Name == "evidence-check" {
			call(http.MethodPost, "/api/investigations/"+review+"/runs", map[string]any{
				"id": "9a1c2a4e-1d2b-4c3d-9e8f-0a1b2c3d4e5f", "expectedVersion": doc.Version,
				"skill": map[string]string{"id": s.Metadata.Name, "version": s.Metadata.Version, "digest": s.Digest},
			}, nil)
		}
	}
}

var getRoute = regexp.MustCompile(`"GET (/api/[^"]*)"`)

func getRoutes(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, dir := range []string{"../../internal", "."} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range getRoute.FindAllStringSubmatch(string(b), -1) {
				seen[m[1]] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	out := make([]string, 0, len(seen))
	for r := range seen {
		// Streams stay open by design.
		if strings.HasSuffix(r, "/events") || strings.HasSuffix(r, "/stream") {
			continue
		}
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// deliberate is a structured unavailability answer, such as a workspace
// integration the demo does not configure, as opposed to a server fault.
func deliberate(code int, body []byte) bool {
	var answer struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	return code == http.StatusServiceUnavailable && json.Unmarshal(body, &answer) == nil &&
		answer.Error.Code != "" && !strings.Contains(answer.Error.Code, "internal")
}

var param = regexp.MustCompile(`\{([^}]+)\}`)

// Where a collection's items are listed, when not at the collection's own
// path, and fixed values for parameters that are not items of a list.
var (
	listedAt = map[string]string{
		"/api/bindings":        "/api/topology/resources?kind=MeasurementBinding",
		"/api/dependency-maps": "/api/topology/resources?kind=ServiceDependencyMap",
		"/api/connections":     "/api/workspace",
	}
	fixed = map[string]string{
		"revision": "1",
		"version":  "1.0.0",
	}
)

// fill replaces each path parameter with the first item of the collection
// above it, read from the demo. Routes whose collection is empty are skipped.
func fill(route string, ids map[string]string, get func(string) (int, []byte)) (string, bool) {
	path := strings.TrimSuffix(route, "{$}")
	for {
		loc := param.FindStringIndex(path)
		if loc == nil {
			return path, true
		}
		parent := strings.TrimSuffix(path[:loc[0]], "/")
		if value, ok := fixed[path[loc[0]+1:loc[1]-1]]; ok {
			path = path[:loc[0]] + value + path[loc[1]:]
			continue
		}
		id, ok := ids[parent]
		if !ok {
			list := parent
			if at, ok := listedAt[parent]; ok {
				list = at
			}
			code, body := get(list)
			if code == http.StatusOK {
				id = firstID(body)
			}
			ids[parent] = id
		}
		if id == "" {
			return "", false
		}
		path = path[:loc[0]] + id + path[loc[1]:]
	}
}

// firstID finds the identifier of the first item in a list response.
func firstID(body []byte) string {
	var v any
	if json.Unmarshal(body, &v) != nil {
		return ""
	}
	var list []any
	switch x := v.(type) {
	case []any:
		list = x
	case map[string]any:
		for _, key := range []string{"items", "burns", "tenants", "connections", "users", "templates", "skills"} {
			if l, ok := x[key].([]any); ok {
				list = l
				break
			}
		}
	}
	if len(list) == 0 {
		return ""
	}
	return idOf(list[0], 0)
}

func idOf(v any, depth int) string {
	m, ok := v.(map[string]any)
	if !ok || depth > 4 {
		return ""
	}
	for _, key := range []string{"id", "name"} {
		if s, ok := m[key].(string); ok && s != "" {
			return s
		}
	}
	for _, key := range []string{"slo", "metadata", "manifest", "resource", "journey"} {
		if s := idOf(m[key], depth+1); s != "" {
			return s
		}
	}
	return ""
}
