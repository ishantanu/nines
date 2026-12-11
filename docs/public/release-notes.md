# Nines v0.1.0-beta.1

**The first beta of Nines**, the self-hosted platform for SLOs, error budgets and critical user journeys. Define reliability as code, get burn-rate alerts you can act on, and see which user journeys are at risk, on your own Prometheus or Grafana Mimir.

- **SLOs in a few lines of YAML**, with Google SRE workbook alerts by default.
- **Burn alerts that survive edits and data gaps**, carry the owner and runbook, and warn you when an SLO is not being measured.
- **Install on Kubernetes with one Helm command**, from signed images.
- **Add teams without a restart**, and let people set their own passwords.
- **A compatibility promise.** From this release, the stable core changes only through announced deprecations.

Try it in a minute with the [quick start](#quick-start). Coming from an alpha? Read the [upgrade notes](#upgrade-notes) first: some changes need action.

## Highlights

### SLOs in a few lines

The new [`nines.dev/v1beta1`](resource-format.md) format uses readable durations and sensible defaults. This is a complete SLO:

```yaml
apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata:
  name: api-availability
  project: production
spec:
  displayName: API availability
  service: gateway
  target: 0.999
  queries:
    good: sum(increase(http_requests_total{code!~"5.."}[1m]))
    total: sum(increase(http_requests_total[1m]))
```

- Leave out the window and alert policies, and you get 28 days and the SRE workbook's burn-rate alerts, scaled to that window. Nines tells you every default it applied.
- One format everywhere: the CLI, API, portal, Go client and Kubernetes. Export, edit and re-apply without surprise changes.
- Existing `nines.dev/v1alpha1` files keep working, and `nines export` converts them. Kubernetes resources need a [one-time migration](deployment/operator.md#upgrade-to-v1beta1).

### Burn alerts you can rely on

- **Alerts keep working when you edit an SLO.** In the alphas, an edit or one missed rule evaluation could silence burn alerts. Alerts now follow what is measured, so changing a target, name or policy keeps their history.
- **You hear about missing data.** The new `NinesSLOMeasurementMissing` alert fires when an SLO stops being measured.
- **The right team gets the page, with what it needs.** Alerts carry the service to route on, plus the owner, runbook and SLO page when you configure them.
- **Safer release gates.** `nines budget --check` now tells "out of budget" apart from "not enough data yet", so a new SLO does not fail CI for the wrong reason.

### One command on Kubernetes

```sh
helm install nines oci://ghcr.io/ishantanu/charts/nines --version 0.1.0-beta.1 \
  --namespace nines --create-namespace --set database.existingSecret=nines-database
```

- The new [Helm chart](deployment/kubernetes.md#install-with-helm) has secure defaults and a generated administrator password, and can install the operator too. It needs a PostgreSQL database.
- With Prometheus Operator, a ready-made preset deploys burn alerts as `PrometheusRule` resources.
- A database outage takes Nines out of service instead of restarting it in a loop.

### Ready for many teams

- **[Tenants without a restart](platform-administration.md#tenants).** Create, rename, retire and delete tenants in the admin console or with `nines admin tenants`. Every server picks up a new tenant within 10 seconds.
- **Setup links instead of shared passwords.** New people choose their own password through a one-time, expiring link.
- **Least privilege for alert senders.** A new `alerts` role can send alerts and nothing else, so a leaked Alertmanager credential cannot edit SLOs.

### A portal that shows what needs attention

- **A new overview** leads with what is meeting target, burning budget, alerting or missing data. Below it, an SLI chart sits beside each user journey's steps and the SLOs behind them.
- **Missing data stays visible.** Unknown is counted on its own, never as healthy.
- **Find the SLO that matters.** Sort by remaining budget or burn rate, filter by type and label, and page through large inventories.
- **A fuller demo** covers latency, freshness, session and throughput SLOs, with nothing to connect.

### Safer to run and upgrade

- **[Monitor Nines itself](deployment/monitoring.md).** Prometheus metrics, traces and logs, with suggested alerts for when Nines stops evaluating SLOs.
- **Predictable under load.** Requests and database statements have time limits, so a runaway query cannot tie up a tenant's database connections.
- **Safer upgrades.** Database migrations are recorded, run once and run to completion. An older release refuses to start on a newer database.
- **A complete [HTTP API contract](api.md).** Every stable route is in the [OpenAPI document](https://github.com/ishantanu/nines/blob/v0.1.0-beta.1/api/openapi/v1alpha1.yaml), checked against real responses.
- **Signed downloads.** Archives, images and the chart are all signed with Cosign.
- **Security:** built with Go 1.27.5, which fixes six Go standard library vulnerabilities that affect `v0.1.0-alpha.4`.

### Clear promises, tested

- **[Feature maturity](maturity.md)** says whether each capability is beta or experimental, and experimental features stay off until you turn them on.
- **The [compatibility policy](compatibility.md)** covers the beta features: breaking changes come with warnings and a migration path.
- **Tested the way you use it.** Pull requests that change code run in a real browser against a real server and database, with real Prometheus and Mimir, and upgrade databases from every published release.

### Experimental: new to try

Off by default; they may change in any release.

- **[Budget burns](budget-burns.md)** (`NINES_FEATURES=burns`): see how much error budget an incident cost, whether an SLO caught it, and what to fix. They link to your incident tool rather than replacing it.
- **[Workflows and skills as code](workflows-as-code.md)** (`NINES_FEATURES=workflows`): build reliability workflows on a drag-and-drop canvas or in YAML, with agent skills. A person other than the author approves every change before it runs.

### Also fixed

- SLOs published through the operator no longer show stale evidence after two minutes.
- Several server replicas can start together on an empty database.
- Tall dialogs scroll, and the chart time picker fits on a phone.
- `nines login` explains when the server rejected an API key from your environment.

The [changelog](https://github.com/ishantanu/nines/blob/v0.1.0-beta.1/CHANGELOG.md) lists every change.

## Upgrade notes

The [upgrade guide](upgrading.md) has the steps for every upgrade and the notes for earlier releases.

### Action needed

- **Back up first.** Back up the complete PostgreSQL database, tenant and authentication files and the managed-connection encryption key before replacing a persistent instance. See [backup, restore and upgrades](deployment/backup-and-restore.md).
  - Migrations are recorded and cannot be undone by starting an older release: rolling back means restoring the backup.
- **Experimental features are now off by default.** If you use Create from a goal, reliability reviews, workflows, agent evidence, session replay, Sloth and Pyrra migration, observed dependency discovery or budget burns, list them in `NINES_FEATURES` (or set it to `all`). A tenant that uses an experimental telemetry provider (VictoriaMetrics, Datadog, New Relic, Dash0 or Google Cloud) stops startup with the setting to add.
- **Breaking for operator users:** the SLO, journey and binding CRDs serve `nines.dev/v1beta1` only. Upgrade with the transitional CRDs and the one-time migration Job, following [upgrade to v1beta1](deployment/operator.md#upgrade-to-v1beta1). `nines operator convert` converts GitOps manifests offline.
- **Burn alerts no longer go silent after an edit or a short gap.** Generated interval series are keyed on what they measure, not on the SLO revision, so editing a target, name or policy keeps alerts working. New definitions default `minCoverage` to 0.8 instead of 1, and a new `NinesSLOMeasurementMissing` warning fires when an SLO is not being measured. SLOs saved earlier keep `minCoverage: 1`; re-apply their YAML without it to adopt the new default. Redeploy rules (automatic deployment does this) so they pick up the new labels; alerts already firing restart their `for` timer once.
- **Alertmanager routes and silences.** Generated alerts no longer carry `nines_revision`. Match on `nines_slo`, `service` or `owner` instead.
- **The SLO and journey lists are paged.** `GET /api/slos` and `GET /api/journeys` return up to 100 items (set `limit` up to 500) with a `Link: <…>; rel="next"` header while more remain. Responses are still JSON arrays, so a client that reads only the first page keeps working but sees at most 100 items: follow the `Link` header, as the portal does. The MCP `list_slos` and `list_journeys` tools return `{items, nextCursor}` pages. See [pages](api.md#pages).
- Experimental incidents are now **budget burns**: turn them on with `NINES_FEATURES=burns` (`incidents` still works), and point alert senders at `/api/burns/alerts` instead of `/api/incidents/alerts`; the other `/api/incidents` routes are now `/api/burns`. Burns can no longer be declared or moved by hand, and postmortems are no longer written in reviews: link the postmortem on the burn. Postmortems saved earlier stay readable on their reviews.

### Good to know

- **Alerts you can route and act on.** Generated alerts carry `service` and `owner` labels to route on, and `runbook_url` and `slo_url` annotations that open the runbook and the SLO's page. See [routing](deployment/metrics-and-rules.md#generated-alerts-edits-and-missing-data).
- **Default burn-rate alerts follow the SLO window.** The standard alerts spend 2%, 5% and 10% of the budget in their long windows, but used the 30-day rates 14.4, 6 and 1 for every window. They now scale to the SLO window, never below 1: 13.44, 5.6 and 1 for the default 28 days. The CLI and portal single-policy defaults scale the same way. SLOs saved earlier keep their rates until their YAML is applied again.
- **Long schema migrations no longer crash-loop the server.** Migrations run to completion and log each step, each database connection attempt has its own 10-second timeout, and the server answers `/livez` while it starts, with `/healthz` and every other route returning 503 until it is ready. Point liveness probes at `/livez` and readiness probes at `/healthz`.
- **API requests have a 30-second deadline.** A request past it is cancelled with its database and provider work and returns `504` with `Retry-After: 1`. On-demand collection, Git proposals and intent backtests and evidence keep longer budgets. Change the default with `NINES_REQUEST_TIMEOUT`; request headers are limited to 32 KiB. See [timeouts](api.md#timeouts).
- **Database statements have default limits:** 15 seconds per statement, 5 seconds per lock wait and 30 seconds for an idle open transaction. Migrations and tenant deletion run without them, and a request cut off by a limit returns `503` with `Retry-After: 1`. Raise a limit with a parameter of the same name in the database URL, such as `?statement_timeout=60s`.
- Existing `nines.dev/v1alpha1` YAML keeps working and is stored unchanged; Nines warns where it is used. Convert at your own pace with `nines export`.
- Platform administrators can now use the platform API from the CLI after `nines auth login`; API keys and service accounts still cannot. The platform API no longer sets passwords through `users/update`: issue a setup link instead.
- Creating tenants in the console needs the identity service and PostgreSQL. Servers without identity keep tenants in configuration only.
- On Kubernetes, the [Helm chart](deployment/kubernetes.md#install-with-helm) is new and optional; the plain manifests are unchanged apart from their image tags.

## Known limitations

- **Existing SLOs keep `minCoverage: 1`.** Burn alerts for SLOs saved before beta.1 still need every interval measured, so a missed rule evaluation can delay a page; re-apply them without `minCoverage` to adopt the 0.8 default.
- **One paging path.** Generated `NinesSLOBurnRate` alerts go through your Alertmanager. Nines' own alert webhook (`ALERT_WEBHOOK_URL`) feeds integrations and the ledger, not paging. See [the paging path](deployment/metrics-and-rules.md#which-alerts-page).
- **Helm and GitOps.** Renderers without cluster access, such as Argo CD, cannot keep the chart's generated credentials; set `credentials.existingSecret` and `credentials.generate: false`. See [Argo CD and other GitOps tools](deployment/kubernetes.md#argo-cd-and-other-gitops-tools).
- **Single collector.** The chart runs one server replica; high-availability collection is planned before the release candidate.
- **No native PagerDuty or incident.io intake.** Map their webhooks to the generic `signals` format; native intake is planned.

## Deprecations

- `nines.dev/v1alpha1` `ServiceLevelObjective`, `CriticalUserJourney`, `MeasurementBinding` and `ServiceDependencyMap` documents are deprecated in favour of `nines.dev/v1beta1`. They stay accepted through every 1.x release and are removed no earlier than `v2.0.0`; `nines export` prints any stored definition as `v1beta1`.

Deprecations are announced here, warned about where they are used, and listed in the [compatibility and deprecation policy](compatibility.md).

## Experimental boundaries

- Budget burns, workflows and skills, reliability reviews, Create from a goal with a model, agent evidence, session replay, Git delivery, Sloth and Pyrra migration, observed dependency discovery, remote MCP over HTTP and OAuth, and the additional telemetry providers remain experimental. See [experimental features](experimental.md).
- Budget burns are an SLO-side ledger of error budget spent. They link to your incident tool and postmortems rather than replacing them; Nines does not page, run the response or host postmortems.
- The newer SLO types depend on the provider: sessions, good-minute and throughput SLOs and per-customer reports work with Prometheus and Mimir; see the [provider table](slo-types.md#which-providers-support-which-types) for the others.
- Paid-provider and live model checks are not part of ordinary CI and need explicit opt-in. Production-scale readiness and every vendor account, region or identity-provider configuration remain environment-specific checks. See the [verification record](verification.md).
- No automatic rollback is performed; restoring configuration cannot recover consumed error budget.

## Downloads

- Choose the archive matching your operating system and CPU. Linux and macOS archives contain `nines`, `nines-server`, `nines-mcp` and `nines-operator`; Windows archives contain `nines.exe`, `nines-server.exe` and `nines-mcp.exe`, because the operator runs only in Linux containers. Every archive includes configuration examples, reference documentation and dependency licenses.

| Platform                  | Archive suffix         |
| ------------------------- | ---------------------- |
| Linux, Intel/AMD 64-bit   | `linux_amd64.tar.gz`   |
| Linux, ARM 64-bit         | `linux_arm64.tar.gz`   |
| macOS, Intel              | `darwin_amd64.tar.gz`  |
| macOS, Apple silicon      | `darwin_arm64.tar.gz`  |
| Windows, Intel/AMD 64-bit | `windows_amd64.zip`    |
| Windows, ARM 64-bit       | `windows_arm64.zip`    |

- Each archive, its SPDX SBOM (`.spdx.json`) and `SHA256SUMS` are signed with keyless Cosign (`.sigstore.json` bundles), and GitHub records build provenance for them. `build.json` identifies the exact source commit, version, target architectures and archive hashes. Verify before extracting:

  ```sh
  v=v0.1.0-beta.1; a=nines_${v}_linux_amd64.tar.gz
  cosign verify-blob --bundle "$a.sigstore.json" "$a" \
    --certificate-identity "https://github.com/ishantanu/nines/.github/workflows/alpha-release.yml@refs/tags/$v" \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com
  gh attestation verify "$a" --repo ishantanu/nines
  sha256sum --check --ignore-missing SHA256SUMS
  ```

  The binaries are not Windows code-signed or Apple-notarized.
- Container images for `linux/amd64` and `linux/arm64` are published as `ghcr.io/ishantanu/nines` and `ghcr.io/ishantanu/nines-operator`, tagged with this version, signed with keyless Cosign and with build provenance. The Helm chart is published as `oci://ghcr.io/ishantanu/charts/nines`, pinned to those images and signed the same way. Digests are listed at the end of these notes. See [container images](deployment/container-images.md).

## Quick start

After extracting the archive (on Windows, run `.\nines.exe` and `.\nines-server.exe`):

```sh
./nines version --agent
./nines-server -demo
```

Or run the demo in a container. A container listens on all interfaces, so it needs a random `API_TOKEN`. In the browser, choose **Set API token** and paste it before the demo sign-in:

```sh
export API_TOKEN="$(openssl rand -hex 24)"; echo "$API_TOKEN"
docker run --rm -p 127.0.0.1:8080:8080 -e API_TOKEN ghcr.io/ishantanu/nines:v0.1.0-beta.1 -demo
```

- Open <http://127.0.0.1:8080> and sign in with **admin / admin**.
  - The synthetic in-memory demo resets on restart.
  - On macOS, downloaded executables may require explicit approval under Privacy & Security because they are not notarized.
- The CLI can validate YAML and generate recording rules without a server.
  - Connected operation requires the correct tenant, credentials and a running Nines server.
  - Persistent server operation requires PostgreSQL and explicit provider and authentication configuration.
- On Kubernetes, install with the [Helm chart](deployment/kubernetes.md#install-with-helm).

## Scope

- SLOs and critical user journeys as versioned YAML, Prometheus and Mimir collection and recording rules, configurable severity-based burn alerts, error budget policies, tenant-aware views, local accounts, configured SSO and LDAP, RBAC, platform administration, the Go client and the stdio MCP adapter.
- The standalone Kubernetes operator, with namespaced RBAC, leader failover and Prometheus Operator and Mimir reconciliation. See the [operator guide](deployment/operator.md) before installing CRDs or deploying its image.
- This beta does not establish production-scale readiness. A hosted service is not included.
