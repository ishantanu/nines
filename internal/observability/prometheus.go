package observability

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	otelprom "go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

// metricExporters reads OTEL_METRICS_EXPORTER, which may list otlp,
// prometheus or none. Without prometheus the result matches signalEnabled.
func metricExporters() (otlp, prom bool, err error) {
	raw := strings.TrimSpace(os.Getenv("OTEL_METRICS_EXPORTER"))
	if raw == "" {
		otlp, err = signalEnabled("METRICS")
		return otlp, false, err
	}
	parts := strings.Split(raw, ",")
	for n, part := range parts {
		parts[n] = strings.TrimSpace(part)
		if parts[n] != "otlp" && parts[n] != "prometheus" && parts[n] != "none" {
			return false, false, fmt.Errorf("OTEL_METRICS_EXPORTER must list otlp, prometheus or none")
		}
	}
	if slices.Contains(parts, "none") {
		if len(parts) > 1 {
			return false, false, fmt.Errorf("OTEL_METRICS_EXPORTER=none cannot be combined with other exporters")
		}
		return false, false, nil
	}
	prom = slices.Contains(parts, "prometheus")
	if slices.Contains(parts, "otlp") {
		if otlp, err = signalEnabledWith("METRICS", "otlp"); err != nil {
			return false, false, err
		}
	}
	return otlp, prom, nil
}

// prometheusAddress is where /metrics listens: OTEL_EXPORTER_PROMETHEUS_HOST
// and _PORT, by default localhost:9464, apart from the API port so that
// tenant names in metrics are not served to API clients.
func prometheusAddress() (string, error) {
	host := os.Getenv("OTEL_EXPORTER_PROMETHEUS_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("OTEL_EXPORTER_PROMETHEUS_PORT")
	if port == "" {
		port = "9464"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("OTEL_EXPORTER_PROMETHEUS_PORT must be a port number")
	}
	if strings.ContainsAny(host, "/@?# ") {
		return "", fmt.Errorf("OTEL_EXPORTER_PROMETHEUS_HOST must be a host name or address")
	}
	return net.JoinHostPort(host, port), nil
}

// servePrometheus starts the /metrics listener and returns its reader. The
// listener binds before Setup returns, so a taken port stops startup.
func servePrometheus(r *Runtime) (sdkmetric.Reader, string, error) {
	address, err := prometheusAddress()
	if err != nil {
		return nil, "", err
	}
	registry := prometheus.NewRegistry()
	exporter, err := otelprom.New(otelprom.WithRegisterer(registry))
	if err != nil {
		return nil, "", fmt.Errorf("initialize Prometheus metrics exporter")
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, "", fmt.Errorf("listen for Prometheus metrics on %s: %w", address, err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second}
	go func() { _ = server.Serve(listener) }()
	r.stop = append(r.stop, func(ctx context.Context) error { return server.Shutdown(ctx) })
	return exporter, listener.Addr().String(), nil
}
