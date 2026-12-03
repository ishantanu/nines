package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

func TestBudgetCIGateFailsClosedAndUsesTenantScope(t *testing.T) {
	for _, state := range []string{"proceed", "blocked", "review_required", "insufficient_evidence", "not_configured", "unexpected"} {
		t.Run(state, func(t *testing.T) {
			cliEnv(t)
			t.Setenv("NINES_API_KEY", "fixture-key")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/slos/api/budget" || r.URL.Query().Get("expectedRevision") != "3" || r.Header.Get("X-Nines-Tenant") != "alpha" || r.Header.Get("Authorization") != "Bearer fixture-key" {
					t.Error("scope or method changed", r.Method, r.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(v1.ErrorBudgetDecision{APIVersion: v1.APIVersion, Tenant: "alpha", SLOID: "api", Revision: 3, DefinitionDigest: "definition", PolicyDigest: "policy", SourceDigest: "source", State: state, QualityState: "usable", Evidence: &v1.BudgetEvidence{Coverage: 1, Total: 1000, Freshness: v1.Freshness{State: "fresh"}}, Advisory: true})
			}))
			defer server.Close()
			var out bytes.Buffer
			err := run([]string{"budget", "api", "--server", server.URL, "--tenant", "alpha", "--expected-revision", "3", "--check"}, &out)
			// Insufficient evidence is not a policy verdict and has its own
			// exit code; every other state that is not proceed refuses.
			want := map[string]int{"proceed": 0, "insufficient_evidence": 8}[state]
			if want == 0 && state != "proceed" {
				want = 7
			}
			if got := map[bool]int{true: 0, false: exitCode(err)}[err == nil]; got != want {
				t.Fatal("CI gate exit code", state, got, want, err)
			}
			if !json.Valid(out.Bytes()) {
				t.Fatal("machine decision output missing", out.String())
			}
		})
	}
}
func TestQualityCommandRequiresExplicitCohortRead(t *testing.T) {
	cliEnv(t)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "GET" || r.URL.Path != "/api/slos/api/quality" || (calls == 1 && r.URL.Query().Get("cohorts") != "") || (calls == 2 && r.URL.Query().Get("cohorts") != "true") {
			t.Error(r.URL)
		}
		_, _ = w.Write([]byte(`{"state":"limited","tenant":"alpha","sloId":"api","revision":1}`))
	}))
	defer server.Close()
	for _, extra := range [][]string{nil, {"--cohorts"}} {
		var out bytes.Buffer
		args := append([]string{"quality", "api", "--server", server.URL, "--tenant", "alpha"}, extra...)
		if err := run(args, &out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBudgetCIGateRejectsIncompleteOrMismatchedProceedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*v1.ErrorBudgetDecision)
	}{
		{"wrong revision", func(d *v1.ErrorBudgetDecision) { d.Revision = 4 }},
		{"wrong tenant", func(d *v1.ErrorBudgetDecision) { d.Tenant = "beta" }},
		{"missing evidence", func(d *v1.ErrorBudgetDecision) { d.Evidence = nil }},
		{"partial coverage", func(d *v1.ErrorBudgetDecision) { d.Evidence.Coverage = .5 }},
		{"stale evidence", func(d *v1.ErrorBudgetDecision) { d.Evidence.Freshness.State = "stale" }},
		{"missing policy", func(d *v1.ErrorBudgetDecision) { d.PolicyDigest = "" }},
	} {
		// Identity faults refuse outright; weak evidence is insufficient.
		want := map[string]int{"wrong revision": 7, "wrong tenant": 7, "missing policy": 7}[tc.name]
		if want == 0 {
			want = 8
		}
		t.Run(tc.name, func(t *testing.T) {
			cliEnv(t)
			d := v1.ErrorBudgetDecision{APIVersion: v1.APIVersion, Tenant: "alpha", SLOID: "api", Revision: 3, DefinitionDigest: "definition", PolicyDigest: "policy", SourceDigest: "source", State: "proceed", QualityState: "usable", Evidence: &v1.BudgetEvidence{Coverage: 1, Total: 1000, Freshness: v1.Freshness{State: "fresh"}}, Advisory: true}
			tc.change(&d)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(d)
			}))
			defer server.Close()
			var out bytes.Buffer
			err := run([]string{"budget", "api", "--server", server.URL, "--tenant", "alpha", "--expected-revision", "3", "--check"}, &out)
			if err == nil || exitCode(err) != want {
				t.Fatal("invalid proceed evidence passed the gate", err)
			}
		})
	}
}

// A team adopting the gate can let insufficient evidence through on purpose,
// with a warning, while a policy refusal still fails.
func TestBudgetCIGateAllowsInsufficientEvidenceOnlyWhenAsked(t *testing.T) {
	for state, want := range map[string]int{"insufficient_evidence": 0, "blocked": 7} {
		t.Run(state, func(t *testing.T) {
			cliEnv(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(v1.ErrorBudgetDecision{APIVersion: v1.APIVersion, Tenant: "alpha", SLOID: "api", Revision: 3, DefinitionDigest: "definition", PolicyDigest: "policy", SourceDigest: "source", State: state, QualityState: "limited", Advisory: true})
			}))
			defer server.Close()
			var out, errOut bytes.Buffer
			err := execute(context.Background(), []string{"budget", "api", "--server", server.URL, "--tenant", "alpha", "--check", "--allow-insufficient-evidence"}, &out, &errOut)
			if got := map[bool]int{true: 0, false: exitCode(err)}[err == nil]; got != want {
				t.Fatal(state, got, err)
			}
			if want == 0 && !strings.Contains(errOut.String(), "Warning: evidence is insufficient") {
				t.Fatalf("no warning: %q", errOut.String())
			}
		})
	}
}
