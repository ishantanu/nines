# Prometheus playground

- Open the portal at `http://127.0.0.1:18080` or `http://localhost:18080` (or the configured playground port). Both support username/password login and authenticated actions.
- Playground authentication explicitly enables `allowLoopbackAliases: true`. It accepts only HTTP requests whose Origin matches the request host, using `localhost` or `127.0.0.1` on the configured public port. Other hosts, ports and schemes remain rejected; CSRF tokens are still required.
- Cookies remain host-only: signing in on one hostname does not sign you in on the other. Refresh the page after rebuilding/restarting to obtain current login state. Production authentication retains exact public-origin checks by default, and SSO callbacks continue to use the configured public URL.

## One local command

```sh
./playground up                         # Prometheus; creates private .env if absent
./playground up --mimir --jev           # Add Mimir and Jev (key configured privately)
./playground up --ai --topology         # Add synthetic AI and service dependencies
./playground verify                     # Verify the selected setup
./playground logs                       # Follow startup/server logs
./playground status
./playground down                       # Preserve all volumes
```

- Requires Docker Compose v2 and Python 3 only for first-run credential generation. Setting `POSTGRES_PASSWORD` privately skips generation. Existing `.env` files are never overwritten.
- One file, `compose.playground.yaml`, defines the stack. `mimir`, `ai` and `topology` are optional profiles. Use the launcher to coordinate profiles with source configuration; `--profile mimir` alone cannot switch tenant files or remote-write settings.
- Selections are saved in the ignored, private `.nines-playground.conf`; no keys are stored there. Flags add to saved choices. Use `--prometheus`, `--no-jev`, `--no-ai`, `--no-topology` and `--no-providers` to turn features off.
- For existing hosted trial SLOs, select their complete private tenant file once: `./playground up --mimir --jev --providers /private/path/tenants.yaml`. The path is remembered. Restore that file after a reboot if stored under a temporary directory. The file owns tenant/model routing; regenerate it before changing the backend or Jev configuration. Removing a still-referenced connection can prevent startup.
- If startup fails after selecting a custom tenant file, restore local demo routing with `./playground up --mimir --jev --no-providers`. This preserves database and metrics volumes; the launcher prints the selected configuration before starting containers. Do not use `examples/tenants.yaml` unchanged: it contains production placeholders, not playground connections.
- Ordinary playground startup never seeds hosted Datadog/New Relic telemetry. The separate `compose.provider-trial.yaml` fixture requires explicit trial commands.
- The previous overlay files remain for compatibility; new local instructions use the single-file launcher. Do not mix the two workflows. Persistent deployment remains in `compose.yaml`.

This synthetic local stack demonstrates the complete measurement and rule flow with Prometheus.

