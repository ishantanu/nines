// Command e2e runs the Nines server for the browser end-to-end suite.
//
// The server gets an explicit list of environment variables, so a model
// provider key in the caller's shell never reaches it: the journeys make no
// model calls.
//
// It creates a fresh PostgreSQL database from TEST_DATABASE_URL, writes a
// one-tenant configuration with local accounts and every feature on, builds
// and starts the real server on NINES_E2E_ADDR, and drops the database when
// it is stopped. The admin password and the owner API token come from the
// environment, generated per run by the Playwright configuration; nothing
// here is a real credential.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

const tenants = `tenants:
  - id: e2e
    name: End-to-end
    access:
      - tokenEnv: API_TOKEN
        role: owner
    source:
      kind: prometheus
      url: http://127.0.0.1:9
`

const auth = `publicURLEnv: NINES_PUBLIC_URL
allowLoopbackAliases: true
sessionHours: 1
providers:
  - id: local
    name: Local account
    type: local
    allowDemoCredentials: true
    bootstrapUsername: admin
    bootstrapPasswordEnv: NINES_BOOTSTRAP_PASSWORD
bootstrap:
  - tenant: e2e
    provider: local
    subject: admin
    role: owner
platformAdmins:
  - provider: local
    subject: admin
`

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	base, addr := os.Getenv("TEST_DATABASE_URL"), os.Getenv("NINES_E2E_ADDR")
	if base == "" || addr == "" || os.Getenv("API_TOKEN") == "" || os.Getenv("NINES_BOOTSTRAP_PASSWORD") == "" {
		return errors.New("set TEST_DATABASE_URL, NINES_E2E_ADDR, API_TOKEN and NINES_BOOTSTRAP_PASSWORD")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	name := "nines_e2e_" + hex.EncodeToString(suffix)
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		return fmt.Errorf("connect to TEST_DATABASE_URL: %w", err)
	}
	defer func() { _ = admin.Close(context.Background()) }()
	dropStale(ctx, admin)
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		return fmt.Errorf("create the e2e database: %w", err)
	}
	defer func() {
		drop, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := admin.Exec(drop, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			log.Printf("drop the e2e database: %v", err)
		}
	}()
	u, err := url.Parse(base)
	if err != nil {
		return err
	}
	u.Path = "/" + name

	dir, err := os.MkdirTemp("", "nines-e2e-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	tenantsFile, authFile, binary := filepath.Join(dir, "tenants.yaml"), filepath.Join(dir, "auth.yaml"), filepath.Join(dir, "nines-server")
	if err = os.WriteFile(tenantsFile, []byte(tenants), 0o600); err != nil {
		return err
	}
	if err = os.WriteFile(authFile, []byte(auth), 0o600); err != nil {
		return err
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, "./cmd/server")
	build.Dir = repoRoot()
	build.Stdout, build.Stderr = os.Stderr, os.Stderr
	if err = build.Run(); err != nil {
		return fmt.Errorf("build the server: %w", err)
	}
	key := make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return err
	}
	server := exec.CommandContext(ctx, binary, "-addr", addr)
	// Only what the server needs: never the caller's whole environment,
	// which may hold model provider keys. The journeys never call a model.
	server.Env = append(passThrough("PATH", "HOME", "TMPDIR", "TZ"),
		"API_TOKEN="+os.Getenv("API_TOKEN"),
		"NINES_BOOTSTRAP_PASSWORD="+os.Getenv("NINES_BOOTSTRAP_PASSWORD"),
		"DATABASE_URL="+u.String(),
		"TENANTS_FILE="+tenantsFile,
		"AUTH_CONFIG_FILE="+authFile,
		"NINES_PUBLIC_URL=http://"+addr,
		"NINES_FEATURES=all",
		// Owners may add connections; nothing listens at these addresses.
		"NINES_SOURCE_HOSTS=127.0.0.1",
		"NINES_SOURCE_ENCRYPTION_KEY="+base64.StdEncoding.EncodeToString(key),
	)
	server.Stdout, server.Stderr = os.Stderr, os.Stderr
	server.Cancel = func() error { return server.Process.Signal(syscall.SIGTERM) }
	server.WaitDelay = 10 * time.Second
	fmt.Fprintf(os.Stderr, "e2e: serving on http://%s with database %s\n", addr, name)
	if err = server.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("server: %w", err)
	}
	return nil
}

// dropStale removes databases an earlier run could not drop, such as after
// being killed. Only this harness's own databases, and only those nothing is
// connected to.
func dropStale(ctx context.Context, admin *pgx.Conn) {
	rows, err := admin.Query(ctx, `SELECT datname FROM pg_database d WHERE datname LIKE 'nines\_e2e\_%' AND NOT EXISTS (SELECT 1 FROM pg_stat_activity a WHERE a.datname = d.datname)`)
	if err != nil {
		return
	}
	var stale []string
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			stale = append(stale, name)
		}
	}
	rows.Close()
	for _, name := range stale {
		if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()); err == nil {
			log.Printf("e2e: dropped stale database %s", name)
		}
	}
}

func passThrough(names ...string) []string {
	out := []string{}
	for _, name := range names {
		if v, ok := os.LookupEnv(name); ok {
			out = append(out, name+"="+v)
		}
	}
	return out
}

// repoRoot is the repository the harness runs from: the nearest parent
// with a go.mod.
func repoRoot() string {
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return dir
		}
	}
}
