# Changelog

## Unreleased

## v0.1.0-beta.1

The first beta. The stable core is now covered by the [compatibility and deprecation policy](docs/public/compatibility.md); read the [upgrade guide](docs/public/upgrading.md) before upgrading.

### Upgrade notes

- **Experimental features are off by default.** They are off unless the server turns them on with `NINES_FEATURES` (or `-features`), as a comma-separated list of feature IDs or `all`. A default installation offers only the beta features. To keep Create from a goal, reliability reviews, workflows, agent evidence, session replay, Sloth and Pyrra migration or observed dependency discovery, list them; a tenant using an experimental telemetry provider (VictoriaMetrics, Datadog, New Relic, Dash0 or Google Cloud) stops startup with the setting to add. The demo and the Compose playground turn everything on. Turned-off features disappear from the portal, and their API calls return HTTP 404 with `"code": "feature_disabled"` and the fix.
- **Breaking for operator users:** the Kubernetes SLO, journey and binding CRDs serve `nines.dev/v1beta1` only; intents stay v1alpha1. Upgrading needs a one-time migration (`deploy/operator/crds-transitional.yaml`, then the `deploy/operator/migrate.yaml` Job), which logs every original resource and refuses to finish if any resource can't be converted. `nines operator convert` converts GitOps manifests offline. See [Upgrade to v1beta1](docs/public/deployment/operator.md#upgrade-to-v1beta1).
- **Budget burns replace experimental incidents.** The feature is `NINES_FEATURES=burns` (`incidents` still works) and alert senders move to `/api/burns/alerts`; see Experimental below.
- The platform API no longer sets passwords through `users/update`: a new local account sets its own through a setup link.
- **`minCoverage` defaults to 0.8.** SLOs saved earlier keep 1; re-apply them without it to adopt the new default, and redeploy rules for the new interval labels.
- **Replicas starting together on an empty database no longer fail or hang.** Components migrating at once could race to create the shared migration record and fail, and a failed migration left the server waiting forever instead of exiting with the error. The upgrade test now also covers earlier revisions, a local account and the access audit, and every component's migrations.
- **Default burn-rate alerts follow the SLO window.** The standard alerts spend 2%, 5% and 10% of the budget in their long windows, but used the 30-day rates 14.4, 6 and 1 for every window. They now scale to the SLO window, never below 1: 13.44, 5.6 and 1 for the default 28 days. The CLI and portal single-policy defaults scale the same way. SLOs saved earlier keep their rates until their YAML is applied again.
- **Long schema migrations no longer crash-loop the server.** Opening databases and applying migrations shared one 60-second startup deadline, so a slow migration on a large database rolled back and the server restarted forever. Migrations now run to completion and log each step, each database connection attempt has its own 10-second timeout, and the server answers `/livez` while it starts, with `/healthz` returning 503 until it is ready.
- **The SLO and journey lists are paged.** `GET /api/slos` and `GET /api/journeys` return up to 100 items in ID order (set `limit` up to 500) and a `Link: <…>; rel="next"` header while more remain. Responses are still JSON arrays, so a client that reads only the first page keeps working but sees at most 100 items: follow the `Link` header to read them all. The portal does. The MCP `list_slos` and `list_journeys` tools now return `{items, nextCursor}` pages of 25. A page of SLOs is read in a fixed number of database queries instead of several per SLO, and recent burn records are read once per page.
- **API requests have a 30-second deadline.** At the deadline the request's database statements and provider calls are cancelled, the request returns `504` with `Retry-After: 1`, and the server logs the route, instead of the work running on after the client has gone. On-demand collection, Git proposals and intent backtests and evidence keep their own longer budgets. `NINES_REQUEST_TIMEOUT` changes the default, and request headers are limited to 32 KiB.
- **Database statements have default limits.** Every connection limits a statement to 15 seconds, a lock wait to 5 seconds and an idle open transaction to 30 seconds, so a runaway query or abandoned transaction cannot hold one of a tenant's few connections. Schema migrations and tenant deletion run without them. An API request cut off by a limit returns `503` with `Retry-After: 1` instead of `500`. Raise a limit with a parameter of the same name in the database URL, such as `?statement_timeout=60s`.

### Accounts and tenants

- **Tenants without a restart.** Platform administrators create, rename, retire and delete tenants in the admin console, through the platform API or with `nines admin tenants`. Creating a tenant also creates its first owner. Retiring stops collection and alerting and makes the tenant read-only; deleting needs it retired and its ID typed, revokes its credentials at once and drops its schema, and resumes if interrupted. Every process, collector-only ones included, serves new tenants within 10 seconds. Tenants from configuration files are listed as Configured and unchanged. Every change is audited, with an optional reason.
- **Setup links.** A new local account, including a tenant's first owner, has no password until the person chooses one through a one-time link: single use, expiring after 72 hours, at most one per person, stored only as a hash and carried in the URL fragment. Administrators issue a new link from Users for a lost link or a forgotten password; the platform API no longer sets passwords through `users/update`.
- Platform administrators can use the platform API from the CLI after `nines auth login`; the audit log records whether each change came from the browser or the CLI. API keys and service accounts still cannot.
- **An `alerts` role for alert senders.** A server token or service account with the `alerts` role may only send alerts to `/api/burns/alerts`; it cannot read the tenant or change definitions, so a leaked Alertmanager credential cannot edit SLOs. People cannot hold it. The portal offers it for service accounts.
- **The portal says when a tenant is retired.** Members of a retired tenant see a banner saying it is read-only, and the portal offers no changes whatever their role. `/api/tenants` and `/api/workspace` return `retired: true`.

### Definitions

