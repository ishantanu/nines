package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
)

func TestAutomationStoreContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { automationContract(t, store.NewMemory()) })
	t.Run("postgres", func(t *testing.T) { st, _ := postgres(t); automationContract(t, st) })
}

func automationContract(t *testing.T, st store.AutomationStore) {
	ctx := context.Background()
	at := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	rev := func(digest string) model.AutomationRevision {
		return model.AutomationRevision{Kind: v1.WorkflowKind, Name: "triage", Digest: digest, Manifest: json.RawMessage(`{"kind":"Workflow"}`), SavedAt: at, SavedBy: "ana"}
	}
	first, err := st.SaveAutomation(ctx, rev("a"), 0)
	if err != nil || first.Revision != 1 {
		t.Fatal(first, err)
	}
	if again, err := st.SaveAutomation(ctx, rev("a"), 1); err != nil || again.Revision != 1 {
		t.Fatal("an unchanged save made a revision", again, err)
	}
	if _, err = st.SaveAutomation(ctx, rev("b"), 0); !errors.Is(err, model.ErrRevisionConflict) {
		t.Fatal("stale save accepted", err)
	}
	second, err := st.SaveAutomation(ctx, rev("b"), 1)
	if err != nil || second.Revision != 2 {
		t.Fatal(second, err)
	}
	approval := v1.AutomationApproval{By: "ben", At: at, Reason: "Reviewed."}
	if _, err = st.ApproveAutomation(ctx, v1.WorkflowKind, "triage", 2, "a", approval); !errors.Is(err, model.ErrRevisionConflict) {
		t.Fatal("approval of a different digest accepted", err)
	}
	if _, err = st.ApproveAutomation(ctx, v1.WorkflowKind, "triage", 2, "b", v1.AutomationApproval{By: "ana", At: at}); !errors.Is(err, model.ErrSelfApproval) {
		t.Fatal("the author approved their own revision", err)
	}
	if _, err = st.ApproveAutomation(ctx, v1.WorkflowKind, "triage", 9, "b", approval); !errors.Is(err, model.ErrNotFound) {
		t.Fatal(err)
	}
	approved, err := st.ApproveAutomation(ctx, v1.WorkflowKind, "triage", 2, "b", approval)
	if err != nil || approved.Approval == nil || approved.Approval.By != "ben" {
		t.Fatal(approved, err)
	}
	if _, err = st.ApproveAutomation(ctx, v1.WorkflowKind, "triage", 2, "b", v1.AutomationApproval{By: "cy", At: at}); err == nil {
		t.Fatal("a revision was approved twice")
	}
	list, err := st.AutomationRevisions(ctx, v1.WorkflowKind, "triage")
	if err != nil || len(list) != 2 || list[0].Approval != nil || list[1].Approval == nil {
		t.Fatal(list, err)
	}
	skill := rev("s")
	skill.Kind, skill.Name = v1.SkillKind, "triage"
	if _, err = st.SaveAutomation(ctx, skill, 0); err != nil {
		t.Fatal("a Skill shares a name with a Workflow", err)
	}
	all, err := st.Automations(ctx, "")
	if err != nil || len(all) != 2 || all[0][0].Kind != v1.SkillKind || len(all[1]) != 2 {
		t.Fatal(all, err)
	}
	if only, err := st.Automations(ctx, v1.WorkflowKind); err != nil || len(only) != 1 {
		t.Fatal(only, err)
	}
	if _, err = st.AutomationRevisions(ctx, v1.WorkflowKind, "missing"); !errors.Is(err, model.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestAutomationEvaluationsAreKeptPerTier(t *testing.T) {
	t.Run("memory", func(t *testing.T) { evaluationContract(t, store.NewMemory()) })
	t.Run("postgres", func(t *testing.T) { st, _ := postgres(t); evaluationContract(t, st) })
}

func evaluationContract(t *testing.T, st store.AutomationStore) {
	ctx := context.Background()
	r, err := st.SaveAutomation(ctx, model.AutomationRevision{Kind: v1.SkillKind, Name: "triage", Digest: "d", Manifest: json.RawMessage(`{}`), SavedBy: "ana"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	if _, err = st.RecordEvaluation(ctx, v1.SkillKind, "triage", r.Revision, "other", v1.SkillEvaluation{Tier: "contract"}); !errors.Is(err, model.ErrRevisionConflict) {
		t.Fatal("an evaluation of another digest was kept", err)
	}
	for _, e := range []v1.SkillEvaluation{{Tier: "contract", At: at, Passed: 1, Total: 2}, {Tier: "behaviour", At: at, Passed: 2, Total: 2}, {Tier: "contract", At: at.Add(time.Hour), Passed: 2, Total: 2}} {
		if _, err = st.RecordEvaluation(ctx, v1.SkillKind, "triage", r.Revision, "d", e); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := st.AutomationRevisions(ctx, v1.SkillKind, "triage")
	evals := list[0].Evaluations
	if len(evals) != 2 || evals[0].Tier != "behaviour" || evals[1].Tier != "contract" || evals[1].Passed != 2 {
		t.Fatalf("%+v", evals)
	}
	if _, err = st.RecordEvaluation(ctx, v1.SkillKind, "triage", 9, "d", v1.SkillEvaluation{Tier: "contract"}); !errors.Is(err, model.ErrNotFound) {
		t.Fatal(err)
	}
}