- It needs Docker Compose v2 and a `POSTGRES_PASSWORD` supplied through your shell or a private `.env`.
- No host Go, Node, PostgreSQL or existing metrics backend is needed.
- The first run builds Nines from this checkout and downloads container images. Mimir is available through an [optional profile](#optional-mimir-profile).

## Credentials and first startup

| Credential        | Value or source                                                         |
| ----------------- | ----------------------------------------------------------------------- |
| Web username      | `admin`                                                                 |
| Web password      | `admin`; override with `NINES_PLAYGROUND_PASSWORD` before first startup |
| Database password | Required `POSTGRES_PASSWORD` in `.env` or the shell; no default         |
| API token         | `nines-local-playground-owner-token` for this synthetic playground only |

- The loopback playground explicitly enables the `admin` / `admin` bootstrap account.
  - Ordinary accounts and persistent deployments still require 12–72-byte passwords.
  - The web password, database password and API token are separate. `NINES_BOOTSTRAP_PASSWORD` in the shared `.env` belongs to the separate persistent `compose.yaml` deployment; the playground uses `NINES_PLAYGROUND_PASSWORD`.
- For a fresh checkout, `python3 scripts/setup-local.py --playground` generates a private `.env` with a random database password.
  - This optional setup command needs Python 3.9 or later.
  - Alternatively, supply your own URL-safe `POSTGRES_PASSWORD` through the environment or `.env`.
  - Keep the value for future restarts; do not regenerate it on every invocation.
  - Existing `.env` files are never overwritten by setup.

From the repository root:

```sh
# Fresh checkout only; skip if .env or POSTGRES_PASSWORD is already configured.
python3 scripts/setup-local.py --playground
./playground up
./playground logs
```

- The setup service waits for Nines, creates `checkout-success` in the **Playground Prometheus** workspace and exits. Re-running it preserves existing definitions. A setup failure is visible in its exit code and logs; container startup alone does not prove the flow works.

| Component                             | Address                                   |
| ------------------------------------- | ----------------------------------------- |
| Nines                                 | [localhost:18080](http://127.0.0.1:18080) |
| Prometheus                            | [localhost:19090](http://127.0.0.1:19090) |
| Synthetic metrics and failure control | `http://127.0.0.1:19092`                  |

- Sign in with username `admin` and password `admin`.
  - Set `NINES_PLAYGROUND_PASSWORD` before the first startup to choose another bootstrap password.
  - The password is hashed and persisted; changing the bootstrap environment variable later does not reset it.
  - API-token access remains available with token `nines-local-playground-owner-token`.
  - The default web password and API token are deliberately public and for this loopback-only synthetic stack; the database password is supplied privately.
  - Do not use this configuration for shared or production deployments. All published ports bind to loopback.
  - Existing services on 8080 and 9090 are not used.
  - Override ports with `NINES_PLAYGROUND_PORT`, `NINES_PLAYGROUND_PROMETHEUS_PORT` and `NINES_PLAYGROUND_SAMPLE_PORT` if needed.
- For agent, LLM and inference examples, enable the optional [AI workload playground](ai-playground.md). It uses the same Prometheus/Mimir flow with synthetic outcome counters, evaluation coverage and exact latency histograms.

## Follow the four states

1. Open **SLOs**, then **Checkout success** in **Playground Prometheus**. **SLO saved** confirms the stored definition. **Measurements collected** confirms recent provider intervals for that revision; expect a brief initial wait for scrapes and the collector.
2. **Automatic rule deployment** initially reads **Pending**, then **Applying**. The playground enables `rules.autoDeploy: true`; the reconciler deploys recording and alert rules after the SLO is saved. Metrics still require provider evaluation and source data.
3. Open the SLO's **Rules** tab to inspect the generated group and destination. A separate apply is not required in the playground. **Apply reviewed rules** remains an owner retry/override. Nines writes the owned file to a shared volume and requests its configured Prometheus to reload using the native `rules.reload: true` setting. Configuration, activation and runtime evaluation have separate results. Production deployments can explicitly enable the same trusted reload path, arrange their own reload, or use the Kubernetes operator.
4. The Integration status panel refreshes every 15 seconds, or use **Check status**. **Rule configuration** reports whether the destination matches the current definition. **Rules evaluating** requires the expected loaded group and recent successful evaluations of every rule. Failed, stale, missing, changed and unavailable evidence stay distinct.

- Prometheus scrapes the synthetic checkout service every two seconds and evaluates its own Nines recording and alert rules. The sample uses ten-second counter increases; several scrapes per interval avoid sparse-input gaps. Other jobs retain the five-second default cadence.
  - The default stack has no remote-write destination, Mimir container or Mimir workspace.
  - No telemetry or model account is required.
- The example has a 10-minute SLO window, 10-second measurement intervals and 60/120-second critical and 120/300-second warning burn windows. They are intentionally short for testing.
  - Recording-rule history starts when rules are activated; Nines collection does not backfill external recordings. Full SLO coverage takes ten minutes.
  - External evaluator health does not establish traffic coverage or notification delivery.
  - This stack tests alert state, and does not include Alertmanager or notification receivers.

## Query the results

In Prometheus, inspect [Rules](http://127.0.0.1:19090/rules) and query:

```promql
nines:slo_target:ratio{nines_tenant="prometheus",nines_slo="checkout-success"}
nines:sli:ratio{nines_tenant="prometheus",nines_slo="checkout-success",window="60s"}
nines:slo_burn_rate:ratio{nines_tenant="prometheus",nines_slo="checkout-success",window="60s"}
nines:slo_coverage:ratio{nines_tenant="prometheus",nines_slo="checkout-success",window="60s"}
```

For a host CLI built with `make cli`:

```sh
export NINES_URL=http://127.0.0.1:18080
export NINES_API_KEY=nines-local-playground-owner-token
bin/nines integration checkout-success --tenant prometheus --agent
```

- The equivalent authenticated endpoint is `GET /api/slos/checkout-success/integration`, with `X-Nines-Tenant` selecting the authorized workspace. It performs read-only provider checks; it does not write rules or reload a provider.

## Exercise burn alerts and recovery

- This command verifies that saving the sample SLO automatically deploys its rules without calling rule apply, waits for collection/evaluation/recorded series, checks local user CRUD, session revocation, RBAC and encrypted source management, injects 10% synthetic failures, checks critical and warning alert policies in Nines and Prometheus, restores successful traffic and checks recovery. It exits nonzero on timeout or failed assertions. Allow several minutes:

```sh
./playground verify
```

The verifier restores successful traffic in a `finally` block after alert testing. If interrupted or killed, reset it explicitly. To control failures manually:

```sh
curl -fsS -X POST 'http://127.0.0.1:19092/failure?percent=10'
# Allow the burn windows and pending duration to fill, then inspect Rules/Alerts.
curl -fsS -X POST 'http://127.0.0.1:19092/failure?percent=0'
```

- The sample service increments synthetic counters; it is not an actual checkout application or load test. Nines' own HTTP/runtime telemetry remains a separate optional OTLP integration, not the SLO recording rules demonstrated here.

## Workflows, webhooks and a review model

The playground turns on [workflows](../workflows-as-code.md) with a receiver for their signed events:

- A `notify` step sends a signed `workflow.notify` event to `webhook-receiver`, which shares the Nines container's network so the endpoint is loopback. It checks the signature and timestamp, as a real receiver should, and prints each event:

  ```sh
  docker compose -f compose.playground.yaml logs -f webhook-receiver
  ```

- No review model is configured, so team skills, model reviews and the behaviour tier of skill evals say so and fail plainly. Built-in `evidence-check` runs without one.
- To try a model, opt in with playground-only names in `.env`; a provider key already in your shell, such as `OPENAI_API_KEY`, is never used. For a local Ollama:

  ```sh
  NINES_PLAYGROUND_MODEL_PROVIDER=ollama
  NINES_PLAYGROUND_MODEL=llama3.2
  NINES_PLAYGROUND_MODEL_ENDPOINT=http://host.docker.internal:11434/v1/chat/completions
  ```

  For a hosted provider, also set `NINES_PLAYGROUND_MODEL_API_KEY`. Its reviews send captured playground evidence to that provider and cost money.

## Optional Mimir profile

Use this configuration to test remote-write ingestion, tenant headers and Mimir ruler destinations alongside Prometheus. Use the launcher to select Mimir; it configures the Compose profile, tenant files, authentication memberships and Prometheus remote write together:

```sh
./playground up --mimir

./playground verify
```

- The Mimir selection adds a **Playground Mimir** workspace and owner membership, enables Prometheus remote write to Mimir, and tells setup/verification to exercise both backends.
  - Prometheus sends only source metrics; its Nines recording rules are excluded so Mimir evaluates its own group.
  - Each workspace has its own PostgreSQL schema.
  - Select **Playground Mimir** to inspect its automatically deployed rules in ruler namespace `playground`, pinned to organization `playground`.

Mimir listens on `http://127.0.0.1:19009`; override that port with `NINES_PLAYGROUND_MIMIR_PORT` if needed. Query it with the organization header:

```sh
curl -fsSG http://127.0.0.1:19009/prometheus/api/v1/query \
  -H 'X-Scope-OrgID: playground' \
  --data-urlencode 'query=nines:sli:ratio{nines_tenant="mimir",window="60s"}'

bin/nines integration checkout-success --tenant mimir --agent
```

The launcher remembers the backend and optional features for logs, verification and shutdown. To return to Prometheus-only mode, stop the optional configuration first, then start the base configuration:

```sh
# Preserve the database, rules and both backends' history:
./playground down

./playground up --prometheus --no-jev --no-providers
```

- This also applies to playgrounds started before Prometheus became the default.
  - Mimir data remains in its volume and reappears when the optional configuration is enabled again.
  - Its workspace is absent from the base configuration.
  - To remove all synthetic data from both modes, use the optional shutdown command with `down -v` instead.
- The dual-backend verifier checks independent critical/warning alert firing and recovery in Nines and both evaluators.
  - Mimir has a default one-minute ruler evaluation delay; this stack retains that behavior.
  - Allow for provider delay when choosing windows and interpreting alert timestamps. See the [Mimir ruler delay configuration](https://grafana.com/docs/mimir/latest/configure/configuration-parameters/).

## Database password changes

- PostgreSQL initializes its database-role password only on an empty data volume.
  - Changing `POSTGRES_PASSWORD` in `.env` alone does not rotate a retained database password.
  - Rotate the database role with an authenticated PostgreSQL administration session, then update `.env` and recreate the database/server containers.
  - Keep the existing value until the rotation is complete.
  - Do not delete a volume to change a password when you need its data.
  - The same rule applies to a playground created before database passwords became mandatory environment configuration.

## Stop and reset

For the default Prometheus-only stack:

```sh
# Stop while keeping playground data and deployed rules:
./playground down
# Delete only this configuration's synthetic database, Prometheus data and rules:
docker compose -p nines-playground -f compose.playground.yaml down -v
```

- Use the same project name for every command.
  - Do not use global container or volume cleanup commands.
  - Rebuild after source changes with `up --build -d --remove-orphans`; the database and backend history remain until explicitly removed.
  - Builds reuse shared Go/npm caches. See [build cache and disk use](docker-compose.md#build-cache-and-disk-use) for an optional retention target and cache-only cleanup.
  - If the optional profile was enabled, use its shutdown command above so Mimir is stopped too.

## Users and telemetry connections

- Open **Access control → Users** to create local accounts, edit their profiles/passwords, change tenant roles and remove tenant access.
  - Members, teams, external SSO mappings, service accounts and audit records remain separate tabs.
  - Shared local identity changes require ownership of every tenant the user can access.
  - Removing membership preserves other tenants; upstream SSO grants must be revoked at their configured source.
  - Password resets revoke browser and CLI sessions.
- Open **Telemetry connections → Add telemetry connection** to create a managed connection.
  - The default stack approves only host `prometheus`; use `http://prometheus:9090` rather than host loopback.
  - The optional profile also approves `mimir`, with organization `playground` authorized only in its Mimir workspace. Existing YAML-configured connections remain read-only.
  - Managed credentials are write-only API inputs and encrypted in PostgreSQL with a public, synthetic playground key.
  - Production needs a private key backed up separately with its database.
  - Referenced connection identities cannot be edited or deleted; create another connection and review the dependent definitions.
- Use the Alert policy selector on the SLO Performance tab to chart each policy's burn windows.
- The Time range selector reads retained Nines observations: at least 24 hours, or twice the SLO window for longer objectives. The one-minute AI examples and ten-minute checkout example both support minute/hour ranges up to one day. Previously pruned observations remain missing; collection fills new history without changing objective windows. See [measurement charts](../measurements.md#chart-time-range).
  - The SLO detail lists independent policy states; Rules lists severity labels for notification routing.
  - The sample uses critical `fast-burn` at 6× and warning `sustained-burn` at 2×.
  - The critical policy uses 60s/120s windows and the warning policy uses 120s/300s.
  - These accelerated windows allow for ingestion delay but are for synthetic testing, not production defaults.
- On narrow screens, the navigation dropdown includes Telemetry connections and Access control.
  - Existing playground volumes preserve prior SLO definitions.
  - To try the sample policies against an existing stack, review and apply `deploy/playground/sample.slo.yaml` through the YAML editor; startup does not overwrite user definitions.
- When updating an existing playground that used the earlier `rule-reloader` service, review obsolete containers before removing them. The launcher preserves existing data and does not remove orphans automatically.
  - This removes its obsolete watcher; native reviewed apply now requests reload directly.
  - Do not run two reload owners for the same directory.

## Optional Jev advice

- Jev adds category and definition-clarity advice during intent preparation.
  - It is separate from the synthetic AI workload and from a generative drafting/tool-calling model.
  - Ordinary Prometheus and Mimir playgrounds need no model key.
- Export `JEV_API_KEY` privately in the shell running Compose, or supply it in your ignored `.env`. Never put the value in tenant YAML, a conversation, screenshots or a committed file. With the key already exported, use:

```sh
# Prometheus plus optional Jev advice:
./playground up --jev

# Prometheus and Mimir plus optional Jev advice:
./playground up --mimir --jev
```

- The launcher remembers these choices. `./playground up`, `verify`, `logs`, `status` and `down` reuse them without repeating flags.
- A Jev key alone enables no calls. The selected tenant file controls advice, and each guided run still requires consent. Existing accounts and volumes are preserved.
- Sign in with **admin / admin**, select the intended tenant, and open **Create from a goal**.
  - Save a conversation with a typed goal, expand **Run options**, keep **Guided preparation**, select the separate TypeSafe/Jev consent checkbox, then choose **Prepare proposal**.
  - Expand the latest **Guided run → System One advice → Assessment receipt** to inspect the model, judgments and token usage.
  - A typed goal permits this path without a generative model.
  - These are definition-clarity probabilities, not SLI measurements. Preparation writes no SLOs or rules.
- If an existing tenant policy paused Jev, open **Administration → Tenants → Jev policy**, enable requests and save a reason.
  - Daily tenant limits and run consent remain independent.
  - New policies default to enabled with a 1,000-request UTC-day limit only after a server route is explicitly configured; inspect the policy rather than assuming a previously paused tenant was reset.
  - An unavailable/paused assessment remains visible while normal preparation continues.
- To stop including Jev, use `./playground up --no-jev`. If using a custom provider file, regenerate it without Jev before restarting.
  - The launcher selects the ordinary tenant file; a key alone does not enable Jev.
  - Recorded conversations and audit receipts remain in PostgreSQL.
  - See [System One advice](../system-one.md) for the exact outbound fields, CLI/MCP requests and provider-failure behavior.

## An SLO says “No SLI data”

- The seeded checkout SLO reads `playground_requests_total`.
  - The generic API-availability template uses `http_requests_total`, which the playground application does not export.
  - A healthy query connection cannot supply a metric that does not exist.
- Open the SLO's **Source measurements**, browse metric names and inspect the `code` labels.
  - Review and edit its measurement to use the intended fixture if that is the service you want to measure. **Read latest measurements** refreshes the saved selectors immediately; a successful empty result is reported explicitly.
  - Normal background collection continues every 15 seconds.
  - See [reading source measurements](../measurements.md#read-measurements-from-a-telemetry-connection) for CLI/API examples and access requirements.
