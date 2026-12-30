package datasources

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/ishantanu/nines/internal/identity"
	"github.com/ishantanu/nines/internal/store"
)

// An approved host may name a port, as the Helm chart documents. It then
// allows only that port; without one, any port.
func TestApprovedHostsMayNameAPort(t *testing.T) {
	r, err := New(context.Background(), identity.NewMemory(), "alpha", nil, map[string]bool{"any.test": true, "metrics.test:9090": true, "secure.test:443": true, "[::1]:9090": true}, nil, "", "", store.NewMemory())
	if err != nil {
		t.Fatal(err)
	}
	for url, allowed := range map[string]bool{
		"http://any.test":                    true,
		"http://any.test:1234":               true,
		"http://metrics.test:9090":           true,
		"http://METRICS.test:9090":           true,
		"http://metrics.test:9091":           false,
		"http://metrics.test":                false,
		"https://secure.test":                true,
		"http://secure.test":                 false,
		"http://[::1]:9090":                  true,
		"http://[::1]:9091":                  false,
		"http://other.test:9090":             false,
		"http://u:p@any.test":                false,
		"http://metrics.test:9090@evil.test": false,
	} {
		if got := r.validURL(url); got != allowed {
			t.Errorf("%s: allowed=%v, want %v", url, got, allowed)
		}
	}
}

// A collector in its own process follows the connections the server saves:
// new ones appear, replaced credentials take effect, deleted ones stop, and
// one it is not allowed to open is dropped rather than used as it was.
func TestRefreshFollowsAnotherProcess(t *testing.T) {
	ctx := context.Background()
	repo, st := identity.NewMemory(), store.NewMemory()
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	open := func(hosts ...string) *Registry {
		allowed := map[string]bool{}
		for _, h := range hosts {
			allowed[h] = true
		}
		r, err := New(ctx, repo, "alpha", nil, allowed, map[string]bool{"org": true}, key, "", st)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	server, collector := open("metrics.test", "new.test"), open("metrics.test")
	reported := []string{}
	refresh := func() {
		t.Helper()
		if err := collector.Refresh(ctx, func(name string, err error) {
			if err == nil {
				t.Error("reported without a reason")
			}
			reported = append(reported, name)
		}); err != nil {
			t.Fatal(err)
		}
	}
	in := Input{Name: "prod", Kind: "mimir", URL: "https://metrics.test", MimirOrgID: "org", BearerToken: "first-token", RulesEnabled: true}
	if _, err := server.Save(ctx, in); err != nil {
		t.Fatal(err)
	}
	refresh()
	first, ok := collector.Source("prod")
	if !ok || first.Collector == nil {
		t.Fatal("a connection added on the server did not reach the collector")
	}
	refresh()
	if same, _ := collector.Source("prod"); same.Collector != first.Collector {
		t.Fatal("an unchanged connection was reopened")
	}

	in.ExpectedVersion, in.BearerToken = 1, "second-token"
	if _, err := server.Save(ctx, in); err != nil {
		t.Fatal(err)
	}
	refresh()
	if target, _ := collector.Target("prod"); target.BearerToken != "second-token" {
		t.Fatal("the collector kept a replaced credential")
	}

	// Deleted and added again at the same version, with another credential.
	if err := server.Delete(ctx, "prod", 2); err != nil {
		t.Fatal(err)
	}
	refresh()
	if _, ok := collector.Source("prod"); ok {
		t.Fatal("the collector kept a deleted connection")
	}

	in.ExpectedVersion, in.BearerToken = 0, "third-token"
	if _, err := server.Save(ctx, in); err != nil {
		t.Fatal(err)
	}
	refresh()
	in.ExpectedVersion, in.URL = 1, "https://new.test"
	in.BearerToken = "fourth-token"
	if _, err := server.Save(ctx, in); err != nil {
		t.Fatal(err)
	}
	refresh()
	refresh()
	if _, ok := collector.Source("prod"); ok {
		t.Fatal("the collector kept using a connection it may not open")
	}
	if len(reported) != 1 || reported[0] != "prod" {
		t.Fatalf("want one report for prod, got %v", reported)
	}
}
