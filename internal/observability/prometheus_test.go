package observability

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
)

func clearTelemetryEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"OTEL_SDK_DISABLED", "OTEL_TRACES_EXPORTER", "OTEL_METRICS_EXPORTER", "OTEL_LOGS_EXPORTER", "OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "OTEL_EXPORTER_OTLP_PROTOCOL", "OTEL_RESOURCE_ATTRIBUTES", "OTEL_EXPORTER_PROMETHEUS_HOST", "OTEL_EXPORTER_PROMETHEUS_PORT"} {
		t.Setenv(key, "")
	}
}

func TestMetricExportersList(t *testing.T) {
	clearTelemetryEnv(t)
	for _, test := range []struct {
		value, endpoint string
		otlp, prom, err bool
	}{
		{value: ""},
		{value: "", endpoint: "http://collector:4318", otlp: true},
		{value: "prometheus", prom: true},
		{value: "prometheus", endpoint: "http://collector:4318", prom: true},
		{value: "otlp,prometheus", endpoint: "http://collector:4318", otlp: true, prom: true},
		{value: " prometheus , otlp ", endpoint: "http://collector:4318", otlp: true, prom: true},
		{value: "otlp,prometheus", err: true},
		{value: "none"},
		{value: "none,prometheus", err: true},
		{value: "console", err: true},
	} {
		t.Setenv("OTEL_METRICS_EXPORTER", test.value)
		t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", test.endpoint)
		otlp, prom, err := metricExporters()
		if (err != nil) != test.err || otlp != test.otlp || prom != test.prom {
			t.Errorf("%q with endpoint %q: otlp=%v prom=%v err=%v", test.value, test.endpoint, otlp, prom, err)
		}
	}
}

func TestPrometheusAddress(t *testing.T) {
	clearTelemetryEnv(t)
	if address, err := prometheusAddress(); err != nil || address != "localhost:9464" {
		t.Fatal(address, err)
	}
	t.Setenv("OTEL_EXPORTER_PROMETHEUS_HOST", "0.0.0.0")
	t.Setenv("OTEL_EXPORTER_PROMETHEUS_PORT", "9100")
	if address, err := prometheusAddress(); err != nil || address != "0.0.0.0:9100" {
		t.Fatal(address, err)
	}
	for _, port := range []string{"0", "70000", "http"} {
		t.Setenv("OTEL_EXPORTER_PROMETHEUS_PORT", port)
		if _, err := prometheusAddress(); err == nil {
			t.Errorf("port %q accepted", port)
		}
	}
	t.Setenv("OTEL_EXPORTER_PROMETHEUS_PORT", "9100")
	t.Setenv("OTEL_EXPORTER_PROMETHEUS_HOST", "user@host")
	if _, err := prometheusAddress(); err == nil {
		t.Error("host with credentials accepted")
	}
}

// With OTEL_METRICS_EXPORTER=prometheus, Nines serves its own metrics on a
// separate listener, and a port that is taken stops startup.
func TestPrometheusEndpointServesNinesMetrics(t *testing.T) {
	clearTelemetryEnv(t)
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(free.Addr().(*net.TCPAddr).Port)
	_ = free.Close()
	t.Setenv("OTEL_METRICS_EXPORTER", "prometheus")
	t.Setenv("OTEL_EXPORTER_PROMETHEUS_HOST", "127.0.0.1")
	t.Setenv("OTEL_EXPORTER_PROMETHEUS_PORT", port)
	t.Setenv("OTEL_SERVICE_NAME", "nines-test")
	oldDefault, oldError, oldMetric := slog.Default(), otel.GetErrorHandler(), otel.GetMeterProvider()
	t.Cleanup(func() {
		slog.SetDefault(oldDefault)
		otel.SetErrorHandler(oldError)
		otel.SetMeterProvider(oldMetric)
	})
	rt, err := Setup(context.Background(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = rt.Shutdown(ctx)
	}()
	if rt.MetricsAddress != "127.0.0.1:"+port {
		t.Fatal(rt.MetricsAddress)
	}
	if _, err := Setup(context.Background(), io.Discard); err == nil || !strings.Contains(err.Error(), "listen for Prometheus metrics") {
		t.Fatalf("a taken metrics port did not stop startup: %v", err)
	}
	handler := HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Route(r.Context(), "GET /api/slos")
		Tenant(r.Context(), "broker-lab")
		w.WriteHeader(200)
	}), rt.Logger)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/slos", nil))

	resp, err := http.Get("http://" + rt.MetricsAddress + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	text := string(body)
	for _, want := range []string{"http_server_request_duration_seconds", `http_route="/api/slos"`, `nines_tenant="broker-lab"`, "go_goroutine_count", `service_name="nines-test"`} {
		if !strings.Contains(text, want) {
			t.Errorf("/metrics lacks %s:\n%s", want, text)
		}
	}
	if resp, err := http.Post("http://"+rt.MetricsAddress+"/metrics", "text/plain", nil); err != nil || resp.StatusCode != 405 {
		t.Errorf("/metrics accepted a POST: %v %v", resp, err)
	}
}
