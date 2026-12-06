package observability

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConfigurePoolBoundsConnectionAttempts(t *testing.T) {
	cfg, err := pgxpool.ParseConfig("postgres://nines@db.invalid/nines")
	if err != nil {
		t.Fatal(err)
	}
	ConfigurePool(cfg)
	if cfg.ConnConfig.ConnectTimeout != DefaultConnectTimeout {
		t.Fatalf("connect timeout = %s, want %s", cfg.ConnConfig.ConnectTimeout, DefaultConnectTimeout)
	}
	if _, ok := cfg.ConnConfig.Tracer.(PGTracer); !ok {
		t.Fatal("pool is not traced")
	}
	cfg, err = pgxpool.ParseConfig("postgres://nines@db.invalid/nines?connect_timeout=3")
	if err != nil {
		t.Fatal(err)
	}
	ConfigurePool(cfg)
	if cfg.ConnConfig.ConnectTimeout != 3*time.Second {
		t.Fatalf("connect timeout = %s, want the URL's 3s", cfg.ConnConfig.ConnectTimeout)
	}
}

func TestConfigurePoolSetsDefaultSessionLimits(t *testing.T) {
	cfg, err := pgxpool.ParseConfig("postgres://nines@db.invalid/nines?statement_timeout=60s")
	if err != nil {
		t.Fatal(err)
	}
	ConfigurePool(cfg)
	got := cfg.ConnConfig.RuntimeParams
	// The URL's own value wins; the others take the defaults.
	if got["statement_timeout"] != "60s" {
		t.Fatalf("statement_timeout = %q, want the URL's 60s", got["statement_timeout"])
	}
	if got["lock_timeout"] != "5s" || got["idle_in_transaction_session_timeout"] != "30s" {
		t.Fatalf("session limits = %v, want lock 5s and idle transaction 30s", got)
	}
	cfg, _ = pgxpool.ParseConfig("postgres://nines@db.invalid/nines")
	ConfigurePool(cfg)
	if cfg.ConnConfig.RuntimeParams["statement_timeout"] != "15s" {
		t.Fatalf("default statement_timeout = %q, want 15s", cfg.ConnConfig.RuntimeParams["statement_timeout"])
	}
}
