package workflowhook

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A workflow's notify step is signed like journal events and verifies on
// the receiving side; a receiver that refuses it is reported.
func TestSendSignsWorkflowEvents(t *testing.T) {
	key := "01234567890123456789012345678901"
	var got Event
	var verr error
	status := http.StatusNoContent
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got, verr = Verify(body, r.Header, key, time.Now(), 5*time.Minute)
		w.WriteHeader(status)
	}))
	defer server.Close()
	d := &Dispatcher{Tenant: "alpha", Settings: Settings{Endpoint: server.URL, Key: key}, HTTP: server.Client()}
	event := Event{ID: "6f1c1f39-2b0e-4b37-9a4e-3a5f0b1f2c3d", Action: "workflow.notify", Outcome: "sent", At: time.Now().UTC(), Version: 1, Workflow: "triage", WorkflowRun: "run-1", Step: "tell", Message: "Checkout triage finished."}
	if err := d.Send(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	if verr != nil || got.Tenant != "alpha" || got.WorkflowRun != "run-1" || got.Message != "Checkout triage finished." {
		t.Fatal(got, verr)
	}
	status = http.StatusServiceUnavailable
	if err := d.Send(t.Context(), event); err == nil {
		t.Fatal("a refused delivery was reported as sent")
	}
}
