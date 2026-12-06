package service

import (
	"context"
	"slices"
	"sync"

	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
)

// recentBurns is how many recent burn records budget decisions consider.
const recentBurns = 200

type incidentListKey struct{}

type incidentList struct {
	once sync.Once
	list []model.Incident
	err  error
}

// withIncidentList lets the budget decisions for many SLOs in one request
// share one read of the recent burn records instead of one read per SLO.
func withIncidentList(ctx context.Context) context.Context {
	return context.WithValue(ctx, incidentListKey{}, &incidentList{})
}

// recentIncidents reads the recent burn records, once per request when the
// context carries a shared list. Callers may append to an incident's action
// items, so each one is clipped to make an append copy rather than write into
// the shared list.
func recentIncidents(ctx context.Context, st store.IncidentStore) ([]model.Incident, error) {
	shared, ok := ctx.Value(incidentListKey{}).(*incidentList)
	if !ok {
		return st.Incidents(ctx, recentBurns)
	}
	shared.once.Do(func() {
		shared.list, shared.err = st.Incidents(ctx, recentBurns)
		for i := range shared.list {
			shared.list[i].ActionItems = slices.Clip(shared.list[i].ActionItems)
		}
	})
	return slices.Clone(shared.list), shared.err
}
