package store_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/store"
)

// ReadPage returns the same records as Read, in ID order, in pages that
// neither overlap nor skip, with each SLO's own samples and windows.
func TestReadPage(t *testing.T) {
	t.Run("memory", func(t *testing.T) { readPage(t, store.NewMemory()) })
	t.Run("postgres", func(t *testing.T) { st, _ := postgres(t); readPage(t, st) })
}

func readPage(t *testing.T, st store.Store) {
	ctx := context.Background()
	at := time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)
	ids := []string{"b-slo", "a-slo", "c-slo", "e-slo", "d-slo"}
	for i, id := range ids {
		c := model.SLO{ID: id, Project: "p", Service: "api", Name: id, Target: .99, WindowSeconds: 3600, StepSeconds: 60}
		if err := st.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
		good := float64(90 + i)
		if err := st.Update(ctx, id, func(r *model.Record) error {
			r.Points[at.Unix()] = model.Point{Time: at, Good: good, Total: 100}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.ReadPage(ctx, "", 0); err == nil {
		t.Fatal("a zero limit was accepted")
	}
	var got []string
	after := ""
	for pages := 0; ; pages++ {
		if pages > 5 {
			t.Fatal("paging did not end")
		}
		page, err := st.ReadPage(ctx, after, 2)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range page {
			want, err := st.Read(ctx, r.SLO.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(r.Points, want.Points) || !reflect.DeepEqual(r.SLO, want.SLO) || !reflect.DeepEqual(r.Windows, want.Windows) {
				t.Fatalf("%s: page record differs from Read:\n%+v\n%+v", r.SLO.ID, r, want)
			}
			got = append(got, r.SLO.ID)
		}
		if len(page) < 2 {
			break
		}
		after = page[len(page)-1].SLO.ID
	}
	if fmt.Sprint(got) != "[a-slo b-slo c-slo d-slo e-slo]" {
		t.Fatalf("paged IDs = %v", got)
	}
}
