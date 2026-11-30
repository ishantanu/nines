package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
)

func TestWorkflowRunStoreContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { workflowRunContract(t, store.NewMemory()) })
	t.Run("postgres", func(t *testing.T) { st, _ := postgres(t); workflowRunContract(t, st) })
}

func workflowRunContract(t *testing.T, st store.WorkflowRunStore) {
	ctx := context.Background()
	at := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	run := func(id, event string, created time.Time) v1.WorkflowRun {
		return v1.WorkflowRun{ID: id, Workflow: "triage", Revision: 2, State: "queued", Trigger: v1.WorkflowRunTrigger{Kind: "burnOpened", EventKey: event}, Steps: []v1.WorkflowRunStep{{ID: "a", Action: "captureEvidence", State: "pending"}}, CreatedAt: created, UpdatedAt: created}
	}
	first, created, err := st.CreateWorkflowRun(ctx, run("r1", "burnOpened:b1", at))
	if err != nil || !created || first.Version != 1 {
		t.Fatal(first, created, err)
	}
	again, created, err := st.CreateWorkflowRun(ctx, run("r2", "burnOpened:b1", at))
	if err != nil || created || again.ID != "r1" {
		t.Fatal("the same trigger event started a second run", again, created, err)
	}
	if _, _, err = st.CreateWorkflowRun(ctx, run("r3", "burnOpened:b2", at.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := st.ClaimWorkflowRun(ctx, at, time.Minute)
	if err != nil || !ok || claimed.ID != "r1" {
		t.Fatal("the oldest run was not claimed first", claimed, ok, err)
	}
	other, ok, err := st.ClaimWorkflowRun(ctx, at, time.Minute)
	if err != nil || !ok || other.ID != "r3" {
		t.Fatal("a leased run was claimed again", other, ok, err)
	}
	if _, ok, _ = st.ClaimWorkflowRun(ctx, at, time.Minute); ok {
		t.Fatal("a run was claimed while every run is leased")
	}
	claimed.State = "waiting_approval"
	updated, err := st.UpdateWorkflowRun(ctx, claimed, time.Time{})
	if err != nil || updated.Version != 2 {
		t.Fatal(updated, err)
	}
	if _, err = st.UpdateWorkflowRun(ctx, claimed, time.Time{}); !errors.Is(err, model.ErrRevisionConflict) {
		t.Fatal("a stale run update was accepted", err)
	}
	if _, ok, _ = st.ClaimWorkflowRun(ctx, at.Add(2*time.Minute), time.Minute); !ok {
		t.Fatal("an expired lease was not claimable")
	}
	if _, ok, _ = st.ClaimWorkflowRun(ctx, at.Add(2*time.Minute), time.Minute); ok {
		t.Fatal("a run waiting for approval was claimed")
	}
	list, err := st.WorkflowRuns(ctx, "triage", 10)
	if err != nil || len(list) != 2 || list[0].ID != "r3" {
		t.Fatal("runs are not newest first", list, err)
	}
	if got, err := st.WorkflowRun(ctx, "r1"); err != nil || got.State != "waiting_approval" {
		t.Fatal(got, err)
	}
	if _, err = st.WorkflowRun(ctx, "missing"); !errors.Is(err, model.ErrNotFound) {
		t.Fatal(err)
	}
}
