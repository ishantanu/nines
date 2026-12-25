package datasources

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/ishantanu/nines/internal/identity"
	"github.com/ishantanu/nines/internal/store"
)

// Someone who edits a connection cannot send its saved credential to another
// address without knowing the credential.
func TestSavedCredentialsStayWithTheirAddress(t *testing.T) {
	ctx := context.Background()
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	hosts := map[string]bool{"metrics.test": true, "other.test": true}
	saved := Input{Name: "prod", Kind: "mimir", URL: "https://metrics.test/prometheus", MimirOrgID: "alpha-org", BearerToken: "first-private-token", RulesEnabled: true, RulerURL: "https://metrics.test/ruler"}
	open := func() *Registry {
		r, err := New(ctx, identity.NewMemory(), "alpha", map[string]bool{"primary": true}, hosts, map[string]bool{"alpha-org": true}, key, t.TempDir(), store.NewMemory())
		if err != nil {
			t.Fatal(err)
		}
		if _, err = r.Save(ctx, saved); err != nil {
			t.Fatal(err)
		}
		return r
	}
	edit := func(change func(*Input)) Input {
		in := saved
		in.ExpectedVersion, in.BearerToken = 1, ""
		change(&in)
		return in
	}
	for name, change := range map[string]func(*Input){
		"another host":       func(in *Input) { in.URL = "https://other.test/prometheus" },
		"another port":       func(in *Input) { in.URL = "https://metrics.test:9999/prometheus" },
		"clear text":         func(in *Input) { in.URL = "http://metrics.test/prometheus" },
		"another path":       func(in *Input) { in.URL = "https://metrics.test/other" },
		"another ruler":      func(in *Input) { in.RulerURL = "https://other.test/ruler" },
		"a blank credential": func(in *Input) { in.URL = "https://other.test"; in.Credentials = map[string]string{"bearerToken": ""} },
	} {
		r := open()
		in := edit(change)
		if _, err := r.Save(ctx, in); err == nil || !strings.Contains(err.Error(), "enter its credentials again") {
			t.Errorf("%s: saved credential followed the change: %v", name, err)
		}
		if target, _ := r.Target("prod"); target.QueryURL != saved.URL || target.RulerURL != saved.RulerURL {
			t.Errorf("%s: a refused change was applied: %+v", name, target)
		}
		in.Credentials, in.BearerToken = nil, "second-private-token"
		if _, err := r.Save(ctx, in); err != nil {
			t.Errorf("%s: refused with a new credential: %v", name, err)
		}
		if target, _ := r.Target("prod"); target.BearerToken != "second-private-token" {
			t.Errorf("%s: the new credential is not used", name)
		}
		r = open()
		in.BearerToken, in.ClearCredentials = "", true
		if _, err := r.Save(ctx, in); err != nil {
			t.Errorf("%s: refused with credentials cleared: %v", name, err)
		}
		if target, _ := r.Target("prod"); target.BearerToken != "" {
			t.Errorf("%s: cleared credential is still used", name)
		}
	}
	for name, change := range map[string]func(*Input){
		"nothing changed":             func(*Input) {},
		"trailing slash":              func(in *Input) { in.URL += "/" },
		"collection turned manual":    func(in *Input) { in.CollectionMode = "manual" },
		"rules off":                   func(in *Input) { in.RulesEnabled, in.RulerURL = false, "" },
		"ruler back to the query URL": func(in *Input) { in.RulerURL = "" },
	} {
		r := open()
		if _, err := r.Save(ctx, edit(change)); err != nil {
			t.Errorf("%s: asked for the credential again: %v", name, err)
		}
		if credentials, err := r.credentials(r.entries["prod"].record); err != nil || credentials["bearerToken"] != saved.BearerToken {
			t.Errorf("%s: the saved credential was lost: %v", name, err)
		}
	}
}

// Changing the address replaces every saved credential, so entering one of a
// provider's two keys never sends the other along.
func TestChangedAddressDropsEveryCredential(t *testing.T) {
	ctx := context.Background()
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	hosts := map[string]bool{"api.datadoghq.com": true, "api.datadoghq.eu": true}
	r, err := New(ctx, identity.NewMemory(), "alpha", map[string]bool{"primary": true}, hosts, nil, key, "", store.NewMemory())
	if err != nil {
		t.Fatal(err)
	}
	in := Input{Name: "dd", Kind: "datadog", URL: "https://api.datadoghq.com", Credentials: map[string]string{"apiKey": "first-api-key", "applicationKey": "first-application-key"}}
	if _, err = r.Save(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.ExpectedVersion, in.URL, in.Credentials = 1, "https://api.datadoghq.eu", map[string]string{"apiKey": "second-api-key"}
	if _, err = r.Save(ctx, in); err == nil {
		t.Fatal("the saved application key was sent to another site")
	}
}
