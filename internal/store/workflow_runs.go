package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
)

// WorkflowRunStore keeps runs of tenant workflows.
//
// CreateWorkflowRun stores a new run, or returns the existing run for the
// same workflow and trigger event (created is then false), so a trigger
// that fires twice starts one run. ClaimWorkflowRun leases one queued or
// running run whose lease has expired, so one worker executes it at a time
// across replicas. UpdateWorkflowRun writes a run at its current version,
// sets its lease (zero releases it) and returns it at the next version.
type WorkflowRunStore interface {
	CreateWorkflowRun(ctx context.Context, run v1.WorkflowRun) (v1.WorkflowRun, bool, error)
	WorkflowRun(ctx context.Context, id string) (v1.WorkflowRun, error)
	WorkflowRuns(ctx context.Context, workflow string, limit int) ([]v1.WorkflowRun, error)
	ClaimWorkflowRun(ctx context.Context, now time.Time, lease time.Duration) (v1.WorkflowRun, bool, error)
	UpdateWorkflowRun(ctx context.Context, run v1.WorkflowRun, leaseUntil time.Time) (v1.WorkflowRun, error)
}

type workflowRunRow struct {
	run   v1.WorkflowRun
	lease time.Time
}

func claimable(state string) bool { return state == "queued" || state == "running" }

func (m *Memory) CreateWorkflowRun(ctx context.Context, run v1.WorkflowRun) (v1.WorkflowRun, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.workflowRuns == nil {
		m.workflowRuns = map[string]workflowRunRow{}
	}
	for _, row := range m.workflowRuns {
		if row.run.Workflow == run.Workflow && row.run.Trigger.EventKey == run.Trigger.EventKey {
			return copyJSON(row.run), false, ctx.Err()
		}
	}
	if _, ok := m.workflowRuns[run.ID]; ok {
		return v1.WorkflowRun{}, false, model.ErrConflict
	}
	run.Version = 1
	m.workflowRuns[run.ID] = workflowRunRow{run: copyJSON(run)}
	return run, true, ctx.Err()
}

func (m *Memory) WorkflowRun(ctx context.Context, id string) (v1.WorkflowRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.workflowRuns[id]
	if !ok {
		return v1.WorkflowRun{}, model.ErrNotFound
	}
	return copyJSON(row.run), ctx.Err()
}

func (m *Memory) WorkflowRuns(ctx context.Context, workflow string, limit int) ([]v1.WorkflowRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []v1.WorkflowRun{}
	for _, row := range m.workflowRuns {
		if workflow == "" || row.run.Workflow == workflow {
			out = append(out, copyJSON(row.run))
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].CreatedAt.Equal(out[b].CreatedAt) {
			return out[a].ID > out[b].ID
		}
		return out[a].CreatedAt.After(out[b].CreatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, ctx.Err()
}

func (m *Memory) ClaimWorkflowRun(ctx context.Context, now time.Time, lease time.Duration) (v1.WorkflowRun, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var pick *workflowRunRow
	for id, row := range m.workflowRuns {
		if !claimable(row.run.State) || row.lease.After(now) {
			continue
		}
		if pick == nil || row.run.CreatedAt.Before(pick.run.CreatedAt) {
			r := m.workflowRuns[id]
			pick = &r
		}
	}
	if pick == nil {
		return v1.WorkflowRun{}, false, ctx.Err()
	}
	pick.lease = now.Add(lease)
	m.workflowRuns[pick.run.ID] = *pick
	return copyJSON(pick.run), true, ctx.Err()
}

func (m *Memory) UpdateWorkflowRun(ctx context.Context, run v1.WorkflowRun, leaseUntil time.Time) (v1.WorkflowRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.workflowRuns[run.ID]
	if !ok {
		return v1.WorkflowRun{}, model.ErrNotFound
	}
	if row.run.Version != run.Version {
		return v1.WorkflowRun{}, model.ErrRevisionConflict
	}
	run.Version++
	m.workflowRuns[run.ID] = workflowRunRow{run: copyJSON(run), lease: leaseUntil}
	return run, ctx.Err()
}

func (p *Postgres) CreateWorkflowRun(ctx context.Context, run v1.WorkflowRun) (v1.WorkflowRun, bool, error) {
	run.Version = 1
	b, err := json.Marshal(run)
	if err != nil {
		return run, false, err
	}
	_, err = p.pool.Exec(ctx, "INSERT INTO workflow_runs(id,workflow,event_key,state,created_at,version,document) VALUES($1,$2,$3,$4,$5,1,$6)", run.ID, run.Workflow, run.Trigger.EventKey, run.State, run.CreatedAt, b)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		var existing []byte
		if err = p.pool.QueryRow(ctx, "SELECT document FROM workflow_runs WHERE workflow=$1 AND event_key=$2", run.Workflow, run.Trigger.EventKey).Scan(&existing); err != nil {
			return v1.WorkflowRun{}, false, err
		}
		var out v1.WorkflowRun
		return out, false, json.Unmarshal(existing, &out)
	}
	return run, err == nil, err
}

func scanRun(row pgx.Row) (v1.WorkflowRun, error) {
	var b []byte
	var r v1.WorkflowRun
	if err := row.Scan(&b); errors.Is(err, pgx.ErrNoRows) {
		return r, model.ErrNotFound
	} else if err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

func (p *Postgres) WorkflowRun(ctx context.Context, id string) (v1.WorkflowRun, error) {
	return scanRun(p.pool.QueryRow(ctx, "SELECT document FROM workflow_runs WHERE id=$1", id))
}

func (p *Postgres) WorkflowRuns(ctx context.Context, workflow string, limit int) ([]v1.WorkflowRun, error) {
	rows, err := p.pool.Query(ctx, "SELECT document FROM workflow_runs WHERE ($1='' OR workflow=$1) ORDER BY created_at DESC, id DESC LIMIT $2", workflow, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []v1.WorkflowRun{}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (p *Postgres) ClaimWorkflowRun(ctx context.Context, now time.Time, lease time.Duration) (v1.WorkflowRun, bool, error) {
	r, err := scanRun(p.pool.QueryRow(ctx, `UPDATE workflow_runs SET lease_until=$2 WHERE id=(
  SELECT id FROM workflow_runs WHERE state IN ('queued','running') AND (lease_until IS NULL OR lease_until<$1)
  ORDER BY created_at LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING document`, now, now.Add(lease)))
	if errors.Is(err, model.ErrNotFound) {
		return v1.WorkflowRun{}, false, nil
	}
	return r, err == nil, err
}

func (p *Postgres) UpdateWorkflowRun(ctx context.Context, run v1.WorkflowRun, leaseUntil time.Time) (v1.WorkflowRun, error) {
	expected := run.Version
	run.Version++
	b, err := json.Marshal(run)
	if err != nil {
		return run, err
	}
	var lease any
	if !leaseUntil.IsZero() {
		lease = leaseUntil
	}
	tag, err := p.pool.Exec(ctx, "UPDATE workflow_runs SET state=$2, version=$3, lease_until=$4, document=$5 WHERE id=$1 AND version=$6", run.ID, run.State, run.Version, lease, b, expected)
	if err != nil {
		return run, err
	}
	if tag.RowsAffected() != 1 {
		if _, readErr := p.WorkflowRun(ctx, run.ID); errors.Is(readErr, model.ErrNotFound) {
			return run, model.ErrNotFound
		}
		return run, model.ErrRevisionConflict
	}
	return run, nil
}
