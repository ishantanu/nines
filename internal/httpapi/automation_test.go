package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/automation"
	"github.com/ishantanu/nines/internal/model"

	"github.com/ishantanu/nines/internal/features"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/tenancy"
)

const testSkill = `apiVersion: nines.dev/v1beta1
kind: Skill
metadata: {name: checkout-triage, project: shop}
spec:
  displayName: Checkout triage
  scopeKinds: [ServiceLevelObjective]
  tools: [read_context]
  instructions: Separate observed facts from hypotheses.
`

const testWorkflow = `apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: weekly-review, project: shop}
spec:
  displayName: Weekly review
  trigger:
    manual: {}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: review
      runSkill: {skill: checkout-triage, question: 'Is the budget healthy?'}
`

func TestWorkflowsAndSkillsAreSavedThenApprovedByAnotherPerson(t *testing.T) {
	for _, gated := range []bool{true, false} {
		gates := features.All()
		if !gated {
			gates, _ = features.Parse("none")
		}
		svc := service.New(store.NewMemory(), nil)
		svc.WorkflowsEnabled = gated
		grants := []tenancy.Grant{{Token: "ana", Role: "editor"}, {Token: "ben", Role: "editor"}, {Token: "agent", Role: "agent"}, {Token: "viewer", Role: "viewer"}}
		h, err := NewMulti([]Workspace{{Features: gates, ID: "alpha", Name: "Alpha", Service: svc, Grants: grants}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil {
			t.Fatal(err)
		}
		call := func(token, method, path, body, match string) *httptest.ResponseRecorder {
			r := httptest.NewRequest(method, path, strings.NewReader(body))
			r.Header.Set("Authorization", "Bearer "+token)
			r.Header.Set("Content-Type", "application/json")
			if strings.HasPrefix(path, "/api/resources/") {
				r.Header.Set("Content-Type", "application/yaml")
			}
			if match != "" {
				r.Header.Set("If-Match", match)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w
		}
		if !gated {
			if w := call("ana", "POST", "/api/resources/apply", testSkill, `"0"`); w.Code != 400 || !strings.Contains(w.Body.String(), "workflows feature") {
				t.Fatal("a Skill was saved with workflows off", w.Code, w.Body.String())
			}
			if w := call("ana", "GET", "/api/workflow-definitions", "", ""); w.Code != 404 {
				t.Fatal("workflow definitions served with the gate off", w.Code)
			}
			continue
		}
		if w := call("ana", "POST", "/api/resources/apply", testWorkflow, `"0"`); w.Code != 400 || !strings.Contains(w.Body.String(), "unknown skill checkout-triage") {
			t.Fatal("a workflow saved before its skill", w.Code, w.Body.String())
		}
		if w := call("agent", "POST", "/api/resources/apply", testSkill, `"0"`); w.Code != 403 {
			t.Fatal("an agent saved a skill", w.Code)
		}
		if w := call("agent", "POST", "/api/resources/plan", testSkill, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"action":"create"`) || !strings.Contains(w.Body.String(), "other than its author") {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call("ana", "POST", "/api/resources/apply", testSkill, `"0"`); w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		w := call("ana", "POST", "/api/resources/apply", testWorkflow, `"0"`)
		var saved struct {
			Revision int64  `json:"revision"`
			Digest   string `json:"digest"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &saved) != nil || saved.Revision != 1 {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call("viewer", "GET", "/api/workflow-definitions", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"displayName":"Weekly review"`) || strings.Contains(w.Body.String(), `"active"`) {
			t.Fatal("an unapproved revision is active", w.Code, w.Body.String())
		}
		if w := call("ana", "GET", "/api/workflow-definitions", "", ""); !strings.Contains(w.Body.String(), `"canApprove":false`) {
			t.Fatal("the author is offered approval", w.Body.String())
		}
		if w := call("ben", "GET", "/api/workflow-definitions", "", ""); !strings.Contains(w.Body.String(), `"canApprove":true`) {
			t.Fatal("another editor is not offered approval", w.Body.String())
		}
		if w := call("agent", "GET", "/api/workflow-definitions", "", ""); !strings.Contains(w.Body.String(), `"canApprove":false`) {
			t.Fatal("an agent is offered approval", w.Body.String())
		}
		approve := "/api/workflow-definitions/weekly-review/revisions/1/approve"
		body := `{"digest":"` + saved.Digest + `","reason":"Read it."}`
		for _, token := range []string{"agent", "viewer"} {
			if w := call(token, "POST", approve, body, ""); w.Code != 403 {
				t.Fatalf("%s approved a workflow: %d", token, w.Code)
			}
		}
		if w := call("ana", "POST", approve, body, ""); w.Code != 400 || !strings.Contains(w.Body.String(), "someone other than") {
			t.Fatal("the author approved their own workflow", w.Code, w.Body.String())
		}
		if w := call("ben", "POST", approve, `{"digest":"stale"}`, ""); w.Code != 409 {
			t.Fatal("approval of a digest nobody read accepted", w.Code, w.Body.String())
		}
		if w := call("ben", "POST", approve, body, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"approval"`) {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call("viewer", "GET", "/api/workflow-definitions", "", ""); !strings.Contains(w.Body.String(), `"active"`) {
			t.Fatal("the approved revision is not active", w.Body.String())
		}
		if w := call("viewer", "GET", "/api/skill-definitions/checkout-triage/revisions", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"revision":1`) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}

func TestWorkflowRunsOverHTTP(t *testing.T) {
	st := store.NewMemory()
	svc := service.New(st, nil)
	svc.WorkflowsEnabled = true
	if err := svc.Create(t.Context(), model.SLO{ID: "checkout", Project: "shop", Name: "Checkout", Service: "api", Target: 0.99, WindowSeconds: 3600, StepSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	engine := &automation.Engine{Tenant: "alpha", Service: svc, Runs: st}
	grants := []tenancy.Grant{{Token: "ana", Role: "editor"}, {Token: "ben", Role: "editor"}, {Token: "agent", Role: "agent"}, {Token: "viewer", Role: "viewer"}}
	h, err := NewMulti([]Workspace{{Features: features.All(), ID: "alpha", Name: "Alpha", Service: svc, Grants: grants, Automation: engine}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	call := func(token, method, path, body, match string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		if strings.HasPrefix(path, "/api/resources/") {
			r.Header.Set("Content-Type", "application/yaml")
		}
		if match != "" {
			r.Header.Set("If-Match", match)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	manifest := `apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: check, project: shop}
spec:
  displayName: Check
  trigger:
    manual: {}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: approve
      requireApproval: {}
`
	w := call("ana", "POST", "/api/resources/apply", manifest, `"0"`)
	var saved struct {
		Digest string `json:"digest"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &saved) != nil {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call("ana", "POST", "/api/workflow-definitions/check/runs", `{"slos":["checkout"]}`, ""); w.Code != 400 || !strings.Contains(w.Body.String(), "no approved revision") {
		t.Fatal("an unapproved workflow started", w.Code, w.Body.String())
	}
	if w := call("ben", "POST", "/api/workflow-definitions/check/revisions/1/approve", `{"digest":"`+saved.Digest+`"}`, ""); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, token := range []string{"agent", "viewer"} {
		if w := call(token, "POST", "/api/workflow-definitions/check/runs", `{}`, ""); w.Code != 403 {
			t.Fatalf("%s started a workflow: %d", token, w.Code)
		}
	}
	if w := call("ana", "POST", "/api/workflow-definitions/check/runs", `{"slos":["missing"]}`, ""); w.Code != 400 {
		t.Fatal("a run named an unknown SLO", w.Code)
	}
	w = call("ana", "POST", "/api/workflow-definitions/check/runs", `{"slos":["checkout"]}`, "")
	var run v1.WorkflowRun
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &run) != nil || run.State != "queued" || run.Trigger.Kind != "manual" {
		t.Fatal(w.Code, w.Body.String())
	}
	engine.Work(t.Context())
	w = call("viewer", "GET", "/api/workflow-runs/"+run.ID, "", "")
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &run) != nil || run.State != "waiting_approval" {
		t.Fatal(w.Code, w.Body.String())
	}
	approve := "/api/workflow-runs/" + run.ID + "/steps/approve/approve"
	body := `{"expectedVersion":` + strconv.FormatInt(run.Version, 10) + `}`
	for _, token := range []string{"agent", "viewer"} {
		if w := call(token, "POST", approve, body, ""); w.Code != 403 {
			t.Fatalf("%s approved a workflow step: %d", token, w.Code)
		}
	}
	if w := call("ana", "POST", approve, body, ""); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	engine.Work(t.Context())
	if w := call("viewer", "GET", "/api/workflow-runs?workflow=check", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"succeeded"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call("viewer", "GET", "/api/workflow-runs?limit=0", "", ""); w.Code != 400 {
		t.Fatal("bad limit accepted", w.Code)
	}
	w = call("ana", "POST", "/api/workflow-definitions/check/runs", `{"slos":["checkout"]}`, "")
	_ = json.Unmarshal(w.Body.Bytes(), &run)
	if w := call("ana", "POST", "/api/workflow-runs/"+run.ID+"/cancel", `{"expectedVersion":`+strconv.FormatInt(run.Version, 10)+`}`, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"cancelled"`) {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestSkillEvaluationsOverHTTP(t *testing.T) {
	st := store.NewMemory()
	svc := service.New(st, nil)
	svc.WorkflowsEnabled = true
	engine := &automation.Engine{Tenant: "alpha", Service: svc, Runs: st}
	grants := []tenancy.Grant{{Token: "ana", Role: "editor"}, {Token: "agent", Role: "agent"}}
	h, err := NewMulti([]Workspace{{Features: features.All(), ID: "alpha", Name: "Alpha", Service: svc, Grants: grants, Automation: engine}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	call := func(token, method, path, body, match string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		if strings.HasPrefix(path, "/api/resources/") {
			r.Header.Set("Content-Type", "application/yaml")
		}
		if match != "" {
			r.Header.Set("If-Match", match)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	skill := testSkill + `  evals:
    - name: partial-coverage
      evidence: {resource: {id: checkout}, measurement: {dataStatus: partial, coverage: 0.5, target: 0.99, reliability: 1}}
      question: Is checkout within target?
      expect: {mustSay: [unknown], mustNotSay: [within target]}
`
	if w := call("ana", "POST", "/api/resources/apply", skill, `"0"`); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	path := "/api/skill-definitions/checkout-triage/revisions/1/evaluations"
	if w := call("agent", "POST", path, `{"tier":"contract"}`, ""); w.Code != 403 {
		t.Fatal("an agent ran an evaluation", w.Code)
	}
	if w := call("ana", "POST", path, `{"tier":"behaviour"}`, ""); w.Code != 400 || !strings.Contains(w.Body.String(), "no model is configured") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call("ana", "POST", path, `{"tier":"contract"}`, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"passed":1`) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call("ana", "GET", "/api/skill-definitions/checkout-triage/revisions", "", ""); !strings.Contains(w.Body.String(), `"tier":"contract"`) {
		t.Fatal("the evaluation was not kept on the revision", w.Body.String())
	}
}
