package httpapi

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ishantanu/nines/internal/automation"
	"github.com/ishantanu/nines/internal/features"
	"github.com/ishantanu/nines/internal/identity"
	"github.com/ishantanu/nines/internal/intentflow"
	"github.com/ishantanu/nines/internal/investigation"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/replay"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/slotemplates"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
	"github.com/ishantanu/nines/internal/testtelemetry"
	"github.com/ishantanu/nines/internal/workflow"
)

// routeAccess says who may call every tenant route the server registers. A
// new route fails TestEveryRouteEnforcesItsRole until it is listed here, so
// nobody can add one without deciding who may use it.
var routeAccess = []struct {
	roles  []string
	routes []string
}{
	// Everyone in the tenant reads, and prepares changes without saving them.
	{[]string{"owner", "editor", "agent", "viewer"}, []string{
		"GET /api/access",
		"GET /api/action-items",
		"GET /api/bindings/{id}",
		"GET /api/bindings/{id}/health",
		"GET /api/bindings/{id}/manifest",
		"GET /api/burns",
		"GET /api/burns/{id}",
		"GET /api/connections",
		"GET /api/connections/{connection}/metrics",
		"GET /api/connections/{connection}/native-slo-draft",
		"GET /api/connections/{connection}/native-slos",
		"GET /api/connections/{connection}/telemetry",
		"GET /api/dependency-discovery/kubernetes",
		"GET /api/dependency-maps/{id}",
		"GET /api/dependency-maps/{id}/composition",
		"GET /api/dependency-maps/{id}/manifest",
		"GET /api/dependency-maps/{id}/view",
		"GET /api/events",
		"GET /api/gitops",
		"GET /api/intent-context",
		"GET /api/intent-conversations",
		"GET /api/intent-conversations/capabilities",
		"GET /api/intent-conversations/usage",
		"GET /api/intent-conversations/{id}",
		"GET /api/intent-conversations/{id}/activation",
		"GET /api/intent-conversations/{id}/audit",
		"GET /api/intent-conversations/{id}/change-set/kubernetes",
		"GET /api/intent-conversations/{id}/change-set/rollback/kubernetes",
		"GET /api/intent-conversations/{id}/change-set/verification",
		"GET /api/intent-conversations/{id}/review-artifact",
		"GET /api/intent-conversations/{id}/status",
		"GET /api/intents/capabilities",
		"GET /api/investigations",
		"GET /api/investigations/capabilities",
		"GET /api/investigations/{id}",
		"GET /api/investigations/{id}/runs",
		"GET /api/investigations/{id}/runs/{run}",
		"GET /api/investigations/{id}/runs/{run}/events",
		"GET /api/journeys",
		"GET /api/journeys/{id}",
		"GET /api/journeys/{id}/context",
		"GET /api/journeys/{id}/gitops/drift",
		"GET /api/journeys/{id}/gitops/proposals",
		"GET /api/journeys/{id}/history",
		"GET /api/journeys/{id}/manifest",
		"GET /api/journeys/{id}/runs",
		"GET /api/journeys/{id}/visual-evaluations",
		"GET /api/resources/search",
		"GET /api/review-skills",
		"GET /api/review-skills/{id}/versions/{version}",
		"GET /api/session-replays",
		"GET /api/session-replays/privacy",
		"GET /api/session-replays/{id}",
		"GET /api/session-replays/{id}/events",
		"GET /api/skill-definitions",
		"GET /api/skill-definitions/{name}/revisions",
		"GET /api/skills",
		"GET /api/skills/{id}",
		"GET /api/slo-templates",
		"GET /api/slo-templates/{template}",
		"GET /api/slos",
		"GET /api/slos/{id}",
		"GET /api/slos/{id}/budget",
		"GET /api/slos/{id}/context",
		"GET /api/slos/{id}/customers",
		"GET /api/slos/{id}/evidence-links",
		"GET /api/slos/{id}/gitops/drift",
		"GET /api/slos/{id}/gitops/proposals",
		"GET /api/slos/{id}/history",
		"GET /api/slos/{id}/integration",
		"GET /api/slos/{id}/journeys",
		"GET /api/slos/{id}/manifest",
		"GET /api/slos/{id}/native-results",
		"GET /api/slos/{id}/quality",
		"GET /api/slos/{id}/retirement",
		"GET /api/slos/{id}/retirement/plan",
		"GET /api/slos/{id}/revisions",
		"GET /api/slos/{id}/revisions/{revision}",
		"GET /api/slos/{id}/rules",
		"GET /api/slos/{id}/samples",
		"GET /api/slos/{id}/status",
		"GET /api/topology/resources",
		"GET /api/visual-evaluations/capabilities",
		"GET /api/workflow-definitions",
		"GET /api/workflow-definitions/{name}/revisions",
		"GET /api/workflow-runs",
		"GET /api/workflow-runs/{id}",
		"GET /api/workflows",
		"GET /api/workflows/{id}",
		"GET /api/workspace",
		"POST /api/bindings/{id}/compile",
		"POST /api/dependency-discovery/kubernetes",
		"POST /api/intents/backtest",
		"POST /api/intents/candidates",
		"POST /api/intents/evidence",
		"POST /api/intents/plan",
		"POST /api/journeys/plan",
		"POST /api/migrations/convert",
		"POST /api/resources/plan",
		"POST /api/resources/validate",
		"POST /api/slo-templates/{template}/render",
		"POST /api/slos/compile",
		"POST /api/slos/{id}/rules/plan",
	}},
	// Agents also record evidence and propose changes for a person to review.
	{[]string{"owner", "editor", "agent"}, []string{
		"POST /api/intent-conversations",
		"POST /api/intent-conversations/{id}/cancel",
		"POST /api/intent-conversations/{id}/change-set",
		"POST /api/intent-conversations/{id}/evidence",
		"POST /api/intent-conversations/{id}/messages",
		"POST /api/intent-conversations/{id}/runs",
		"POST /api/intents/draft",
		"POST /api/investigations",
		"POST /api/investigations/{id}/evidence",
		"POST /api/investigations/{id}/messages",
		"POST /api/investigations/{id}/runs",
		"POST /api/investigations/{id}/runs/{run}/cancel",
		"POST /api/journeys/{id}/runs",
		"POST /api/session-replays/{id}/links",
		"POST /api/workflows",
	}},
	// People change definitions and approve what an agent prepared.
	{[]string{"owner", "editor"}, []string{
		"GET /api/audit",
		"GET /api/audit/archive",
		"GET /api/audit/{id}",
		"POST /api/burns/{id}/action-items",
		"POST /api/burns/{id}/links",
		"POST /api/gitops/proposals",
		"POST /api/intent-conversations/{id}/change-set/apply",
		"POST /api/intent-conversations/{id}/change-set/approve",
		"POST /api/intent-conversations/{id}/change-set/observe",
		"POST /api/intent-conversations/{id}/change-set/reject",
		"POST /api/intent-conversations/{id}/change-set/rollback",
		"POST /api/intent-conversations/{id}/change-set/rollback/apply",
		"POST /api/intent-conversations/{id}/change-set/rollback/approve",
		"POST /api/intent-conversations/{id}/change-set/rollback/reject",
		"POST /api/intent-conversations/{id}/selection",
		"POST /api/journeys/apply",
		"POST /api/journeys/{id}/visual-evaluations",
		"POST /api/journeys/{id}/visual-evaluations/{evaluation}/review",
		"POST /api/resources/apply",
		"POST /api/session-replays",
		"POST /api/skill-definitions/{name}/revisions/{revision}/approve",
		"POST /api/skill-definitions/{name}/revisions/{revision}/evaluations",
		"POST /api/slos",
		"POST /api/slos/{id}/collect",
		"POST /api/slos/{id}/samples",
		"POST /api/workflow-definitions/{name}/revisions/{revision}/approve",
		"POST /api/workflow-definitions/{name}/runs",
		"POST /api/workflow-runs/{id}/cancel",
		"POST /api/workflow-runs/{id}/steps/{step}/approve",
	}},
	{[]string{"owner", "editor", AlertsRole}, []string{
		"POST /api/burns/alerts",
	}},
	// Owners control access, connections, deployed rules and deletion.
	{[]string{"owner"}, []string{
		"DELETE /api/connections/{connection}",
		"DELETE /api/session-replays/{id}",
		"DELETE /api/team-access/members/{id}",
		"DELETE /api/team-access/service-accounts/{id}",
		"DELETE /api/team-access/teams/{id}",
		"GET /api/team-access",
		"GET /api/team-access/audit",
		"POST /api/connections",
		"POST /api/connections/{connection}/test",
		"POST /api/session-replays/{id}/archive",
		"POST /api/slos/{id}/retirement/apply",
		"POST /api/slos/{id}/retirement/retry",
		"POST /api/slos/{id}/rules/apply",
		"POST /api/slos/{id}/rules/automation",
		"POST /api/slos/{id}/rules/withdraw",
		"POST /api/team-access/members",
		"POST /api/team-access/service-accounts",
		"POST /api/team-access/teams",
		"POST /api/team-access/users",
		"POST /api/workflows/{id}/approve",
		"POST /api/workflows/{id}/reject",
		"PUT /api/connections/{connection}",
		"PUT /api/team-access/users/{id}",
	}},
	// Platform administration is a separate identity: no tenant role, not even
	// owner, reaches it.
	{nil, []string{
		"GET /api/platform/audit",
		"GET /api/platform/overview",
		"GET /api/platform/tenants/{tenant}/system-one",
		"GET /api/platform/users",
		"POST /api/platform/memberships/remove",
		"POST /api/platform/memberships/save",
		"POST /api/platform/system-one/save",
		"POST /api/platform/tenants/create",
		"POST /api/platform/tenants/delete",
		"POST /api/platform/tenants/rename",
		"POST /api/platform/tenants/retire",
		"POST /api/platform/users/create",
		"POST /api/platform/users/revoke-sessions",
		"POST /api/platform/users/setup-link",
		"POST /api/platform/users/update",
	}},
}