- Definitions can be written as `nines.dev/v1beta1` alongside v1alpha1: durations as strings (`window: 28d`, `threshold: 300ms`), at most one of `measurement`, `queries` or `binding` (none means samples are pushed to the API), `connection` instead of `source`, and `intervals` instead of `badInterval`. Omitted settings take documented defaults (28d window, 1m step, 15s scrape interval, and the SRE workbook burn-rate alerts when `policies` is omitted; `policies: []` turns alerting off), reported as notes. Journey links take their dimension from the linked SLO unless it is `cost` or `safety`, and contradictions are refused.
- Stored definitions export as `nines.dev/v1beta1`: manifest endpoints (and so `nines export`, MCP export and Git delivery proposals) return v1beta1 unless `?apiVersion=nines.dev/v1alpha1` is asked for; digests and revision checks are unchanged. `nines init` writes v1beta1 and, without burn flags, leaves `policies` out so the SLO gets the standard alerts. `plan` and `nines validate` report the defaults applied as `notes`, and reading v1alpha1 adds a deprecation note. Every endpoint and tool that reads a definition accepts both versions.
- Template drafts (`nines templates generate`), native imports (`nines native draft`) and compiled bindings are written as `nines.dev/v1beta1`, each checked to parse back to the same definition. Native drafts say `policies: []`, keeping them alert-free. SLOs compiled from intents stay v1alpha1 to keep their provenance.
- In Kubernetes, SLOs are self-contained: one compiled from a binding holds the binding's queries or window, and one compiled from an intent is linked to it by owner reference. The operator resolves omitted journey link dimensions from the linked SLO resources.
- Examples, the playground sample and the guides now use `nines.dev/v1beta1`. Each converted example stores exactly the same definition as before (identical digests), so re-applying one plans as unchanged. A new [resource format](docs/public/resource-format.md) page lists the defaults and every field change from v1alpha1. The v1alpha1 originals are kept as conversion test fixtures.
- The portal shows critical user journeys, measurement bindings and dependency maps as `nines.dev/v1beta1` too, and the journey and dependency map editors accept v1beta1. The journey editor sets omitted link dimensions from the SLOs it has loaded, as the server does. Fixtures generated from the Go conversion now cover all four kinds.
- The portal's YAML views show SLOs as `nines.dev/v1beta1` and the SLO editor accepts v1beta1 or v1alpha1. The browser conversion is checked against fixtures generated from the Go conversion, so the two cannot disagree. Exporting and re-applying a definition is exact: a single unnamed policy stays the legacy single policy, the connection is written as stored, and an SLO created from a goal keeps its provenance when edited as v1beta1, so its export plans as unchanged.
- Fixed: applying a v1beta1 SLO that references a measurement binding was refused because the binding's measurement window was not derived. The server now keeps the stored measurement for the same binding revision, or derives it from the binding.
- Fixed: `nines plan` and `nines apply` sent v1beta1 files converted to v1alpha1, so a journey link with an omitted dimension was stored as `availability` even when the linked SLO measures latency. Unmodified files are now sent as written.
- **Experimental fields in stable schemas are marked.** `errorBudgetPolicy.postmortemAbove`, `requiredPostmortems` and `overdueActionItems` belong to budget burns: the OpenAPI contract marks them `x-nines-maturity: experimental`, the compatibility policy excludes them, and planning notes when `postmortemAbove` is set while burns are off.

### Alerting

- **Burn alerts keep working across edits and short gaps.** Generated burn alerts used to go silent after any SLO edit, because recorded interval series were keyed on the revision and coverage restarted, and after any missed rule evaluation, because the default required every interval. Interval series are now keyed on what they measure (`nines_measurement_key`), so edits that keep the measurement keep their history; `minCoverage` defaults to 0.8; and a `NinesSLOMeasurementMissing` warning fires when an SLO is not being measured. Each window's event count is recorded as `nines:slo_events:total`.
- **Alerts route and keep their identity.** Generated alerts carry `service` and, when the error budget policy names one, `owner`, with a `runbook_url` annotation from the policy. They evaluate the current revision without carrying it as a label, so an edit no longer changes an alert's identity in Alertmanager or restarts its `for` timer.
- **Alerts link to their SLO.** When the server has a public URL, generated alerts carry an `slo_url` annotation that opens the SLO's page, including SLOs published through the operator.
- **`nines budget --check` tells a refusal from missing evidence.** Exit code 7 still means the error-budget policy does not permit proceeding; exit code 8 now means the evidence is insufficient to decide, as during a new SLO's first window. `--allow-insufficient-evidence` lets those cases pass with a warning while a team adopts the gate. `nines capabilities` lists both codes, and `--agent` errors name them (`budget_policy`, `budget_evidence_insufficient`).

### Experimental

- **Incidents become budget burns**, and Nines' scope stops at the error budget: your incident tool runs the response and hosts the postmortem (experimental). Breaking for the experimental API:
  - Renamed: the feature is `NINES_FEATURES=burns` (`incidents` still works), the routes are `/api/burns`, `/api/burns/{id}` and `/api/burns/alerts` (point Alertmanager at the new URL), lists return `{"burns": [...]}`, and `requiredPostmortems[].incidentId` and action items' `incidentId`/`incidentTitle` are now `burnId`/`burnTitle`. The portal page is **Budget burns**, and old `/tenants/{tenant}/incidents` links open it.
  - Removed: declaring incidents, lifecycle changes, postmortem authoring on reviews (`/api/investigations/{id}/postmortem`, `GET /api/postmortems`) with its hindsight check, and starting reviews scoped to one incident. Reviews and postmortem revisions saved earlier stay readable.
  - Burns move themselves: burning while any alert fires, recovering once all clear, closed after an hour with no alerts.
  - Added: `POST /api/burns/{id}/links` for links to the incident in your tool and to its postmortem, with a published flag that satisfies `postmortemAbove`; `POST /api/burns/{id}/action-items` for SLO- and journey-linked action items. Both take `expectedRevision`. `GET /api/action-items` lists them, overdue first. An alert's URL becomes the incident link. Burns no SLO alert caught show which gap it was: no SLO covers it (an item to define one), or its SLOs did not alert (impact measured, an item to tune their alerts).
  - The portal edits links and action items on the burn; SLO and journey pages show open action items.
  - `errorBudgetPolicy.postmortemAbove` requires a postmortem when one burn consumes more than that share of the SLO's error budget. The burn says why, and the SLO's budget decision lists burns awaiting a published postmortem; unknown consumption, including after a definition change, stays unknown. It never changes the decision state.
  - Each affected SLO reports the budget consumed with the same arithmetic as status, or unknown with the reason, from when impact started (usually before the alert fired) until its alerts cleared.
  - Each SLO's error budget decision lists the budget burn action items linked to it that are past due (`overdueActionItems`), so `nines budget` and CI see unfinished follow-up work. They never change the decision (experimental, with `NINES_FEATURES=burns`).
