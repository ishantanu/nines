---
section: Operations and releases
---
- **Prometheus can scrape Nines itself.** `OTEL_METRICS_EXPORTER=prometheus` (or `otlp,prometheus`) serves `/metrics` on a separate port, 9464 by default. The Helm chart has `telemetry.prometheus.enabled` and an optional `PodMonitor`, which the Prometheus Operator preset turns on.
