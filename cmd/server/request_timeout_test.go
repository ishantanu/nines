package main

import (
	"testing"
	"time"

	"github.com/ishantanu/nines/internal/httpapi"
)

func TestRequestTimeoutSetting(t *testing.T) {
	defer func(d time.Duration) { httpapi.RequestTimeout = d }(httpapi.RequestTimeout)
	if err := requestTimeout(""); err != nil || httpapi.RequestTimeout != 30*time.Second {
		t.Fatalf("unset: %v, %s; want the 30s default", err, httpapi.RequestTimeout)
	}
	if err := requestTimeout("45s"); err != nil || httpapi.RequestTimeout != 45*time.Second {
		t.Fatalf("45s: %v, %s", err, httpapi.RequestTimeout)
	}
	for _, bad := range []string{"soon", "0s", "500ms", "3m", "10m"} {
		if err := requestTimeout(bad); err == nil {
			t.Fatalf("%q was accepted", bad)
		}
	}
}