- **Experimental [workflows and skills as code](docs/public/workflows-as-code.md)** (`NINES_FEATURES=workflows`): teams define reliability workflows and the agent skills they run, and Nines runs them.
  - `Workflow` and `Skill` are new `nines.dev/v1beta1` kinds, validated offline by `nines validate` and saved with `nines plan`/`apply` or `/api/resources/apply`. A Workflow has one trigger (manual, a budget burn opening or closing, an error budget state, or a UTC cron schedule) and up to 20 ordered steps (capture evidence, run a skill, require approval, add an action item, notify the tenant webhook), each optionally conditional on an earlier step's outcome. A Skill is a read-only review skill with the built-in skills' contract.
  - Every change is a revision; a revision is active only once an owner or editor other than its author approves its digest (`/api/workflow-definitions`, `/api/skill-definitions`).
  - The engine starts a run of the approved revision when its trigger fires, pinning the workflow and team skill revisions. Runs are durable and leased, so replicas never execute a step twice; one trigger event starts one run. Steps open real reliability reviews, wait for a person's approval, add action items to burns and send signed `workflow.notify` webhook events, and report failures plainly (no model, no webhook, no burn). Owners and editors start a test run, approve waiting steps and cancel runs (`/api/workflow-runs`). Runs report `nines.workflow.runs` and `nines.workflow.steps`.
  - The portal builds both on a drag-and-drop canvas like the service dependency map (keyboard included), with a code view of the same YAML, a skill editor, approval by another person, a Test run button, and each run's steps with links to its review and burn.
- Experimental skill evals: a Skill carries test cases under `spec.evals` (synthetic evidence, a question, phrases the answer must and must not say). The contract tier runs offline with scripted answers through the reviewer's own checks (`nines skills test -f FILE`, exit code for CI); the behaviour tier asks the tenant's review model each case (`nines skills evaluate`, `POST /api/skill-definitions/NAME/revisions/N/evaluations`). Results are kept on the revision per tier, shown on the skill and in its approval panel.

### Operations and releases

