package service_test

import (
	"context"
	"strings"
	"testing"

	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
)

// A field of an experimental feature that is turned off is stored but does
// nothing, and planning says so.
func TestPlanNotesAnExperimentalFieldWhileItsFeatureIsOff(t *testing.T) {
	d, err := model.ParseDefinition([]byte(betaSLO + `  errorBudgetPolicy:
    owner: search
    runbookURL: https://runbooks.example/search
    postmortemAbove: 0.2
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, on := range []bool{false, true} {
		svc := service.New(store.NewMemory(), nil)
		svc.IncidentsEnabled = on
		plan, err := svc.PlanDefinition(context.Background(), d)
		if err != nil {
			t.Fatal(err)
		}
		noted := strings.Contains(strings.Join(plan.Notes, "\n"), "postmortemAbove is experimental")
		if noted == on {
			t.Fatalf("burns on=%v: notes %v", on, plan.Notes)
		}
	}
}
