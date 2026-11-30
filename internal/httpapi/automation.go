package httpapi

import (
	"net/http"
	"strconv"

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
