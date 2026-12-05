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