// computedRoutes are the source prefixes the server completes in a loop. The
// scan below cannot read those routes, so routeAccess lists them by hand.
var computedRoutes = []string{
	`"GET "+path`,
	`"GET "+path+"/{name}/revisions"`,
	`"POST "+path+"/{name}/revisions/{revision}/approve"`,
	`"POST /api/intent-conversations/{id}/change-set/"+path`,
}

// onlyAlpha appears in every definition that belongs to the alpha tenant.
const onlyAlpha = "belongs-to-alpha"

var (
	routeParameter = regexp.MustCompile(`\{[^}]+\}`)
	responseTime   = regexp.MustCompile(`\d{4}-\d\d-\d\dT[\d:.]+Z`)
)

// authorizationRouter serves three tenants with every feature and a token for
// each role, named tenant-role. Alpha has definitions, all named "sample".
func authorizationRouter(t *testing.T) *Router {
	t.Helper()
	now := time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)
	config, err := identity.ParseConfig([]byte("publicURL: http://127.0.0.1\nproviders:\n- id: local\n  name: Local\n  type: local\n"), func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"alpha", "beta", "retired"}
	auth, err := identity.New(context.Background(), config, identity.NewMemory(), map[string]bool{"alpha": true, "beta": true, "retired": true})
	if err != nil {
		t.Fatal(err)
	}
	workspaces := []Workspace{}
	for _, id := range ids {
		st := store.NewMemory()
		svc := service.New(st, nil)
		svc.TenantID = id
		svc.Now = func() time.Time { return now }
		svc.WorkflowsEnabled, svc.IncidentsEnabled = true, true
		grants := []tenancy.Grant{}
		for _, role := range []string{"owner", "editor", "agent", "viewer", AlertsRole} {
			grants = append(grants, tenancy.Grant{Token: id + "-" + role, Role: role})
		}
		workspaces = append(workspaces, Workspace{
			ID: id, Name: id, Service: svc, Features: features.All(), Grants: grants,
			Templates:           slotemplates.Default(),
			Workflows:           workflow.New(svc, workflow.NewMemory()),
			Investigations:      investigation.New(svc, investigation.NewMemory()),
			IntentConversations: intentflow.New(svc, intentflow.NewMemory()),
			Replays:             replay.New(svc, replay.NewMemory()),
			Automation:          &automation.Engine{Tenant: id, Service: svc, Runs: st},
		})
	}
	h, err := NewRouter(workspaces, slog.New(slog.DiscardHandler), auth)
	if err != nil {
		t.Fatal(err)
	}
	alpha := workspaces[0].Service
	// A binding can only be saved against a source that lists metrics.
	synthetic, _, err := testtelemetry.New()
	if err != nil {
		t.Fatal(err)
	}
	alpha.Collector = synthetic.Collector
	if err = alpha.Create(context.Background(), model.SLO{ID: "sample", Project: "shop", Name: onlyAlpha, Service: "api", Target: .99, WindowSeconds: 3600, StepSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	for _, manifest := range []string{
		"kind: CriticalUserJourney\nmetadata: {name: sample, project: shop}\nspec:\n  displayName: " + onlyAlpha + "\n  description: Buy.\n  owner: team\n  criticality: high\n  slos: [{id: sample, required: true}]\n  steps: [{id: pay, name: Pay, actor: user, sloRefs: [sample]}]\n",
		"kind: ServiceDependencyMap\nmetadata: {name: sample, project: shop}\nspec:\n  displayName: " + onlyAlpha + "\n  services: [{name: api, displayName: API, sloRefs: [sample]}, {name: db, displayName: DB}]\n  dependencies: [{caller: api, callee: db, critical: true}]\n",
		"kind: MeasurementBinding\nmetadata: {name: sample, project: shop}\nspec:\n  displayName: " + onlyAlpha + "\n  service: api\n  type: availability\n  metric: http_requests_total\n  labels: {service: api}\n  successLabels: {status: \"200\"}\n  scrapeInterval: 15s\n  observationPoint: Completed server requests\n",
	} {
		d, err := model.ParseDefinition([]byte("apiVersion: nines.dev/v1beta1\n" + manifest))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = alpha.ApplyDefinition(context.Background(), d, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err = h.Retire("retired"); err != nil {
		t.Fatal(err)
	}
	return h
}

// callRoute sends a request for a route with every parameter set to value.
func callRoute(h http.Handler, token, tenant, route, value string) *httptest.ResponseRecorder {
	method, path, _ := strings.Cut(route, " ")
	path = routeParameter.ReplaceAllLiteralString(path, value)
	var r *http.Request
	if method == http.MethodGet {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if tenant != "" {
		r.Header.Set(tenancy.Header, tenant)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func platformRoute(route string) bool { return strings.Contains(route, " /api/platform/") }

func TestEveryRouteEnforcesItsRole(t *testing.T) {
	listed := map[string]bool{}
	for _, group := range routeAccess {
		for _, route := range group.routes {
			if listed[route] {
				t.Errorf("%s is listed twice", route)
			}
			listed[route] = true
		}
	}
	for _, route := range registeredAPIRoutes(t) {
		if !listed[route] {
			t.Errorf("%s has no entry in routeAccess: decide which roles may call it", route)
		}
	}

	h := authorizationRouter(t)
	for _, group := range routeAccess {
		for _, route := range group.routes {
			if platformRoute(route) {
				for _, token := range []string{"", "alpha-owner", "alpha-viewer"} {
					if w := callRoute(h, token, "", route, "sample"); w.Code != http.StatusUnauthorized {
						t.Errorf("%s with token %q: HTTP %d, want 401", route, token, w.Code)
					}
				}
				continue
			}
			if w := callRoute(h, "", "alpha", route, "sample"); w.Code != http.StatusUnauthorized {
				t.Errorf("%s without a credential: HTTP %d, want 401", route, w.Code)
			}
			for _, role := range []string{"owner", "editor", "agent", "viewer", AlertsRole} {
				w := callRoute(h, "alpha-"+role, "alpha", route, "sample")
				if !slices.Contains(group.roles, role) {
					if w.Code != http.StatusForbidden {
						t.Errorf("%s as %s: HTTP %d, want 403: %s", route, role, w.Code, w.Body)
					}
					// A slash hidden in a parameter must not make the path look
					// like a route the role may call.
					for _, hidden := range []string{"x%2Frules%2Fplan", "x%2Fcompile", "x%2Frender", "x%2Fruns", "..%2Fslos"} {
						if w = callRoute(h, "alpha-"+role, "alpha", route, hidden); w.Code != http.StatusForbidden {
							t.Errorf("%s as %s with parameter %s: HTTP %d, want 403", route, role, hidden, w.Code)
						}
					}
					continue
				}
				if w.Code == http.StatusForbidden || w.Code == http.StatusUnauthorized {
					t.Errorf("%s as %s: HTTP %d, want it permitted: %s", route, role, w.Code, w.Body)
				}
				if w.Code == http.StatusMethodNotAllowed || w.Body.String() == "404 page not found\n" {
					t.Errorf("%s is not a route", route)
				}
			}
		}
	}
}

// No role in one tenant reaches another: not by naming it, and not by using
// the ID of something it owns.
func TestEveryRouteStaysInsideItsTenant(t *testing.T) {
	h := authorizationRouter(t)
	alpha := func() map[string]string {
		out := map[string]string{}
		for _, group := range routeAccess {
			for _, route := range group.routes {
				if strings.HasPrefix(route, "GET ") && !platformRoute(route) {
					// Some reports state the time they were read.
					body := callRoute(h, "alpha-owner", "alpha", route, "sample").Body.String()
					out[route] = responseTime.ReplaceAllString(body, "<time>")
				}
			}
		}
		return out
	}
	before := alpha()
	for _, route := range []string{
		"GET /api/slos", "GET /api/slos/{id}", "GET /api/slos/{id}/manifest", "GET /api/slos/{id}/context", "GET /api/slos/{id}/journeys",
		"GET /api/journeys", "GET /api/journeys/{id}", "GET /api/journeys/{id}/history", "GET /api/journeys/{id}/manifest",
		"GET /api/bindings/{id}", "GET /api/bindings/{id}/manifest", "GET /api/dependency-maps/{id}", "GET /api/dependency-maps/{id}/view",
		"GET /api/resources/search", "GET /api/topology/resources",
	} {
		if !strings.Contains(before[route], onlyAlpha) {
			t.Errorf("%s does not return alpha's definition, so it proves nothing about isolation: %s", route, before[route])
		}
	}
	for _, group := range routeAccess {
		for _, route := range group.routes {
			if platformRoute(route) {
				continue
			}
			for _, role := range []string{"owner", "viewer", AlertsRole} {
				if w := callRoute(h, "beta-"+role, "alpha", route, "sample"); w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "tenant access denied") {
					t.Errorf("%s in alpha as beta's %s: HTTP %d: %s", route, role, w.Code, w.Body)
				}
			}
			if w := callRoute(h, "beta-owner", "beta", route, "sample"); strings.Contains(w.Body.String(), onlyAlpha) {
				t.Errorf("%s in beta returned alpha's definition: %s", route, w.Body)
			}
		}
	}
	for route, body := range alpha() {
		if body != before[route] {
			t.Errorf("beta's requests changed alpha's %s:\n%s\n%s", route, before[route], body)
		}
	}
}

func TestRetiredTenantsRefuseEveryWrite(t *testing.T) {
	h := authorizationRouter(t)
	for _, group := range routeAccess {
		for _, route := range group.routes {
			if platformRoute(route) || strings.HasPrefix(route, "GET ") {
				continue
			}
			if w := callRoute(h, "retired-owner", "retired", route, "sample"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "tenant_retired") {
				t.Errorf("%s in a retired tenant: HTTP %d: %s", route, w.Code, w.Body)
			}
		}
	}
}

var (
	literalRoute  = regexp.MustCompile(`"((?:GET|POST|PUT|PATCH|DELETE) /api/[^"]*[^"/])"`)
	computedRoute = regexp.MustCompile(`"(?:GET|POST|PUT|PATCH|DELETE) (?:/api/[^"]*)?"\s*\+[^,]*`)
	anyMethodAPI  = regexp.MustCompile(`Handle(?:Func)?\("/api/[^"]+"`)
)

// registeredAPIRoutes finds the API routes in the server's Go source.
func registeredAPIRoutes(t *testing.T) []string {
	t.Helper()
	routes, computed := []string{}, []string{}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		source, err := os.ReadFile(path) // #nosec G304 G122 -- this repository's own source
		if err != nil {
			return err
		}
		for _, m := range literalRoute.FindAllStringSubmatch(string(source), -1) {
			routes = append(routes, m[1])
		}
		computed = append(computed, computedRoute.FindAllString(string(source), -1)...)
		if m := anyMethodAPI.FindString(string(source)); m != "" {
			t.Errorf("%s: %s answers every method: register one method per route", path, m)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(computed)
	want := slices.Clone(computedRoutes)
	slices.Sort(want)
	if !slices.Equal(computed, want) {
		t.Errorf("routes built in a loop changed: list them in routeAccess, then update computedRoutes\n got %q\nwant %q", computed, want)
	}
	if len(routes) < 100 {
		t.Fatalf("found only %d routes", len(routes))
	}
	return routes
}