- **A [Helm chart](docs/public/deployment/kubernetes.md#install-with-helm)** for the server with an external PostgreSQL, the optional operator and CRDs, with secure defaults, a generated administrator password kept across upgrades, a values schema, and OpenTelemetry settings. CI installs it on kind; releases publish it to `oci://ghcr.io/ishantanu/charts/nines`, pinned to the release's image digests and signed with Cosign.
- **The OpenAPI contract covers every stable route,** including the platform API, CLI sign-in, audit, templates, search and topology. Schemas are generated from the Go types the handlers encode and checked against real responses, and a test fails if the Go client calls an undocumented operation. Inline request and response bodies now have named types; their JSON is unchanged.
- **[Monitor Nines itself](docs/public/deployment/monitoring.md):** platform and sign-in requests are labelled with their exact route; the tenant registry reports `nines.tenants`, reconcile outcomes, open failures and its last success; tenant lifecycle changes are traced and measured.
- Database changes now go through numbered, recorded migrations (`nines_schema_migrations`) applied once at startup under a lock. A release refuses to start against a database a newer release has migrated, naming the migration and the fix, and rollback means restoring the pre-upgrade backup. CI upgrades databases created by every published release (from v0.1.0-alpha.3) and checks that definitions, revisions, samples, journeys and status survive.
- Every capability now has one maturity level, beta for the stable core or experimental, recorded in one catalog that drives the new feature maturity guide, `nines capabilities` and the portal. Experimental pages carry an Experimental badge with what remains before beta, experimental telemetry providers say so where they are chosen, and Create from a goal is experimental as a whole.
- A [compatibility and deprecation policy](docs/public/compatibility.md) states what is covered, what counts as breaking, the 12-month deprecation period before removal in a major release, and the exceptions. Deprecations come from one list that drives the policy table and every warning: the server sends an HTTP `Warning: 299` header, the CLI prints `Warning: …` once on standard error, the Go client reports it through `Config.OnWarning`, and deprecated CRD versions are marked so Kubernetes warns `kubectl`. v1alpha1 resource YAML is the first entry, accepted through all 1.x releases. Release notes must have a Deprecations section.
- A [support policy](docs/public/compatibility.md#supported-releases) states which releases receive bug and security fixes, and a new [upgrade guide](docs/public/upgrading.md) collects the steps and each release's upgrade notes in one place.
- **Signed release archives.** Each archive, its SPDX SBOM and `SHA256SUMS` carry a keyless Cosign signature bundle (`.sigstore.json`) and GitHub build provenance; the [release notes](docs/public/release-notes.md) show how to verify them. Binaries are still not notarized.
- Release drafts link to the documentation site instead of relative paths, the container quick starts name the **Set API token** step, and the release notes and SLO practices status match what shipped in alpha.4.
- **Liveness no longer depends on the database.** A new `/livez` checks only the process; the Helm chart and Kubernetes manifests use it for liveness and startup, and `/healthz` (which checks the databases) for readiness, so a PostgreSQL outage takes Nines out of service instead of restarting it repeatedly.
- **Nines reports whether it is evaluating.** New metrics count SLO evaluations by data status (`nines.slo.evaluations`), provider queries per connection (`nines.provider.queries`) and rule deployments by outcome (`nines.rules.writes`). The monitoring guide suggests alerts for Nines not evaluating, SLOs with unknown status, failing connections, failing rule deployments and failing alert webhooks.
- **Prometheus can scrape Nines itself.** `OTEL_METRICS_EXPORTER=prometheus` (or `otlp,prometheus`) serves `/metrics` on a separate port, 9464 by default. The Helm chart has `telemetry.prometheus.enabled` and an optional `PodMonitor`, which the Prometheus Operator preset turns on.
- **Docs describe the beta, not an MVP.** Wording now matches the beta release, backup and restore describes the forward-only migration ledger, the verification log says its entries are dated, and the Audit log maturity entry links to its documentation. The experimental features turned on by their own configuration instead of `NINES_FEATURES` are listed with their settings, and the Kubernetes guide explains replacing an alpha operator with the chart's.
- **Helm chart: GitOps, features, https and a Prometheus Operator preset.** `credentials.generate: false` with `credentials.existingSecret` makes GitOps renderers fail instead of generating a new encryption key on every sync. A `features` value sets `NINES_FEATURES`. An ingress defaults the public URL to https even without a TLS Secret (`ingress.plainHTTP` opts out). `examples/prometheus-operator.yaml` is a values file that ends with burn alerts deployed as `PrometheusRule` resources. Upgrades pass a values file instead of `--reuse-values`.
- **SLOs published through the operator no longer show stale evidence after two minutes.** The portal treated the Ready condition's `lastTransitionTime` as a heartbeat, but it only changes when Ready does, so every healthy published SLO read "operator evidence is stale" two minutes after publishing. Freshness now comes from the evaluation the operator refreshes on every pass. `make test-alerting` checks the whole alerting path on kind: portal, operator container, Prometheus Operator, Alertmanager and a burn in Nines.
- **The website's offline CLI example downloads the release.** It fetches the archive for the reader's platform, checks it against `SHA256SUMS` and runs the bundled examples, with no Go toolchain. The version follows the Helm chart's `appVersion`. The workflow step tabs also put a space between each number and its label.

### Portal

- The demo now shows the SLO types: latency, freshness, sessions and throughput SLOs read from an in-process synthetic source through Nines' normal collection, window evaluation and measurement contract checks, and the agentic journey has a run objective. The demo still contacts no external service and keeps no default telemetry connection.
- Fix: **Add label** in the SLO form's optional settings did nothing, because an empty new row was dropped as soon as it appeared. It now stays until filled in, and a browser journey covers it.
- Fix: date-time fields passed read-only, autofocus and form-name settings the underlying control does not take through to the page, which React reported as unknown attributes. A read-only date-time field now shows as disabled.
- Dialogs taller than the window scroll. `nines login` explains when the server rejected an API key taken from the environment.
- Fix: the mouse wheel did not scroll the Define objective, Define journey and Edit journey dialogs, so on a short window their lower fields and Save button could not be reached. A leftover inner scroller took the wheel; the dialog body now scrolls alone, and other dialogs no longer carry scroll classes of their own.
- Fix: on a phone, the chart time range picker ran off the bottom of the screen. It now opens as a bottom sheet with the quick ranges in a compact grid, so every range and the Apply button are in view.
- Fixed a demo seeding race: when seeding crossed a minute boundary, the backfill fell one step outside the retained history and startup failed.
- **The documentation chapter cache is 42% smaller.** Each Astryx class string is stored once instead of on every element (2.99 MB to 1.74 MB), so new guides fit the 3 MB cache budget again. Published pages are unchanged.
- **A denser overview.** The tenant overview leads with four counts (meeting target, burning budget, unknown or missing data, burn-rate alerts), then a chart of an objective's SLI against its SLO target over the SLO window beside each critical user journey's steps and the SLOs they depend on, then a table of objectives with target, window, attainment, budget, burn rate and status. Unknown data is counted on its own, never as good or bad. Budget burn keeps its own per-service chart.
- **Linked journey steps and paged SLO lists.** On the overview, a line joins each journey's steps, each step marker shows its worst linked SLO health and its SLOs branch from it. The overview SLO table and the SLOs page (cards and table) page through many objectives instead of cutting them off or listing them all.
- **Tenant switching in the sidebar.** On wide screens the sidebar heading names the current tenant and opens the tenant menu; narrow screens keep the switcher in the header.
- **One toolbar for the SLO inventory.** Active and archived, cards and table, the type and label filters, and a sort menu: least budget remaining (the default), highest burn rate, lowest SLI, name or service. SLOs without data sort last.
- **The light and dark switch in the sidebar.** On wide screens it sits in the sidebar footer beside the collapse button; narrow screens keep it in the header, which no longer repeats the role shown in the account menu.
- **Clearer telemetry connection setup.** When adding connections is turned off, the Telemetry connections page says which server settings turn it on and links to the guide, instead of only disabling the button.
- **Product site visuals.** The product site shows the checkout journey branching to the steps that depend on SLOs, and a provider graph with Prometheus and Grafana Mimir as the primary backends and the other adapters marked experimental.

### Testing and CI

- CI holds suite-wide Go coverage and the portal's line coverage at 80%, and fails a pull request that lowers either. A page tour renders every portal page and several journeys against recorded responses from the synthetic demo, and a route tour requires every GET route of the demo server to answer without a server error.
- A browser layout suite checks every page and dialog at desktop and phone sizes for sideways scrolling and for dialogs the wheel cannot scroll to their last control.
- The README shows CI, browser journey, Go and portal coverage, release, documentation and license badges. Coverage and the journey result are published from `main` to the data-only `badges` branch.
- The browser journeys give the server only an explicit list of environment variables, so a model provider key in the caller's shell can never be used by an end-to-end run.
- The playground sends workflow `notify` events to a receiver that verifies them (`docker compose ... logs webhook-receiver`), and a review model is now opt-in through playground-only settings (`NINES_PLAYGROUND_MODEL_PROVIDER` and friends), so a provider key in your shell is never used.
- **Changelog fragments.** Pull requests describe their change in `changes/<name>.md` instead of editing `CHANGELOG.md`, so they no longer conflict with each other; `scripts/release/changelog.py release` folds the fragments into the version's sections when a release is tagged, and CI validates them.
- **Disposable PostgreSQL fixtures wait for the real server.** The collector, identity and upgrade checks now test readiness over TCP, so they no longer start while the image restarts after initialisation, and the collector check prints the database log if PostgreSQL never becomes ready.
- **`make verify` before committing.** It runs the checks of CI's lint, test and browser-journey jobs locally against a disposable database, from lint and the API contract to the PostgreSQL suite and the browser journeys.
- **The SLO browser journey no longer depends on the clock.** It pushes its hour of samples early in a minute, so the status it reads still covers the whole window.

### Dependencies

- **Security: Go 1.27.5 and `golang.org/x/net` 0.64.0.** They fix six Go standard library vulnerabilities in code Nines reaches (GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052). v0.1.0-alpha.4 was built with Go 1.27.4; upgrade to get the fixes.
- Dependencies: Prometheus 0.316, aws-sdk-go-v2, x/crypto 0.60, metricsql, OpenTelemetry Go 1.48, OpenTelemetry JS 0.302/3.1 (moved together), go-oidc 3.22, lucide-react, setup-go and setup-node.
- Go dependencies: the MCP Go SDK 1.9.0, AWS SDK for Go v2 (S3 1.117.0), `golang.org/x/oauth2` 0.38.0 and `spf13/pflag` 1.1.0. MCP tool errors still carry their error code and recovery as structured content, which the SDK no longer copies from the typed output.
- **License notices for Astryx 0.7.20 and rrweb 2.4.0.** Neither release ships a license file in its npm packages, so the site and release notices use reviewed upstream copies pinned to their release tags.

## v0.1.0-alpha.4

- Move the portal, public site and documentation pages onto Astryx with the shared `nines` theme and self-hosted Figtree. Documentation markdown renders Astryx headings, links, code, quotes and tables as static HTML with no added client script. New login page, home overview and SLI charts.
- Add SLO practices drawn from SRE guidance, each opt-in and deterministic: low-traffic confidence for burn alerts, SLO labels and roll-ups, graduated error-budget response levels, journey run objectives for agentic journeys, session SLIs, good-minute SLOs, per-customer reports, failure concentration, cohort peer comparison, composed availability ceilings, target-change comparison with delivered reliability, and an adoption review. Missing data stays unknown and approximations are labelled.
- Give every SLO type a guided form (availability, latency, sessions, good-minute, per-customer, labels and journey run objectives) and highlight the types in the portal (type badges and filter, Home overview). The Define dialog is simplified to one **SLO type** choice that defaults to availability, then a name, service, metric and filters, with identifiers, intervals, templates and optional settings collapsed; it is about 55% shorter. Type names are the same in the select, badges, filters and documentation, and templates are offered only for the chosen type. A new SLO types guide includes a provider support table.
- Add optional Git delivery on GitHub and GitLab: **Propose via Git** opens a pull or merge request with the exact reviewed SLO or journey definition instead of applying it. Includes digest and revision checks, idempotent retries, orphan-branch cleanup, applied-state and drift reporting, owner/editor-only authorization, CLI (`nines git`), Go client and OpenAPI operations.
- Add migration from Sloth and Pyrra: offline conversion to reviewed Nines SLOs with per-SLO notes, explicit skips for anything that cannot be converted faithfully, experimental-by-default lifecycle, a portal import dialog with plan-then-apply, `nines import`, `POST /api/migrations/convert` and conformance tests against the projects' published examples.
- Add native CLI device login with optional operating-system credential storage, and read-only intent measurement candidates, service context, evidence/trade-off comparison, preparation-gap evidence and review packets across API, Go client, CLI and MCP.
- Tighten release hygiene: lint-clean Go and Python, OpenAPI contract version 0.1.0-alpha.4, and attribution for third-party conformance fixtures.
- Publish signed multi-architecture container images for each release: `ghcr.io/ishantanu/nines` (server and MCP server) and `ghcr.io/ishantanu/nines-operator` for `linux/amd64` and `linux/arm64`, with keyless Cosign signatures, GitHub build provenance and SBOMs. The shipped Kubernetes and operator manifests reference them, and a new container images guide covers running and verifying them. The server image now cross-compiles and moves to Alpine 3.23.
- Add Windows amd64 and arm64 release archives with the CLI, server and MCP server, smoke-tested on a Windows runner. The CLI no longer rejects its own configuration on Windows, where Unix permission bits do not apply.
- Add the remaining SLI kinds from the SRE book as SLO types: correctness, durability and coverage (counter ratios), freshness (a data-age histogram at a threshold) and throughput (`badInterval.minGoodEvents`: the share of intervals that processed at least a minimum volume). They are first-class in YAML, the API, CLI, operator CRDs, intents and the portal's SLO type select, which also offers per-customer reporting. A test proves Nines' engine and its generated recording rules judge throughput and good-minute intervals identically under the real PromQL engine. Pipeline correctness, pipeline freshness and storage integrity templates now carry their own types (revision 2), and a pipeline coverage template is added.
- Present SLO intents as **Create from a goal** everywhere (button, sidebar, page, docs), the reviewed path with evidence and a separate approval, distinct from Define objective. Goals use the shared SLO type list and wording, accept the new ratio and threshold types, collapse optional settings like Define objective, and mark only model drafting and model-directed runs as experimental.
- Fix portal dialogs opening out of frame on a scrolled page, and documentation tables that clipped columns and broke words mid-letter.
- Update Go to 1.27.4 (fixes GO-2026-6859 in `net/http`) and dependencies: `golang.org/x/net` 0.62.0, `pgx` 5.13.0, `go-jose` 4.1.9, AWS SDK for Go v2 1.48.0 (S3 1.114.10, credentials 1.21.0), Vite 8.3.8, `@vitejs/plugin-react` 6.3.0, `lucide-react` 1.73.0, `cn` 0.5.2 and `@types/node` 26.6.6. The unused Astryx CLI development dependency was removed. Dependabot's web dependency PRs now rebuild the embedded portal automatically.

## v0.1.0-alpha.3

- Catch up delayed scheduled collection from the last successful source watermark, with bounded requests and regression coverage for alert recovery; add focused diagnostics to packaged recovery tests.

- Separate provider credential identities from content digests using Argon2id; remove the ineffective CodeQL suppression.
- Preserve explicit subsecond latency units in forms and natural-language drafts; reject unitless form thresholds.
- Show actionable intent capacity limits and offer a fresh goal-only conversation while retaining the original audit history.
- Give playground checkout counters a 2s scrape cadence for their 10s increase windows, avoiding sparse-input coverage gaps without weakening burn-alert thresholds.
- Check actual one-shot setup exit codes in the playground launcher, including setup containers that finished before the wait began.

- Prefer shortWindow/longWindow duration strings in burn-policy YAML, with strict parsing, legacy seconds input and matching portal/CLI/operator exports.

- Treat New Relic no-event notices as empty measurements without fabricated coverage; use provider-neutral collection failure text.

- Replace per-chart sample tables and time-point scrubbers with direct pointer/keyboard inspection and compact synchronized readouts.

- Enable VictoriaMetrics connection creation in the portal and managed API, with optional bearer credentials and explicitly authorized cluster account/project routing.

- Remove PostHog operator diagnostics and external recorder configuration; retain consent-based native replay. Simplify overview health counts and show measurement labels as readable fields instead of raw JSON.

- Consolidate dependency PRs #46–#53: update setup-node, Prometheus, x/time, Lucide, PostHog and Vitest; migrate browser telemetry to coordinated OpenTelemetry 3 packages with three-signal export and redaction regression coverage.

- Add opt-in OAuth-protected remote MCP with tenant-fixed, distinct client/user bindings, read-only defaults, request limits and SDK conformance tests; preserve stdio and align Nines credential environment variables.
- Add credential-free provider contract checks and real VictoriaMetrics container acceptance to CI.

- Add on-demand native Datadog/New Relic SLO attainment, history and explicit budget provenance, plus bounded discovery and experimental reviewed YAML import drafts across API, Go client, CLI and MCP.

- Consolidate local playground profiles in one Compose file and add a launcher that remembers backend, Jev, sample workloads and private provider configuration.


- Allow explicit localhost/127.0.0.1 aliases in playground authentication on the configured port, preserving CSRF checks, host-only cookies and strict production origins.


- Show bundled provider SVG symbols and connection identities beside SLOs. Correct workspace provider labels, restrict guided selectors to compatible adapters and document native publication separately from collection and vendor alerting.

- Add reviewed New Relic event-count SLI/SLO publication with account/entity verification, immutable revision ownership, provider-generated metric queries and explicit managed-connection opt-in.

- Add reviewed Datadog native metric SLO publication for 7/30 day windows, explicit connection opt-in and verified provider links. Native burn monitors remain separate.

- Add experimental Google Cloud Monitoring DELTA-count collection, explicit ADC/token authentication, bounded filter validation, reviewed immutable native SLO revisions and separate native health evidence.

- Add experimental dataset-pinned Dash0 collection, reviewed native SLO publication with ownership/version fencing, and offline OpenSLO v1 export with explicit omission warnings.

- Add experimental VictoriaMetrics interval-count collection for single-node and pinned cluster tenants, with official MetricsQL parsing, SLO count-shape validation, explicit partial-response refusal and a disposable real-backend acceptance test.

- Add experimental New Relic NerdGraph event-count collection through the provider extension API, with pinned accounts, bounded NRQL, Nines burn-policy evaluation and setup examples.

- Add a versioned compiled telemetry-provider registry and experimental read-only Datadog count collection, with explicit query languages, tenant credential references and capability discovery.

- Add explicit GitHub review planning and immutable PR-comment publication, guarded by sharing consent, conversation and report digests, current revision and PR head checks. Approval and application remain independent Nines operations.

- Add privacy-preserving diagnostic categories for unexpected synthetic draft evaluation outcomes, without storing model or input text.

- Accept a single complete JSON code fence in portable model output mode while retaining strict decoding and review safeguards.

- Remove a misleading JSON-mode drafting example and add opt-in single-case synthetic live evaluation; deterministic safety checks remain unchanged.

- Publish a versioned OpenAPI 3.1 contract for core SLO and reviewed intent workflows, with route and critical Go-field checks. Other endpoints and full resource schemas remain outside the initial contract.

- Add a practical HTTP API guide, repository instructions for coding agents and per-page Markdown with a copy control for documentation.

- Improve public SLO guidance, documentation canonical URLs and the LLM-readable documentation index; explain Mimir authentication and tenant mapping.
- Expand opt-in Jev acceptance with negative controls for undefined success criteria; model behavior remains subject to acceptance evaluation.

- Add audited review artifacts across HTTP, CLI, Go and read-only MCP, with a Markdown format for CI review.
- Add opt-in, tenant-scoped signed workflow notifications with retryable PostgreSQL delivery and Go receiver verification.

- Add resumable headless intent status across HTTP, CLI, SDK and read-only MCP, with explicit human gates, saved runtime outcomes and an end-to-end CLI acceptance test for independent approval/application and reviewed rollback.

- Add opt-in Jev screenshot assessments linked to exact journey revisions, contract-bound sharing consent, bounded image normalization, image-free durable receipts and separate human review through the portal, CLI and Go client.
- Require separate replay capture and tenant-sharing attestations, retain versioned consent receipts, expose operator privacy notices and capture controls, and add owner-only permanent deletion. Optional PostHog diagnostics require fresh permission and exclude private/evidence panels.

- Add reviewed tenant-owner SLO retirement across HTTP, CLI, Go client and portal, with retained historical reads, concurrent-reference fences, durable audit/tombstones and retryable owned-rule cleanup at the original trusted destination.
- Qualify observed dependency links with actual sample age, series continuity, provenance, declared-link alignment and journey steps. Add an optional instrumented HTTP chain and real exporter-outage acceptance.
- Complete operator acceptance for provider outage/credential rotation and independent severity alert lifecycles on actual Prometheus/Mimir rule output.


- Add a visual service dependency editor with revisioned positions, directed links and SLO references; discover reviewable Kubernetes candidates from local exports or opt-in tenant-scoped cluster inventory with namespace-only RBAC.

- Simplify SLI charts to measured attainment and target, retain incomplete-history qualifications, and add keyboard time inspection, equivalent data tables, readable responsive panels and accessible theme/control contrast checks.

- Package Jev playground configuration behind an explicit optional Compose override for Prometheus and Mimir, preserving key-free default startup and all tenant/rule destinations.
- Reduce documentation scripts to about 9.5 KB with independent static-page enhancement, cached chapter navigation, responsive sticky chapter menus, history restoration and CI bundle budgets.

- Keep guided SLO measurement, settings and YAML edits synchronized, preserve intent authoring context and invalidate stale reviews on tab changes. Prevent implicit replacement of custom measurements and cancel requests when editors close or tenants change.

- Add guided critical user journey definitions with tenant-scoped SLO selection, step dependencies, optional agent contracts and reviewed YAML parity. Standardize spacing, select widths and responsive dialog layout across reliability, telemetry and administration forms.

- Add a separate platform admin console with exact-identity authorization, global account and tenant-membership controls, session revocation, atomic platform audit records and persisted Jev pause/daily-request policies.

- Optional native Jev System One assessments in intent preparation: separate tenant opt-in and consent, bounded category and definition-clarity judgments, audit receipts and deterministic review gates.

- Accept equivalent integer histogram boundary labels such as `2` and `2.0` in generated latency measurements, with strict per-population evidence and duplicate rejection.

- Add an optional Go-based AI workload playground with template-generated experimental SLOs, evaluation completion coverage, linked critical user journeys, named failure scenarios and Prometheus/Mimir degradation/recovery checks.

- Add a provider-neutral template-selection acceptance suite with nine semantic/adversarial scenarios, 45 scripted protocol contracts, separate model/guardrail scoring, pinned corpus/catalog/skill identities and explicit live-run reports.

- Add bounded template discovery and rendering to agentic intent preparation, with catalog fencing, scope/commitment checks, durable template provenance and human confirmation before reviewed changes.
- Add declarative SLO extension bundles with typed inputs, policy/evaluation contracts, conformance tests, immutable lockfiles, pinned local/HTTPS/Git installation, private tenant catalogs and portal/MCP/operator rendering.

- Add a shared categorized catalog of 15 experimental SLO templates, offline CLI generation, tenant API/Go-client reads, read-only MCP rendering and a portal SLI picker. Include agent/LLM/inference guidance, 120 deterministic template/intent checks and six additional model-drafting cases.

- Add `make test-identity` and a dedicated CI job for real OpenLDAP LDAPS/StartTLS, disposable PostgreSQL and native CLI/browser authorization, including durable sessions, role changes, explicit revocation, directory failure and exact consent checks. Document the real-Entra acceptance boundary and effective SSO session lifetime.

- Enforce transaction-bound measurement-quality and error-budget safety checks before reviewed intent changes, with current reviewer authorization and separately approved, expiring corrective-work exceptions.
- Persist post-apply/rollback runtime and SLI observation, require sustained evidence, detect drift or observed regressions, and bind safety/outcome reports into the independent audit journal. Expose outcomes through the portal, CLI, Go client and read-only MCP verification.

- Add revision-bound measurement-quality reports, configurable count/freshness requirements and explicit bounded cohort inspection for Prometheus/Mimir.
- Add SLO-owned error-budget response policies, fail-closed CLI CI checks and frozen budget evidence in agent proposal reviews.
- Document provider extension interfaces and the current lack of native New Relic/Datadog adapters.

- Added optional SLO/intent lifecycle across server, CLI, portal, agent context and Kubernetes CRDs. Noncommitted objectives retain measurements and recording rules while suppressing burn alerts.
- Added per-policy minimum traffic counts for both burn windows and validation rejecting unreachable burn thresholds.
- Lifecycle edits retain measurement evidence, use revision checks and show promotion warnings in reviewed plans.
- Credited both editions of *Site Reliability Engineering* alongside Sloth and Pyrra.

- Rename the portal connection area to Telemetry connections, retaining legacy bookmarks and API/YAML contracts. Add responsive SLO timelines with shared pointer/keyboard inspection, UTC axes, dark-theme colors and an explicit-apply custom time-range picker.

- Preserve approved navigation, controls and known UI states in session replay while masking private values, with a shared server-enforced label catalog and explicit recording policy.

- Harden replay scope transitions, private-region exclusion, stored-payload integrity, structural validation and visible player failures. Prevent stale save responses from changing navigation or discarding a newer capture; document the desktop/offline release acceptance matrix.

- Add optional provider-neutral S3-compatible audit storage configuration and document Ceph RGW as the open-source target. Add disposable Ceph/OpenBao container acceptance for TLS, encryption, retry idempotency and COMPLIANCE retention.

- Add opt-in per-tenant S3 Object Lock archival with durable delivery claims, retries, exact version/content/compliance-retention verification and portal/CLI receipt status.
- Attach portable replay download links before clicking them and validate export/player size.

- Require approval notes and a different applying identity for agent-proposed SLO changes and rollbacks. Audit proposal-preparation failures and routed malformed governance requests.
- Add an independently retained tenant decision journal with filtered portal/API/CLI access, frozen proposal readback, paginated conversation exports and full NDJSON CLI exports.

- Keep replay recording controls visible on SLO detail and missing-resource pages, report recorder startup failures, and preserve CSS layout declarations while removing generated content in browser/server masking. Add a hosted session replay guide and explicit browser/export acceptance boundaries.

- Add direct recent source collection from SLO details and `nines collect --recent`, surface saved collection evidence, and browse bounded metric names/labels in the selected Prometheus or Mimir source. Report empty queries separately from connection errors without rewriting saved measurements.

- Lead SLO views with observed SLI attainment and the SLO target instead of a generic unknown health badge. Show partial-window coverage, no traffic and missing measurements explicitly, with alert state and rule activation kept separate.

- Give the portal canonical `/login` and tenant-scoped page/resource URLs, restore views with browser Back/Forward, prevent late intent-creation responses from overriding navigation, keep deep links reloadable, and reject cross-tenant navigation without replacing it with another tenant's data. Generate UUIDv4 record IDs, keep credentials out of URL/storage return state, exclude credential forms from replay and prevent referrer disclosure.

- Serve product documentation directly from the website with hierarchical chapter navigation, heading links, search, canonical example downloads and static HTML pages for GitHub Pages. Add latency-ratio, critical user journey, intent and MCP guides.
- Pin browser and linked CLI authentication sessions to their provider identity. Removed providers and changed issuer/client or LDAP identity configuration require sign-in again; secret rotation and live tenant role checks remain independent. Pre-pinning sessions require one new sign-in after upgrade.

- Automatically reconcile saved SLO recording and alert rules through owner-enabled Prometheus, Mimir or operator destinations, with persistent retry/pause controls and separate runtime evidence. The playground enables this flow without manual rule apply.

- SLOs now own structured measurements directly. Portal authoring, intent review, offline rule generation, connected telemetry verification and Kubernetes reconciliation work without creating a separate measurement binding. Measurement edits follow the SLO revision and review lifecycle.

- Allow same-name SLO measurement edits with atomic revision archives, fresh active coverage, explicit review warnings and revision-isolated Prometheus/Mimir recording rules.

- Freeze recommendation rationale and evidence into intent change sets, record reasoned approvals/rejections and audited transaction receipts, and add separately reviewed, revision-safe configuration rollback through UI, CLI and the Go client.

- Publish owner-reviewed portal SLOs through the Kubernetes operator, with persistent route pins, distinct portal/Kubernetes revisions, status readback, least-privilege RBAC and guarded withdrawal.

- Add opt-in native Prometheus reload after reviewed rule apply, separate configuration/activation/runtime results, truthful file-written status and a real shared-mount acceptance test. The playground uses this path without a separate watcher.

- First-class alpha Kubernetes operator: release binaries, Kustomize installation, separate credentials, generation-scoped provider evidence, visible blocked cleanup, real API/RBAC/GC/failover acceptance and packaged container smoke checks.

- Rule deployment ownership/write guards, bounded Mimir readback recovery, namespace-aware runtime inspection and actionable UI/CLI diagnostics.
- Revision/digest-scoped recording markers and independent query-dataset output evidence, plus real operator selector and critical/warning alert timing/recovery acceptance fixtures.

- Tag-triggered alpha release drafts for Linux/macOS on amd64/arm64, with archive verification, build metadata and binary smoke checks.
- Practical site examples for the Prometheus playground, CLI, tenant access, SLI queries, Go client and MCP, plus self-contained latency SLO and experimental intent YAML.

- Consistent `admin` / `admin` login for the in-memory demo and loopback playground, with persistent password policy unchanged.

- Prominent web-login credential reference, required environment-backed Compose database passwords and generated CI database credentials.

- Pinned Go/Python lint and formatting gates in Make/CI, checked CLI output/lock-cleanup errors and stricter test fixtures.

- Prometheus-only default playground, with Mimir available through an optional Compose override/profile.

- Consistent default UI builds across local/CI environments and release-aware MCP identification.

- Shared SVG branding across the portal, sign-in screens and GitHub Pages.
- Local-account defaults for persistent Compose and Kubernetes, private credential setup and reviewed deployment guides.

- Named burn-rate policies with independent severity, windows, alert state and history selection.
- Tenant user management, local password sign-in and session revocation on password reset.
- Managed Prometheus/Mimir data source CRUD with encrypted credentials and tenant destination boundaries.
- Playground verification of local sign-in, user/source management and critical/warning alert firing and recovery.

- Separate SLO definition, collection, rule deployment and external evaluation evidence in the UI, API and CLI.
- Self-contained Prometheus/Mimir Compose playground with synthetic traffic and burn-alert/recovery verification.

- Go 1.27.3 across source builds, CI, container builds and documentation.
- Deployment guides and single-instance Linux/Kubernetes reference configuration.
- Community acknowledgements for Sloth and Pyrra.

Initial MVP feature baseline:

- Versioned SLO and critical user journey YAML, explicit links, review and revision checks.
- Prometheus/Mimir measurements, rolling objectives, budgets, charts and burn-rate rule generation.
- Tenant-scoped API, PostgreSQL persistence, configured identity providers and roles.
- Offline/connected Cobra CLI, Go client and stdio MCP adapter.
- Experimental intent/review workflows, session replay and Kubernetes reconciliation.
- Apache-2.0 license, public module path, focused setup and operations documentation.
- Public source packaging, build metadata, dependency notices, CI and candidate artifact preparation.
- SVG branding, a prerendered product site, agent-readable site guidance and a GitHub Pages workflow.
- Patched Go minimum toolchain and networking dependency for current vulnerability findings.

See the release checklist for verification still required before tagging.
