package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"github.com/ishantanu/nines/internal/observability"
	"github.com/ishantanu/nines/internal/schema"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ishantanu/nines/internal/tenancy"
)

// TenantDatabaseURL creates a fixed schema and returns a DSN whose search_path
// contains only that tenant's schema. A missing table cannot fall through to
// another tenant's data. 'default' preserves the legacy configured schema.
func TenantDatabaseURL(ctx context.Context, base, id string) (string, error) {
	if !tenancy.ValidID(id) {
		return "", fmt.Errorf("invalid tenant ID")
	}
	if id == "default" {
		return base, nil
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return "", fmt.Errorf("tenant databases require a postgres:// URL")
	}
	config, err := pgxpool.ParseConfig(base)
	if err != nil {
		return "", err
	}
	schemaName := tenantSchema(config, id)
	observability.ConfigurePool(config)
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return "", err
	}
	defer pool.Close()
	if _, err = pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schemaName}.Sanitize()); err != nil {
		return "", err
	}
	query := u.Query()
	query.Set("search_path", schemaName)
	u.RawQuery = query.Encode()
	return strings.TrimSpace(u.String()), nil
}

// tenantSchema names a tenant's schema. It includes the configured base
// namespace so test or deployment namespaces sharing a database do not alias
// one another.
func tenantSchema(config *pgxpool.Config, id string) string {
	namespace := config.ConnConfig.RuntimeParams["search_path"]
	if namespace == "" {
		namespace = "public"
	}
	sum := sha256.Sum256([]byte(namespace + "\x00" + id))
	return "wp_tenant_" + hex.EncodeToString(sum[:16])
}

// DeleteTenantData drops a tenant's schema and everything in it: SLOs,
// samples, workflows, reviews, replays and connections. It cannot be undone.
// The default tenant, which uses the base schema, is refused.
func DeleteTenantData(ctx context.Context, base, id string) error {
	if !tenancy.ValidID(id) || id == "default" {
		return fmt.Errorf("refusing to delete data for tenant %q", id)
	}
	config, err := pgxpool.ParseConfig(base)
	if err != nil {
		return err
	}
	observability.ConfigurePool(config)
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return err
	}
	defer pool.Close()
	// Dropping a large tenant's schema can outlast the default statement
	// limit, so it runs without one, like a migration.
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := schema.Unbounded(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DROP SCHEMA IF EXISTS "+pgx.Identifier{tenantSchema(config, id)}.Sanitize()+" CASCADE")
		return err
	})
}
