package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

	"github.com/jackc/pgx/v5"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
)

// AutomationStore keeps every revision of tenant Workflows and Skills.
// SaveAutomation adds a revision at the expected latest revision (0 for a new
// resource) and returns the current one unchanged when the digest is the
// same. ApproveAutomation records an approval on one revision, by someone
// other than its author, when the digest still matches.
type AutomationStore interface {
	SaveAutomation(ctx context.Context, next model.AutomationRevision, expected int64) (model.AutomationRevision, error)
	AutomationRevisions(ctx context.Context, kind, name string) ([]model.AutomationRevision, error)
	Automations(ctx context.Context, kind string) ([][]model.AutomationRevision, error)
	ApproveAutomation(ctx context.Context, kind, name string, revision int64, digest string, approval v1.AutomationApproval) (model.AutomationRevision, error)
	// RecordEvaluation keeps the latest evaluation per tier on a revision,
	// when the digest still matches.
	RecordEvaluation(ctx context.Context, kind, name string, revision int64, digest string, e v1.SkillEvaluation) (model.AutomationRevision, error)
}

func record(r *model.AutomationRevision, digest string, e v1.SkillEvaluation) error {
	if r.Digest != digest {
		return model.ErrRevisionConflict
	}
	kept := []v1.SkillEvaluation{}
	for _, old := range r.Evaluations {
		if old.Tier != e.Tier {
			kept = append(kept, old)
		}
	}
	r.Evaluations = append(kept, e)
	return nil
}

// change applies fn to one stored revision.
func (m *Memory) changeAutomation(ctx context.Context, kind, name string, revision int64, fn func(*model.AutomationRevision) error) (model.AutomationRevision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := m.automation[automationKey(kind, name)]
	for n := range list {
		if list[n].Revision == revision {
			if err := fn(&list[n]); err != nil {
				return model.AutomationRevision{}, err
			}
			return copyJSON(list[n]), ctx.Err()
		}
	}
	return model.AutomationRevision{}, model.ErrNotFound
}

func (m *Memory) RecordEvaluation(ctx context.Context, kind, name string, revision int64, digest string, e v1.SkillEvaluation) (model.AutomationRevision, error) {
	return m.changeAutomation(ctx, kind, name, revision, func(r *model.AutomationRevision) error { return record(r, digest, e) })
}

func (p *Postgres) RecordEvaluation(ctx context.Context, kind, name string, revision int64, digest string, e v1.SkillEvaluation) (model.AutomationRevision, error) {
	return p.changeAutomation(ctx, kind, name, revision, func(r *model.AutomationRevision) error { return record(r, digest, e) })
}

func (p *Postgres) changeAutomation(ctx context.Context, kind, name string, revision int64, fn func(*model.AutomationRevision) error) (model.AutomationRevision, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return model.AutomationRevision{}, err
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()
	var b []byte
	err = tx.QueryRow(ctx, "SELECT document FROM automation_revisions WHERE kind=$1 AND name=$2 AND revision=$3 FOR UPDATE", kind, name, revision).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AutomationRevision{}, model.ErrNotFound
	}
	if err != nil {
		return model.AutomationRevision{}, err
	}
	var r model.AutomationRevision
	if err = json.Unmarshal(b, &r); err != nil {
		return r, err
	}
	if err = fn(&r); err != nil {
		return model.AutomationRevision{}, err
	}
	if b, err = json.Marshal(r); err != nil {
		return r, err
	}
	if _, err = tx.Exec(ctx, "UPDATE automation_revisions SET document=$4 WHERE kind=$1 AND name=$2 AND revision=$3", kind, name, revision, b); err != nil {
		return r, err
	}
	return r, tx.Commit(ctx)
}

func automationKey(kind, name string) string { return kind + "/" + name }

func nextAutomation(current []model.AutomationRevision, next model.AutomationRevision, expected int64) (model.AutomationRevision, bool, error) {
	latest := int64(0)
	if n := len(current); n > 0 {
		latest = current[n-1].Revision
		if current[n-1].Digest == next.Digest && latest == expected {
			return current[n-1], false, nil
		}
	}
	if latest != expected {
		return model.AutomationRevision{}, false, model.ErrRevisionConflict
	}
	next.Revision, next.Approval = expected+1, nil
	return next, true, nil
}

func approve(r *model.AutomationRevision, digest string, approval v1.AutomationApproval) error {
	if r.Digest != digest {
		return model.ErrRevisionConflict
	}
	if r.SavedBy == approval.By {
		return model.ErrSelfApproval
	}
	if r.Approval != nil {
		return model.Invalid("revision %d is already approved", r.Revision)
	}
	r.Approval = &approval
	return nil
}

func (m *Memory) SaveAutomation(ctx context.Context, next model.AutomationRevision, expected int64) (model.AutomationRevision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.automation == nil {
		m.automation = map[string][]model.AutomationRevision{}
	}
	key := automationKey(next.Kind, next.Name)
	out, add, err := nextAutomation(m.automation[key], next, expected)
	if err != nil || !add {
		return out, err
	}
	m.automation[key] = append(m.automation[key], copyJSON(out))
	return out, ctx.Err()
}

