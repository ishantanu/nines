package schema_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ishantanu/nines/internal/identity"
	"github.com/ishantanu/nines/internal/intentflow"
	"github.com/ishantanu/nines/internal/investigation"
	"github.com/ishantanu/nines/internal/replay"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/workflow"
)

// Replicas started together migrate the same empty database at once, each
// opening every component. Every start succeeds and every migration is
// recorded exactly once.
func TestConcurrentStartsMigrateOnce(t *testing.T) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	const name = "migrate_concurrent_starts"
	// Identity derives its own schema from the search path.
	sum := sha256.Sum256([]byte(name))
	identitySchema := "waypoint_identity_" + hex.EncodeToString(sum[:6])
	drop := "DROP SCHEMA IF EXISTS " + name + " CASCADE; DROP SCHEMA IF EXISTS " + identitySchema + " CASCADE"
	if _, err = admin.Exec(ctx, drop+"; CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(context.Background(), drop) })
	u, _ := url.Parse(base)
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	dsn := u.String()

	type closer interface{ Close() }
	components := map[string]func() (any, error){
		"store":         func() (any, error) { return store.NewPostgres(ctx, dsn) },
		"identity":      func() (any, error) { return identity.NewPostgres(ctx, dsn) },
		"intent":        func() (any, error) { return intentflow.NewPostgres(ctx, dsn) },
		"investigation": func() (any, error) { return investigation.NewPostgres(ctx, dsn) },
		"replay":        func() (any, error) { return replay.NewPostgres(ctx, dsn) },
		"workflow":      func() (any, error) { return workflow.NewPostgres(ctx, dsn) },
	}
	const replicas = 2
	start := make(chan struct{})
	var group sync.WaitGroup
	errs := make(chan error, replicas*len(components))
	for replica := range replicas {
		for component, open := range components {
			group.Go(func() {
				<-start
				opened, err := open()
				if err != nil {
					errs <- fmt.Errorf("replica %d, %s: %w", replica, component, err)
					return
				}
				if c, ok := opened.(closer); ok {
					c.Close()
				}
			})
		}
	}
	close(start)
	group.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if t.Failed() {
		return
	}

	// Identity keeps its own schema and ledger; the rest share this one.
	rows, err := admin.Query(ctx, `SELECT component, count(*), count(DISTINCT id), max(id) FROM `+name+`.nines_schema_migrations GROUP BY component
 UNION ALL SELECT component, count(*), count(DISTINCT id), max(id) FROM `+identitySchema+`.nines_schema_migrations GROUP BY component`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var component string
		var total, distinct, latest int
		if err = rows.Scan(&component, &total, &distinct, &latest); err != nil {
			t.Fatal(err)
		}
		seen[component] = true
		if total != distinct || total != latest {
			t.Errorf("%s: %d rows, %d distinct, latest %d", component, total, distinct, latest)
		}
	}
	for component := range components {
		if !seen[component] {
			t.Errorf("%s recorded no migrations", component)
		}
	}
}
