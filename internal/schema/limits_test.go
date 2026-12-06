package schema

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ishantanu/nines/internal/observability"
)

// A pool with the default session limits cancels a runaway statement, and a
// migration transaction lifts the limits so a long migration still completes.
func TestSessionLimitsCancelStatementsButNotMigrations(t *testing.T) {
	plain := database(t) // skips without TEST_DATABASE_URL
	ctx := context.Background()
	// The test pool's URL keeps its schema; shorten the statement limit so the
	// test does not wait out the 15s default.
	u, _ := url.Parse(plain.Config().ConnString())
	q := u.Query()
	q.Set("statement_timeout", "200ms")
	u.RawQuery = q.Encode()
	cfg, err := pgxpool.ParseConfig(u.String())
	if err != nil {
		t.Fatal(err)
	}
	observability.ConfigurePool(cfg)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var lock string
	if err = pool.QueryRow(ctx, "SHOW lock_timeout").Scan(&lock); err != nil || lock != "5s" {
		t.Fatalf("lock_timeout = %q, %v; want the 5s default", lock, err)
	}
	_, err = pool.Exec(ctx, "SELECT pg_sleep(1)")
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "57014" {
		t.Fatalf("slow statement error = %v, want query_canceled (57014)", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = Unbounded(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, "SELECT pg_sleep(0.5)"); err != nil {
		t.Fatalf("migration transaction was cut off: %v", err)
	}
	err = Apply(ctx, tx, "limits", []Migration{{ID: 1, Name: "slow", SQL: "SELECT pg_sleep(0.5)"}})
	if err != nil {
		t.Fatalf("slow migration: %v", err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// SET LOCAL ends with the transaction: the pool keeps its limit.
	var after string
	if err = pool.QueryRow(ctx, "SHOW statement_timeout").Scan(&after); err != nil || after != "200ms" {
		t.Fatalf("statement_timeout after migration = %q, %v; want 200ms", after, err)
	}
}