func (m *Memory) AutomationRevisions(ctx context.Context, kind, name string) ([]model.AutomationRevision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := m.automation[automationKey(kind, name)]
	if len(list) == 0 {
		return nil, model.ErrNotFound
	}
	return copyJSON(list), ctx.Err()
}

func (m *Memory) Automations(ctx context.Context, kind string) ([][]model.AutomationRevision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := []string{}
	for key, list := range m.automation {
		if kind == "" || list[0].Kind == kind {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	out := [][]model.AutomationRevision{}
	for _, key := range keys {
		out = append(out, copyJSON(m.automation[key]))
	}
	return out, ctx.Err()
}

func (m *Memory) ApproveAutomation(ctx context.Context, kind, name string, revision int64, digest string, approval v1.AutomationApproval) (model.AutomationRevision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := m.automation[automationKey(kind, name)]
	for n := range list {
		if list[n].Revision == revision {
			if err := approve(&list[n], digest, approval); err != nil {
				return model.AutomationRevision{}, err
			}
			return copyJSON(list[n]), ctx.Err()
		}
	}
	return model.AutomationRevision{}, model.ErrNotFound
}

func (p *Postgres) SaveAutomation(ctx context.Context, next model.AutomationRevision, expected int64) (model.AutomationRevision, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return next, err
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended(current_schema() || ':' || $1,654239121))", automationKey(next.Kind, next.Name)); err != nil {
		return next, err
	}
	var current []model.AutomationRevision
	var b []byte
	err = tx.QueryRow(ctx, "SELECT document FROM automation_revisions WHERE kind=$1 AND name=$2 ORDER BY revision DESC LIMIT 1", next.Kind, next.Name).Scan(&b)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return next, err
	}
	if err == nil {
		var latest model.AutomationRevision
		if err = json.Unmarshal(b, &latest); err != nil {
			return next, err
		}
		current = append(current, latest)
	}
	out, add, err := nextAutomation(current, next, expected)
	if err != nil || !add {
		return out, err
	}
	if b, err = json.Marshal(out); err != nil {
		return out, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO automation_revisions(kind,name,revision,document) VALUES($1,$2,$3,$4)", out.Kind, out.Name, out.Revision, b); err != nil {
		return out, err
	}
	return out, tx.Commit(ctx)
}

func scanAutomation(rows pgx.Rows) ([]model.AutomationRevision, error) {
	defer rows.Close()
	out := []model.AutomationRevision{}
	for rows.Next() {
		var b []byte
		var r model.AutomationRevision
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (p *Postgres) AutomationRevisions(ctx context.Context, kind, name string) ([]model.AutomationRevision, error) {
	rows, err := p.pool.Query(ctx, "SELECT document FROM automation_revisions WHERE kind=$1 AND name=$2 ORDER BY revision", kind, name)
	if err != nil {
		return nil, err
	}
	out, err := scanAutomation(rows)
	if err == nil && len(out) == 0 {
		return nil, model.ErrNotFound
	}
	return out, err
}

func (p *Postgres) Automations(ctx context.Context, kind string) ([][]model.AutomationRevision, error) {
	rows, err := p.pool.Query(ctx, "SELECT document FROM automation_revisions WHERE ($1='' OR kind=$1) ORDER BY kind, name, revision", kind)
	if err != nil {
		return nil, err
	}
	all, err := scanAutomation(rows)
	if err != nil {
		return nil, err
	}
	out := [][]model.AutomationRevision{}
	for _, r := range all {
		if n := len(out); n > 0 && out[n-1][0].Kind == r.Kind && out[n-1][0].Name == r.Name {
			out[n-1] = append(out[n-1], r)
			continue
		}
		out = append(out, []model.AutomationRevision{r})
	}
	return out, nil
}

func (p *Postgres) ApproveAutomation(ctx context.Context, kind, name string, revision int64, digest string, approval v1.AutomationApproval) (model.AutomationRevision, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return model.AutomationRevision{}, err
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()
	var b []byte
	err = tx.QueryRow(ctx, "SELECT document FROM automation_revisions WHERE kind=$1 AND name=$2 AND revision=$3 FOR UPDATE", kind, name, revision).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AutomationRevision{}, model.ErrNotFound
	}
	if err != nil {
		return model.AutomationRevision{}, err
	}
	var r model.AutomationRevision
	if err = json.Unmarshal(b, &r); err != nil {
		return r, err
	}
	if err = approve(&r, digest, approval); err != nil {
		return model.AutomationRevision{}, err
	}
	if b, err = json.Marshal(r); err != nil {
		return r, err
	}
	if _, err = tx.Exec(ctx, "UPDATE automation_revisions SET document=$4 WHERE kind=$1 AND name=$2 AND revision=$3", kind, name, revision, b); err != nil {
		return r, err
	}
	return r, tx.Commit(ctx)
}
