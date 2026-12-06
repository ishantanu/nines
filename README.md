<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/public/brand/nines-dark.svg">
  <img src="docs/public/brand/nines.svg" alt="Nines" width="248" height="70">
</picture>

# Nines

[![CI](https://github.com/ishantanu/nines/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ishantanu/nines/actions/workflows/ci.yml?query=branch%3Amain)
[![Browser journeys](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fishantanu%2Fnines%2Fbadges%2Fe2e.json)](https://github.com/ishantanu/nines/actions/workflows/ci.yml?query=branch%3Amain)
[![Go coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fishantanu%2Fnines%2Fbadges%2Fgo-coverage.json)](CONTRIBUTING.md#coverage)
[![Portal coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fishantanu%2Fnines%2Fbadges%2Fportal-coverage.json)](CONTRIBUTING.md#coverage)
[![Release](https://img.shields.io/github/v/release/ishantanu/nines?include_prereleases&sort=semver&label=release)](https://github.com/ishantanu/nines/releases)
[![Documentation](https://img.shields.io/badge/docs-ishantanu.github.io%2Fnines-blue)](https://ishantanu.github.io/nines/docs/)
[![License](https://img.shields.io/github/license/ishantanu/nines)](LICENSE)

Service level objectives and critical user journeys as versioned YAML, with a portal, CLI, Go client, Kubernetes operator and optional agent workflows.

- **Measure reliability:** connect Prometheus or Mimir (or try experimental [Datadog, New Relic, VictoriaMetrics, Dash0 and Google Cloud collection](docs/public/provider-adapters.md)) and inspect SLI attainment, coverage, error budgets and burn alerts.
- **Publish reviewed objectives:** create native [Datadog](docs/public/provider-adapters.md#publish-a-native-datadog-slo), [New Relic](docs/public/new-relic.md), [Dash0](docs/public/dash0.md) or [Google Cloud](docs/public/google-cloud.md) SLOs within their supported subsets. Native burn-monitor publishing remains separate.
- **Pick the right SLO type:** [every SLI kind from the SRE book](docs/public/slo-types.md), namely availability, latency, correctness, durability, freshness, coverage and throughput, plus sessions, good-minute and journey run objectives, with per-customer reports, labels and budget response levels as add-ons. Each guide says [which providers support it](docs/public/slo-types.md#which-providers-support-which-types).
- **Map user outcomes:** link SLOs to critical user journey steps and service dependencies.
- **Review changes:** plan, approve and apply exact revisions, with audit records and separately reviewed rollback.
- **Deliver through Git:** optionally open a reviewed pull or merge request on [GitHub or GitLab](docs/public/git-delivery.md) instead of applying, with drift and applied-state reporting. Your pipeline deploys it.
- **Migrate in:** [convert Sloth and Pyrra definitions](docs/public/migration.md) into reviewed Nines SLOs and run them beside your current rules.
- **Work with agents:** use provider-configurable models, deterministic CLI skills and tenant-scoped MCP tools over stdio or opt-in [remote OAuth HTTP](docs/public/remote-mcp.md).
- **Run it yourself:** use native binaries for Linux, macOS and Windows, [signed container images](docs/public/deployment/container-images.md), Docker Compose, or Kubernetes with a [Helm chart](docs/public/deployment/kubernetes.md#install-with-helm).

**Beta, under active development.** The stable core is covered by the [compatibility and deprecation policy](docs/public/compatibility.md), which states what you can rely on across releases. Resources use `nines.dev/v1beta1` YAML; `nines.dev/v1alpha1` is still accepted. Experimental features, such as budget burns, workflows and session replay, are off unless the server turns them on; production-scale readiness has not been established.

<a href="docs/public/brand/nines-overview.jpg">
  <img src="docs/public/brand/nines-overview.jpg" alt="Nines overview with synthetic health counts, an SLI chart against its SLO target and linked critical user journeys" width="760">
</a>

*Synthetic demo workspace. [View the full-size screenshot](docs/public/brand/nines-overview.jpg).*

<details>
  <summary>Watch: sign in and create an SLO in the portal (about 25 seconds)</summary>

  <img src="docs/public/brand/nines-create-slo.gif" alt="Screen recording of signing in to the Nines portal, naming the SLO, entering a metric and label filters, verifying telemetry against Prometheus, reviewing the definition, saving it and opening the new SLO" width="760">

  Recorded against the [local playground](#try-the-demo) with its synthetic sample service. The same steps are written out in [create an SLO in the portal](docs/public/measurements.md#create-an-slo-in-the-portal).
</details>

<details>
  <summary>Measurement summary and detailed SLI charts</summary>

  <a href="docs/public/brand/nines-performance.jpg">
    <img src="docs/public/brand/nines-performance.jpg" alt="Synthetic checkout SLO showing measured SLI against its target, remaining error budget and multi-window burn rate" width="760">
  </a>

  <a href="docs/public/brand/nines-measurements.jpg">
    <img src="docs/public/brand/nines-measurements.jpg" alt="Per-service budget burn and a donut counting objectives by complete, partial and missing measurement-window coverage" width="760">
  </a>

  Synthetic demo workspace (`go run ./cmd/server -demo`). [View detailed SLI charts](docs/public/brand/nines-performance.jpg) or the [measurement summary](docs/public/brand/nines-measurements.jpg).
</details>

## Try the demo

1. Clone the repository and enter it:

   ```sh
   git clone https://github.com/ishantanu/nines.git
   cd nines
   ```

2. Start the in-memory demo with Go 1.27.4 or later:

   ```sh
   go run ./cmd/server -demo
   ```

3. Open [localhost:8080](http://127.0.0.1:8080) and sign in with **admin / admin**.

Or run a released image without cloning. A container listens on all interfaces, so it needs a random API token. Open the page, choose **Set API token**, paste the token, then sign in with **admin / admin**:

```sh
export API_TOKEN="$(openssl rand -hex 24)"; echo "$API_TOKEN"
docker run --rm -p 127.0.0.1:8080:8080 -e API_TOKEN ghcr.io/ishantanu/nines:v0.1.0-beta.1 -demo
```

- Includes synthetic SLOs of several types (availability, latency, freshness, sessions and throughput), critical user journeys with an agentic run objective, and critical/warning burn policies. The typed SLOs read from an in-process synthetic source; the demo contacts no external service.
- Resets on restart; keep this demonstration on loopback.
- Node is not required to run the committed UI build.

## Provider support

- **Prometheus / Mimir:** collection, discovery, recording and burn-rate rules; portal or tenant-file configuration.
- **Datadog / New Relic:** experimental collection, reviewed native SLO publication, on-demand native results and reviewed YAML import drafts; portal or tenant-file configuration.
- **Dash0:** experimental collection and native OpenSLO publication; configure publication in the tenant file.
- **Google Cloud Monitoring:** experimental DELTA-count collection and native SLO publication; tenant-file configuration with ADC or an access token.
- **VictoriaMetrics:** experimental interval-count collection; tenant-file configuration.
- Provider symbols beside SLOs identify the telemetry connection. Native publication has separate review and verification evidence; native vendor alert creation is not included.
- See the [support matrix, query validation and acceptance limits](https://ishantanu.github.io/nines/docs/provider-adapters/).

## Test Prometheus locally

1. Start with Docker Compose v2 and Python 3 available. The launcher creates a private `.env` on first use and preserves existing credentials:

   ```sh
   ./playground up
   ```

2. Open [localhost:18080](http://localhost:18080), sign in with **admin / admin**, and select **Playground Prometheus**.
3. Run the optional end-to-end verifier; allow several minutes:

   ```sh
   ./playground verify
   ```

- Add options once: `./playground up --mimir --jev`, `--ai`, `--topology` or `--providers /private/path/tenants.yaml`. Subsequent commands remember the selection.
- Use `./playground logs`, `./playground status` and `./playground down`. Shutdown preserves data.

- Includes PostgreSQL, Prometheus and a synthetic checkout service.
- Automatically deploys the sample SLO's recording and alert rules.
- Verifies collection, rule evaluation, critical/warning firing and recovery, users and RBAC.
- Optional profiles: [Mimir](https://ishantanu.github.io/nines/docs/deployment/playground/#optional-mimir-profile), [AI workloads](https://ishantanu.github.io/nines/docs/deployment/ai-playground/) and [Jev advice](https://ishantanu.github.io/nines/docs/deployment/playground/#optional-jev-advice).
- Follow the [playground guide](https://ishantanu.github.io/nines/docs/deployment/playground/) for queries, troubleshooting and shutdown.

## Login credentials

- **In-memory demo:** `admin` / `admin` at `localhost:8080`.
- **Playground:** `admin` / `admin` at `localhost:18080`, unless `NINES_PLAYGROUND_PASSWORD` was set before first startup.
- **Persistent Compose:** `admin` and your private `NINES_BOOTSTRAP_PASSWORD` from `.env`; no fixed web password.
- **Database:** `POSTGRES_PASSWORD` is required through `.env` or the environment. It is separate from the web password and API credentials.
- **Existing data:** bootstrap variables do not reset retained account passwords. Use **Access control → Users** to change a known password.

## Use the CLI without a server

```sh
make cli
bin/nines init slo --name checkout --window 28d --out checkout.yaml
bin/nines validate --offline -f checkout.yaml --agent
bin/nines rules generate --offline -f checkout.yaml --tenant commerce
bin/nines capabilities --offline --agent
```

- Keep the measurement, target, window and alert policies in one SLO definition.
- Start from the [availability](examples/request-success.slo.yaml) or [latency](examples/request-latency.slo.yaml) example; no separate measurement binding is required.
- Validation checks the contract; it does not verify that telemetry exists or measures the intended outcome.
- Offline rule generation writes YAML. Deployment requires a configured server route, provider reload or operator.
- Use `-f -` for stdin and `--agent` for structured automation output. See the [CLI guide](https://ishantanu.github.io/nines/docs/cli/).

## Run a persistent workspace

```sh
python3 scripts/setup-local.py
docker compose -p nines up --build -d
```

- Open [localhost:8080](http://127.0.0.1:8080); sign in as `admin` with `NINES_BOOTSTRAP_PASSWORD` from the generated private `.env`.
- PostgreSQL data persists in its own volume.
- Manage tenant users and roles under **Access control**; configure OIDC/Microsoft Entra or LDAP through server-owned identity settings.
- For native execution, supply `DATABASE_URL` and `API_TOKEN` through the environment; the binary does not automatically load `.env`.

Connect the CLI with an API key or configured SSO:

```sh
bin/nines config set-context production --server https://nines.example.com --tenant commerce
# Set NINES_API_KEY privately, or sign in through configured SSO:
bin/nines login --context production --method sso
bin/nines get slos --context production --agent
bin/nines plan --context production -f reviewed.yaml --agent
bin/nines apply --context production -f reviewed.yaml --expected-revision 0 --agent
```

- The server enforces tenant membership and roles for every connected client.
- `API_TOKEN` remains an alias for API-key authentication.
- Use the [deployment guides](https://ishantanu.github.io/nines/docs/deployment/) for Compose, Linux, Kubernetes and the standalone operator.

## First-release scope

- **Definitions:** revisioned SLOs, critical user journeys and explicit journey-step links in YAML.
- **Measurement:** event ratios, provider windows, configurable rolling windows, quality checks, cohorts and error budgets.
- **Alerts and rules:** up to eight named severity-based burn policies; Prometheus files/reload, Mimir ruler or Kubernetes operator destinations.
- **Change control:** exact-revision review/apply, audit history, archival and separately reviewed rollback. Configuration rollback cannot restore consumed budget.
- **Dependencies:** visual service maps, offline Kubernetes imports and optional namespace-scoped discovery with review.
- **Identity:** local accounts, API/service-account keys, OIDC/LDAP, tenant roles, teams and a separate platform admin console.
- **Clients:** tenant-aware portal, offline/connected Cobra CLI, typed Go client and stdio MCP adapter.
- **Operator:** standalone GitOps reconciliation, namespaced RBAC, lease-based standby and generation-scoped provider diagnostics.
- **Extensions:** built-in, file, HTTPS and commit-pinned Git templates render ordinary YAML without executing runtime code.
- **Experimental:** model-assisted intents, Jev advice, agent/LLM/inference templates and session replay. Models are optional, including local providers.

See [supported limits](https://ishantanu.github.io/nines/docs/operations/), [experimental features](https://ishantanu.github.io/nines/docs/experimental/) and [verification evidence](https://ishantanu.github.io/nines/docs/verification/).

## Binaries, images and the Helm chart

- Download Linux, macOS and Windows archives for amd64 and arm64 from [GitHub Releases](https://github.com/ishantanu/nines/releases).
- Archives contain the CLI, server, MCP adapter, examples and dependency licences; Linux and macOS archives also include the operator.
- Signed multi-architecture images: `ghcr.io/ishantanu/nines` (server) and `ghcr.io/ishantanu/nines-operator`, tagged with the release version. See [container images](https://ishantanu.github.io/nines/docs/deployment/container-images/).
- A signed Helm chart, `oci://ghcr.io/ishantanu/charts/nines`, pinned to the release images. See [Kubernetes](https://ishantanu.github.io/nines/docs/deployment/kubernetes/#install-with-helm).
- Verify `SHA256SUMS` and the source commit in `build.json`.
- Read the [release process](https://ishantanu.github.io/nines/docs/release/#tag-based-releases) before publishing tags.

## Documentation

Start with the [hosted documentation](https://ishantanu.github.io/nines/docs/).

- **Define:** [measurements](https://ishantanu.github.io/nines/docs/measurements/), [templates and SLI menus](https://ishantanu.github.io/nines/docs/slo-templates/), [critical user journeys](https://ishantanu.github.io/nines/docs/critical-user-journeys/).
- **Connect:** [Prometheus/Mimir and rule deployment](https://ishantanu.github.io/nines/docs/deployment/metrics-and-rules/), [Kubernetes operator](https://ishantanu.github.io/nines/docs/deployment/operator/).
- **Operate:** [measurement quality](https://ishantanu.github.io/nines/docs/measurement-quality/), [error-budget policies](https://ishantanu.github.io/nines/docs/error-budget-policy/), [service dependencies](https://ishantanu.github.io/nines/docs/service-dependencies/).
- **Change safely:** [SLO editing](https://ishantanu.github.io/nines/docs/slo-editing/), [retirement](https://ishantanu.github.io/nines/docs/slo-retirement/), [approval, audit and rollback](https://ishantanu.github.io/nines/docs/intent-governance/).
- **Use agents:** [CLI and skills](https://ishantanu.github.io/nines/docs/cli/), [model evaluations](https://ishantanu.github.io/nines/docs/intent-evaluations/), [AI workload SLOs](https://ishantanu.github.io/nines/docs/agent-slos/).
- **Contribute:** [contribution guide](CONTRIBUTING.md), [security reporting](SECURITY.md), [issues](https://github.com/ishantanu/nines/issues).

## Development

- Requires Go 1.27.4, Node 24, npm and Python 3.9 or later.
- Build the frontend before Go, which embeds the generated assets.

```sh
make ui
make build
make test
make check
make release-check
```

- The development UI proxies to `127.0.0.1:8189`; use that API address with `npm run dev --prefix web`.
- See [testing](https://ishantanu.github.io/nines/docs/testing/) for disposable PostgreSQL, identity and provider checks.
- The Go module is `github.com/ishantanu/nines`.

## Acknowledgements

- [OpenSLO](https://openslo.com/): the interoperability format used for bounded export and native Dash0 SLO publication.
- [Sloth](https://github.com/slok/sloth): SLOs as code and Prometheus rule generation.
- [Pyrra](https://github.com/pyrra-dev/pyrra): approachable SLO workflows and visualisation.
- *Site Reliability Engineering: How Google Runs Production Systems*, [first edition (2016)](https://sre.google/sre-book/table-of-contents/) and [second edition (2026)](https://sre.google/books/): SLO lifecycle, measurement and operational practices. Thank you to their editors and contributors.

## License

- [Apache-2.0](LICENSE).
- Third-party terms: [NOTICE](NOTICE) and [dependency notices](THIRD_PARTY_NOTICES.md).
