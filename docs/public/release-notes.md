# Nines v0.1.0-beta.1

The first beta of the self-hosted SLO and critical user journey platform.

- The stable core is beta: SLO and journey definitions, collection, burn alerts, error budgets, the portal, CLI, HTTP API, Go client, MCP adapter, identity and tenancy, and the Kubernetes operator. Each capability's level is in [feature maturity](maturity.md).
- Prometheus and Grafana Mimir are the primary supported telemetry backends, tested end to end with generated recording and burn-rate rules. The other providers are experimental.
- From this release, the [compatibility and deprecation policy](compatibility.md) applies: anything it covers changes only through announced deprecations with a migration path.
- Experimental features stay off unless a server turns them on, and may still change in any release.
- Please report bugs and feature requests through GitHub Issues.

## Changes since alpha.4

- **A versioned resource format.** Definitions are written as [`nines.dev/v1beta1`](resource-format.md): durations as strings (`window: 28d`), documented defaults reported as notes, the SRE workbook burn alerts when `policies` is omitted, and journey links that take their dimension from the linked SLO. Exports, templates, native imports and the portal's YAML views use v1beta1, and re-applying an export plans as unchanged. `nines.dev/v1alpha1` is still accepted and now deprecated.
- **A [compatibility and deprecation policy](compatibility.md)**, with one list of deprecations driving an HTTP `Warning: 299` header, a CLI warning, the Go client's `OnWarning` and Kubernetes CRD warnings.
- **[Feature maturity](maturity.md):** every capability is beta or experimental. Experimental features are off unless `NINES_FEATURES` lists them; turned-off features disappear from the portal and their API calls return HTTP 404 with the fix.
- **Recorded database migrations** applied once at startup under a lock. A release refuses to start against a database a newer release has migrated, and CI upgrades databases created by every published release.
- **A complete [HTTP API contract](api.md).** Every stable route is in the [OpenAPI document](https://github.com/ishantanu/nines/blob/v0.1.0-beta.1/api/openapi/v1alpha1.yaml), with schemas generated from the server's Go types, real responses checked against them, and a test that the Go client calls only documented operations.
- **A [Helm chart](deployment/kubernetes.md#install-with-helm)** for the server with an external PostgreSQL, the optional operator and its CRDs: one `helm install` with secure defaults, a generated administrator password, and telemetry settings. Released charts are pinned to this release's image digests and signed like the images.
- **[Tenants without a restart](platform-administration.md#tenants).** Platform administrators create, rename, retire and delete tenants in the admin console, through the platform API or with `nines admin tenants`. Each new tenant gets its own storage, collection and background work at once, on every server and collector process. Tenants from configuration files are unchanged.
- **Setup links instead of administrator-set passwords.** A new local account, including a new tenant's first owner, chooses its own password through a one-time, expiring link. Administrators can issue a new link for a lost link or a forgotten password.
- **[Monitor Nines itself](deployment/monitoring.md):** traces, metrics and logs for requests by exact route, collection, tenant management and sign-in, with suggested alerts.
- **The demo shows every SLO type**, read through Nines' normal collection from an in-process synthetic source.
- **Experimental [budget burns](budget-burns.md)** (`NINES_FEATURES=burns`) are the error budget side of an incident: critical burn alerts and pages from your incident tool open them, each reports the error budget it spent with unknowns kept unknown and says whether an SLO caught it, and each links to the incident in your tool and its postmortem, with action items that change SLOs and journeys. Burns close themselves after an hour without alerts.
- **Experimental [workflows and skills as code](workflows-as-code.md)** (`NINES_FEATURES=workflows`): teams build reliability workflows on a drag-and-drop canvas or as YAML, and the agent skills they run. A person other than the author approves each revision before it runs. Workflows start from burns, schedules or budget states, open real reviews, wait for approval, add action items and send signed webhook events. Skills carry their own evals, checked offline in CI and against the model before approval.
- **A denser portal overview.** Counts of objectives meeting target, burning budget, with unknown or missing data and with burn-rate alerts; a chart of an objective's SLI against its SLO target over the SLO window, beside each critical user journey's steps and the SLOs they depend on; and a table of objectives with target, window, attainment, budget, burn rate and status. The SLOs page has one toolbar with a sort menu, and on wide screens the tenant switcher and the light and dark switch move into the sidebar.
- **Tested in a real browser.** On every pull request that changes code, Chromium runs against the real server and database: journeys for defining an SLO and reading its status and error budget (including a conflicting edit), setup links, a tenant's lifecycle in the platform console (create, first owner's setup link, retire, delete), SLO labels and the experimental budget burns, workflows and skill evaluations, plus layout checks that open every page and dialog at desktop and phone sizes. A page tour and a route tour cover every page and GET route against the synthetic demo.
- **Security:** built with Go 1.27.5, which fixes six Go standard library vulnerabilities that affect v0.1.0-alpha.4.
- Fixes: SLOs published through the operator no longer show stale evidence after two minutes; tall dialogs scroll; reasons for platform changes are optional; `nines login` explains an API key from the environment that the server rejected; the portal's YAML round trip, journey link dimensions and a demo seeding race.

## Upgrade notes

The [upgrade guide](upgrading.md) has the steps for every upgrade and the notes for earlier releases.

- **Burn alerts no longer go silent after an edit or a short gap.** Generated interval series are keyed on what they measure, not on the SLO revision, so editing a target, name or policy keeps alerts working. New definitions default `minCoverage` to 0.8 instead of 1, and a new `NinesSLOMeasurementMissing` warning fires when an SLO is not being measured. SLOs saved earlier keep `minCoverage: 1`; re-apply their YAML without it to adopt the new default. Redeploy rules (automatic deployment does this) so they pick up the new labels; alerts already firing restart their `for` timer once.
- **Alerts you can route and act on.** Generated alerts carry `service` and `owner` labels to route on, and `runbook_url` and `slo_url` annotations that open the runbook and the SLO's page. See [routing](deployment/metrics-and-rules.md#generated-alerts-edits-and-missing-data).
- **Default burn-rate alerts follow the SLO window.** The standard alerts spend 2%, 5% and 10% of the budget in their long windows, but used the 30-day rates 14.4, 6 and 1 for every window. They now scale to the SLO window, never below 1: 13.44, 5.6 and 1 for the default 28 days. The CLI and portal single-policy defaults scale the same way. SLOs saved earlier keep their rates until their YAML is applied again.
- **Long schema migrations no longer crash-loop the server.** Migrations run to completion and log each step, each database connection attempt has its own 10-second timeout, and the server answers `/livez` while it starts, with `/healthz` and every other route returning 503 until it is ready. Point liveness probes at `/livez` and readiness probes at `/healthz`.
- **The SLO and journey lists are paged.** `GET /api/slos` and `GET /api/journeys` return up to 100 items (set `limit` up to 500) with a `Link: <…>; rel="next"` header while more remain. Responses are still JSON arrays, so a client that reads only the first page keeps working but sees at most 100 items: follow the `Link` header, as the portal does. The MCP `list_slos` and `list_journeys` tools return `{items, nextCursor}` pages. See [pages](api.md#pages).
- **API requests have a 30-second deadline.** A request past it is cancelled with its database and provider work and returns `504` with `Retry-After: 1`. On-demand collection, Git proposals and intent backtests and evidence keep longer budgets. Change the default with `NINES_REQUEST_TIMEOUT`; request headers are limited to 32 KiB. See [timeouts](api.md#timeouts).
- **Database statements have default limits:** 15 seconds per statement, 5 seconds per lock wait and 30 seconds for an idle open transaction. Migrations and tenant deletion run without them, and a request cut off by a limit returns `503` with `Retry-After: 1`. Raise a limit with a parameter of the same name in the database URL, such as `?statement_timeout=60s`.
- Back up the complete PostgreSQL database, tenant and authentication files and the managed-connection encryption key before replacing a persistent instance. See [backup, restore and upgrades](deployment/backup-and-restore.md).
  - Migrations are recorded and cannot be undone by starting an older release: rolling back means restoring the backup.
- **Experimental features are now off by default.** If you use Create from a goal, reliability reviews, workflows, agent evidence, session replay, Sloth and Pyrra migration, observed dependency discovery or budget burns, list them in `NINES_FEATURES` (or set it to `all`). A tenant that uses an experimental telemetry provider (VictoriaMetrics, Datadog, New Relic, Dash0 or Google Cloud) stops startup with the setting to add.
- **Breaking for operator users:** the SLO, journey and binding CRDs serve `nines.dev/v1beta1` only. Upgrade with the transitional CRDs and the one-time migration Job, following [upgrade to v1beta1](deployment/operator.md#upgrade-to-v1beta1). `nines operator convert` converts GitOps manifests offline.
- Existing `nines.dev/v1alpha1` YAML keeps working and is stored unchanged; Nines warns where it is used. Convert at your own pace with `nines export`.
- Platform administrators can now use the platform API from the CLI after `nines auth login`; API keys and service accounts still cannot. The platform API no longer sets passwords through `users/update`: issue a setup link instead.
- Experimental incidents are now **budget burns**: turn them on with `NINES_FEATURES=burns` (`incidents` still works), and point alert senders at `/api/burns/alerts` instead of `/api/incidents/alerts`; the other `/api/incidents` routes are now `/api/burns`. Burns can no longer be declared or moved by hand, and postmortems are no longer written in reviews: link the postmortem on the burn. Postmortems saved earlier stay readable on their reviews.
- Creating tenants in the console needs the identity service and PostgreSQL. Servers without identity keep tenants in configuration only.
- On Kubernetes, the [Helm chart](deployment/kubernetes.md#install-with-helm) is new and optional; the plain manifests are unchanged apart from their image tags.

## Known limitations

- **Existing SLOs keep `minCoverage: 1`.** Burn alerts for SLOs saved before beta.1 still need every interval measured, so a missed rule evaluation can delay a page; re-apply them without `minCoverage` to adopt the 0.8 default.
- **One paging path.** Generated `NinesSLOBurnRate` alerts go through your Alertmanager. Nines' own alert webhook (`ALERT_WEBHOOK_URL`) feeds integrations and the ledger, not paging. See [the paging path](deployment/metrics-and-rules.md#which-alerts-page).
- **Helm and GitOps.** Renderers without cluster access, such as Argo CD, cannot keep the chart's generated credentials; set `credentials.existingSecret` and `credentials.generate: false`. See [Argo CD and other GitOps tools](deployment/kubernetes.md#argo-cd-and-other-gitops-tools).
- **Single collector.** The chart runs one server replica; high-availability collection is planned before the release candidate.
- **No native PagerDuty or incident.io intake.** Map their webhooks to the generic `signals` format; native intake is planned.

## Deprecations

- `nines.dev/v1alpha1` ServiceLevelObjective, CriticalUserJourney, MeasurementBinding and ServiceDependencyMap documents are deprecated in favour of `nines.dev/v1beta1`. They stay accepted through every 1.x release and are removed no earlier than v2.0.0; `nines export` prints any stored definition as v1beta1.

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
