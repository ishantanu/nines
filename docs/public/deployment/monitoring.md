# Monitor Nines itself

The server and the operator emit OpenTelemetry traces, metrics and logs about their own work: requests, collection, tenants and platform changes. This is separate from the SLOs Nines computes for your services.

## Turn on export

Point Nines at an OpenTelemetry collector that accepts OTLP over HTTP (protobuf):

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector.observability.svc:4318
OTEL_RESOURCE_ATTRIBUTES=deployment.environment.name=production
```

- Without an endpoint, logs are written to stdout as JSON and nothing is exported. `OTEL_TRACES_EXPORTER`, `OTEL_METRICS_EXPORTER` and `OTEL_LOGS_EXPORTER` accept `otlp` or `none` per signal.
- With the [Helm chart](kubernetes.md#install-with-helm), set `telemetry.otlpEndpoint` and optional `telemetry.resourceAttributes`. Both the server and the operator then export, and every signal carries `k8s.namespace.name` and `k8s.pod.name`.
- Service names are `nines-server`, `nines-operator` and, for the Helm chart's separate collectors, `nines-collector`; override with `OTEL_SERVICE_NAME`.
- Exported data never contains credentials, query tokens, request bodies, SLO queries or provider secrets. Errors are reported as a class, such as `network` or `timeout`, not their text.

## Scrape with Prometheus

Nines can serve its own metrics for Prometheus instead of, or as well as, sending them over OTLP:

```sh
OTEL_METRICS_EXPORTER=prometheus        # or otlp,prometheus to keep OTLP
OTEL_EXPORTER_PROMETHEUS_HOST=0.0.0.0   # default localhost
OTEL_EXPORTER_PROMETHEUS_PORT=9464      # default 9464
```

- Metrics are served at `/metrics` on that port, separate from the API port, because they carry tenant names. Keep the port off the public network.
- A port that is taken stops startup, so a misconfiguration is not silent.
- Names follow the OpenTelemetry to Prometheus conventions: dots become underscores, and the unit and `_total` are added, so `http.server.request.duration` is `http_server_request_duration_seconds` and `nines.tenant` is the label `nines_tenant`. Resource attributes, such as `service.name`, are on `target_info`.
- With the [Helm chart](kubernetes.md#install-with-helm), set `telemetry.prometheus.enabled: true`. The server and operator pods then expose a `metrics` port. `telemetry.prometheus.podMonitor: true` creates a Prometheus Operator `PodMonitor` for both; set `telemetry.prometheus.podMonitorLabels` to the labels your Prometheus selects PodMonitors by. The [Prometheus Operator preset](kubernetes.md#burn-alerts-through-prometheus-operator) turns all of this on.

## What it reports

| Signal | Name | Labels | Shows |
| --- | --- | --- | --- |
| Trace + metric + log | `http.server.request.duration`, `http.server.request.count` | `http.route`, `http.request.method`, `http.response.status_code`, `nines.tenant` | Every request, by exact route: tenant APIs, `/api/platform/tenants/create`, `/auth/cli/device/token` and so on. The tenant is set only after authorization. |
| Metric | `nines.collector.jobs`, `nines.collector.duration`, `nines.collector.schedule.lag` | `nines.tenant`, outcome | Scheduled collection, including tenants created while running. See [collectors](collectors.md). |
| Metric | `nines.tenants` | `state` (active, retired), `managed_by` (configuration, console) | Tenants this process serves. |
| Metric | `nines.tenant.reconcile`, `nines.tenant.reconcile.duration` | `outcome` | Each pass over the tenant registry, every 10 seconds. |
| Metric | `nines.tenant.registry.last_success` | | Unix time of the last successful registry pass. |
| Metric | `nines.tenant.open.failures` | `stage` (open, schedule, mount), `error.class` | Registered tenants a process could not serve. |
| Metric | `nines.slo.evaluations` | `nines.tenant`, `data_status` (complete, partial, no_traffic, no_data, measurement_drift) | Each scheduled SLO evaluation, about every 15 seconds per active SLO. `no_data` and `measurement_drift` mean the SLO's status is unknown. |
| Metric | `nines.provider.queries` | `nines.tenant`, `connection`, `outcome`, `error.class` | SLI collections against each telemetry connection, by its configured name. |
| Metric | `nines.rules.writes` | `nines.tenant`, `operation` (apply, withdraw), `destination` (such as prometheus, mimir, operator, datadog), `outcome` (succeeded, conflict, refused, failed), `error.class` | Rule and native SLO deployments. `conflict` is a stale review and `refused` a write Nines declined, such as replacing rules it does not own. |
| Trace + metric | `nines.operation.duration`, `nines.operation.count` | `nines.operation` (such as `tenant.create`, `tenant.delete`, `workflow.approve`), `nines.tenant`, `outcome` | Platform and workflow operations, with database spans beneath them. |
| Trace + metric | `nines.workflow.runs`, `nines.workflow.run.duration` | `nines.tenant`, `trigger`, `outcome` (succeeded, failed, cancelled) | Finished [workflow runs](../workflows-as-code.md#runs), with a `workflow.run` span for each step executed. |
| Metric | `nines.workflow.steps`, `nines.workflow.step.duration` | `nines.tenant`, `action`, `outcome` (succeeded, failed, skipped) | Finished workflow steps; durations include waiting for approval. |
| Trace + metric | `db.client.operation.duration` | | Every PostgreSQL query, including identity and tenant schemas. |
| Metric | `go.goroutine.count`, `go.memory.used` | | Process health. |

Platform changes are also kept in the [platform audit history](../platform-administration.md#audit-history), with actor, reason and channel (browser or CLI). Audit is the record of who did what; telemetry is for operating the service.

## Suggested alerts

- **A process stopped following the tenant registry:** `time() - nines.tenant.registry.last_success > 120` (seconds) while the process is up. Tenants created or retired elsewhere will not take effect on it.
- **Registry reconcile failing:** a rising `nines.tenant.reconcile{outcome="failed"}`. Usually the identity database is unreachable; already-served tenants keep working.
- **A tenant cannot be served:** any increase in `nines.tenant.open.failures`. `stage` says where it failed and the server log names the tenant.
- **Nines is not evaluating:** `sum(rate(nines_slo_evaluations_total[5m])) == 0 or absent(nines_slo_evaluations_total)` for 10 minutes, while you have active SLOs. No SLO status or Nines-evaluated alert is current; check that a collector process is running and can reach the database.
- **SLOs with unknown status:** `sum by (nines_tenant) (rate(nines_slo_evaluations_total{data_status=~"no_data|measurement_drift"}[5m])) * 15 >= 1` for 15 minutes. The value is roughly how many SLOs are affected; the portal shows which and why. `partial` is normal while an SLO fills its first window.
- **A telemetry connection failing:** `sum by (nines_tenant, connection) (rate(nines_provider_queries_total{outcome="failed"}[10m])) > 0` for 10 minutes. `error.class` separates timeouts and network errors from rejected queries.
- **Rule deployments failing:** any increase in `nines_rules_writes_total{outcome="failed"}`. The SLO's deployment panel says what to check; `conflict` and `refused` need a fresh review rather than a retry.
- **Alert webhooks failing:** a rising `nines.operation.count{nines.operation="alert.deliver",outcome="failed"}`. Deliveries retry with backoff, so sustained failures mean the receiver is down or rejecting them.
- **Collection falling behind:** `nines.collector.schedule.lag` above your SLO step, per tenant. See [collectors](collectors.md).
- **Workflows failing:** a rising `nines.workflow.steps{outcome="failed"}` for one `action`. The run's step message says why, for example no model or no webhook configured.
- **Sign-in trouble:** a rising rate of 4xx or 5xx on `/auth/*` routes, such as `/auth/cli/exchange` or `/auth/local/{provider}/login`.
- **Failed tenant deletions:** `nines.operation.count{nines.operation="tenant.delete",outcome="failed"}`. The tenant shows **Deletion incomplete** in the console until deleted again.
