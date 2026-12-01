package httpapi

import (
	"net/http"
	"strconv"

	"github.com/ishantanu/nines/internal/automation"

	"github.com/ishantanu/nines/internal/model"
)

// Tenant Workflows and Skills are saved through /api/resources/plan and
// /api/resources/apply like other definitions. These routes list them, show
// their revisions and approve a revision so it becomes active.

func (a *Server) automationList(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := a.Service.Automations(r.Context(), kind)
		if err != nil {
			a.fail(w, r, err)
			return
		}
		write(w, 200, map[string]any{"items": items})
	}
}

func (a *Server) automationRevisions(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := a.Service.AutomationRevisions(r.Context(), kind, r.PathValue("name"))
		if err != nil {
			a.fail(w, r, err)
			return
		}
		write(w, 200, map[string]any{"revisions": items})
	}
}

func (a *Server) automationApprove(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		revision, err := strconv.ParseInt(r.PathValue("revision"), 10, 64)
		if err != nil || revision < 1 {
			a.fail(w, r, model.Invalid("revision must be a positive number"))
			return
		}
		var req struct {
			Digest string `json:"digest"`
			Reason string `json:"reason"`
		}
		if err := decode(w, r, &req); err != nil {
			a.fail(w, r, err)
			return
		}
		if req.Digest == "" {
			a.fail(w, r, model.Invalid("digest is required: approve the revision you read"))
			return
		}
		out, err := a.Service.ApproveAutomation(r.Context(), kind, r.PathValue("name"), revision, req.Digest, req.Reason)
		if err != nil {
			a.fail(w, r, err)
			return
		}
		write(w, 200, out)
	}
}

func (a *Server) engine(w http.ResponseWriter, r *http.Request) *automation.Engine {
	if a.Workspace.Automation == nil {
		a.fail(w, r, model.ErrUnavailable)
	}
	return a.Workspace.Automation
}

func (a *Server) workflowRuns(w http.ResponseWriter, r *http.Request) {
	e := a.engine(w, r)
	if e == nil {
		return
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			a.fail(w, r, model.Invalid("limit must be 1 to 200"))
			return
		}
		limit = n
	}
	items, err := e.Runs.WorkflowRuns(r.Context(), r.URL.Query().Get("workflow"), limit)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	write(w, 200, map[string]any{"items": items})
}

func (a *Server) workflowRun(w http.ResponseWriter, r *http.Request) {
	e := a.engine(w, r)
	if e == nil {
		return
	}
	run, err := e.Runs.WorkflowRun(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, r, err)
		return
	}
	write(w, 200, run)
}

// workflowStart runs a workflow's approved revision now. Naming a burn gives
// the run that burn's context, as a test of a burn-triggered workflow.
func (a *Server) workflowStart(w http.ResponseWriter, r *http.Request) {
	e := a.engine(w, r)
	if e == nil {
		return
	}
	var req struct {
		Burn     string   `json:"burn"`
		SLOs     []string `json:"slos"`
		Journeys []string `json:"journeys"`
	}
	if err := decode(w, r, &req); err != nil {
		a.fail(w, r, err)
		return
	}
	run, err := e.StartManual(r.Context(), r.PathValue("name"), req.Burn, req.SLOs, req.Journeys)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	write(w, 200, run)
}

func (a *Server) workflowStepApprove(w http.ResponseWriter, r *http.Request) {
	e := a.engine(w, r)
	if e == nil {
		return
	}
	var req struct {
		ExpectedVersion int64  `json:"expectedVersion"`
		Reason          string `json:"reason"`
	}
	if err := decode(w, r, &req); err != nil {
		a.fail(w, r, err)
		return
	}
	run, err := e.Approve(r.Context(), r.PathValue("id"), r.PathValue("step"), req.ExpectedVersion, req.Reason)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	write(w, 200, run)
}

func (a *Server) workflowCancel(w http.ResponseWriter, r *http.Request) {
	e := a.engine(w, r)
	if e == nil {
		return
	}
	var req struct {
		ExpectedVersion int64 `json:"expectedVersion"`
	}
	if err := decode(w, r, &req); err != nil {
		a.fail(w, r, err)
		return
	}
	run, err := e.Cancel(r.Context(), r.PathValue("id"), req.ExpectedVersion)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	write(w, 200, run)
}

// skillEvaluate runs a Skill revision's evals: the contract tier without a
// model, or the behaviour tier with the tenant's review model.
func (a *Server) skillEvaluate(w http.ResponseWriter, r *http.Request) {
	e := a.engine(w, r)
	if e == nil {
		return
	}
	revision, err := strconv.ParseInt(r.PathValue("revision"), 10, 64)
	if err != nil || revision < 1 {
		a.fail(w, r, model.Invalid("revision must be a positive number"))
		return
	}
	var req struct {
		Tier string `json:"tier"`
	}
	if err := decode(w, r, &req); err != nil {
		a.fail(w, r, err)
		return
	}
	out, err := e.EvaluateSkill(r.Context(), r.PathValue("name"), revision, req.Tier)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	write(w, 200, out)
}
