package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func runConfig(t *testing.T, path string, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := rootCommand(&options{}, &out, &errOut)
	root.SetArgs(append([]string{"--config", path}, args...))
	err := root.Execute()
	return out.String() + errOut.String(), err
}

// Contexts are saved privately, the first becomes current, another can be
// selected, and listing them reads no credentials.
func TestConfigContexts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nines", "config.yaml")

	if _, err := runConfig(t, path, "config", "set-context", "prod", "--server", "https://nines.example", "--tenant", "shop"); err != nil {
		t.Fatal(err)
	}
	if _, err := runConfig(t, path, "config", "set-context", "local", "--server", "http://127.0.0.1:8080/", "--tenant", "dev"); err != nil {
		t.Fatal(err)
	}
	out, err := runConfig(t, path, "config", "get-contexts")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"currentContext: prod", "https://nines.example", "http://127.0.0.1:8080", "tenant: dev"} {
		if !strings.Contains(out, want) {
			t.Errorf("get-contexts missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "127.0.0.1:8080/") {
		t.Error("the trailing slash was kept")
	}
	if _, err = runConfig(t, path, "config", "use-context", "local"); err != nil {
		t.Fatal(err)
	}
	if out, _ = runConfig(t, path, "config", "get-contexts"); !strings.Contains(out, "currentContext: local") {
		t.Errorf("use-context did not switch:\n%s", out)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("config is readable by others: %v", info.Mode())
		}
	}
}

func TestConfigContextsRejectBadInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	for name, args := range map[string][]string{
		"no tenant":         {"config", "set-context", "prod", "--server", "https://nines.example"},
		"no server":         {"config", "set-context", "prod", "--tenant", "shop"},
		"bad name":          {"config", "set-context", "Prod!", "--server", "https://nines.example", "--tenant", "shop"},
		"plain HTTP remote": {"config", "set-context", "prod", "--server", "http://nines.example", "--tenant", "shop"},
		"unknown context":   {"config", "use-context", "missing"},
	} {
		if _, err := runConfig(t, path, args...); err == nil {
			t.Errorf("%s: accepted %v", name, args)
		}
	}
}

func TestConfigRefusesAFileOthersCanRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("contexts: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Set the mode explicitly: a umask such as 077 would narrow WriteFile's.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runConfig(t, path, "config", "get-contexts"); err == nil {
		t.Error("read a configuration others can read")
	}
}
