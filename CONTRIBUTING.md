# Contributing to Nines

The current priority is a dependable beta of the stable core. Fix correctness, first-run failures, unclear contracts and missing verification before adding providers, model features or orchestration layers. See [release scope](docs/public/release.md).

## Setup

Use Go 1.27.5 or later, Node 24, npm, Python 3.9 or later and Docker when running integration tests. Install frontend dependencies with `npm ci --prefix web`, then `make ui build`. Go embeds `internal/httpapi/web`; finish the UI build before compiling Go. CI fails if the committed build differs from the source. Dependabot groups minor and patch updates into one pull request per ecosystem each week (`.github/dependabot.yml`); major versions arrive separately. It cannot run the build, so the **Rebuild portal for Dependabot** workflow rebuilds it on Dependabot's web dependency PRs, commits only `internal/httpapi/web` as `github-actions[bot]`, and starts CI again. Review that commit like the dependency change; Dependabot no longer rebases a PR once the bot has committed to it, so comment `@dependabot recreate` to refresh one. Run `go run ./cmd/server -demo` for isolated synthetic data.

Docker builds use BuildKit cache mounts shared across the server, operator and Go fixtures. See [build cache and disk use](docs/public/deployment/docker-compose.md#build-cache-and-disk-use) for local retention settings; changing the Dockerfiles does not prune an existing builder.

## Lint tooling

Install the pinned development tools once. The virtual environment is local and ignored by Git:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
# Ensure $(go env GOPATH)/bin is on PATH.
python3 -m venv .venv-lint
. .venv-lint/bin/activate
python -m pip install -r requirements-lint.txt
make lint
```

`make lint-go` runs the standard golangci-lint checks plus Go/import formatting checks. `make lint-python` runs Ruff correctness/import checks and formatting checks. CI installs the same versions and runs both. Format Go with `golangci-lint fmt` and Python with `ruff format .`; neither lint target edits source. Error paths that affect CLI output, persisted data and test setup must be checked. Read-only stream teardown, post-commit rollback and writes to disconnected HTTP clients may deliberately discard errors when no recovery is possible.

The application server, CLI, client and MCP adapter are Go. Python is limited to source/archive/license tooling, local setup, verification and synthetic playground services. Those scripts use the standard library; Ruff is a development dependency. Native binaries and the final server container do not need a Python interpreter. The Docker build's notice-collection stage and the separate playground helper containers do use Python.

## Checks

Before committing, run `make verify` with `TEST_DATABASE_URL` pointing at a disposable database. It runs the checks of CI's lint, test and browser-journey jobs: `make lint` and `make check-api`, `make check-dependencies` (known vulnerabilities in Go and npm dependencies, and a reviewed license notice for every dependency the release images ship), the portal tests and build (and fails if the embedded build is not staged), the PostgreSQL test suite, `make check build release-check site` and the browser journeys. Provider, container, Helm, upgrade and fuzz suites stay separate; the targets below run them one at a time.

```sh
make ui
make lint
make check-api       # validates OpenAPI and documented route contracts
make test
make test-intent-context # isolated scope/context contracts; no keys or Docker
make test-intent-candidates # bounded discovery fixtures; no paid keys or model
make test-intent-evidence # current/history comparison fixtures; no paid keys or model
make test-intent-review-packet # frozen goal/evidence/diff summary and transport fixtures
make test-intent-activation # explicit runtime inspection fixtures; no paid keys
make test-providers   # synthetic provider/API/CLI/MCP contracts; no paid keys
make check
make test-integration  # requires TEST_DATABASE_URL for a disposable database
make test-e2e          # browser journeys: real server, Chromium, a database it creates and drops
make test-fuzz         # searches for inputs that break the parsers or API; FUZZTIME=30s per target
make test-collector    # owns disposable PostgreSQL; race contracts and synthetic load
make test-mimir       # starts/removes only its own loopback Mimir fixture
make test-victoriametrics # disposable backend, synthetic interval-count acceptance
make test-operator    # private Docker API/controller; never uses your kubecontext
make test-upgrade     # upgrades databases created by each published release; needs Docker and network
make release-check
```

### Coverage

CI measures suite-wide Go statement coverage (`-coverpkg=./...`: a line counts when any test runs it, so the HTTP and integration tests count for the code they exercise) of product code, leaving out the test harnesses under `integration/`, `examples/`, `internal/testauth` and `internal/testtelemetry`, with the PostgreSQL tests included. It measures the portal's line coverage with `npm run test:coverage --prefix web`. Both are held at 80%: CI fails when either falls below its floor in `scripts/ci/coverage.json`. Add tests with the change that needs them.

The portal's page tour (`web/src/app-tour.test.tsx`) renders every page and several journeys against recorded responses from the synthetic demo server, in `web/src/test-support/demo-api.json`. After an API change, refresh the recording as the test's header describes. `cmd/server`'s route tour starts the demo server and requires every GET route to answer without a server error. After each run on `main`, CI publishes the README's coverage and browser journey badges to the data-only `badges` branch.

### Browser journeys

`web/e2e` drives Chromium through the main user journeys against the real server, built from your tree, with a PostgreSQL database the harness (`integration/e2e`) creates from `TEST_DATABASE_URL` and drops afterwards. Credentials are generated per run. `web/e2e/layout.e2e.ts` checks every workspace page at a short desktop window and at phone width: nothing scrolls sideways, and every dialog a page opens scrolls with the mouse wheel to its end, fits the window and keeps its last button reachable. It finds dialogs by their triggers, so new pages and dialogs are covered by adding the page to its list. Inside a dialog, let the dialog body scroll; do not add `overflow` to elements within it. A change to something people do in the portal, such as signing in, managing users, budget burns or workflows, updates or adds a journey and passes `make test-e2e`; unit tests that render one component cannot see the page around it. CI runs the journeys in the official Playwright image, which carries Chromium and its system libraries, and uploads the HTML report of every run as the `browser-journeys-report` artifact, kept for seven days, with traces and screenshots of any failed journey. Unzip it and run `npx --prefix web playwright show-report <folder>` to browse it. When you upgrade `@playwright/test`, update that image's tag and digest in `.github/workflows/ci.yml` too.

### Changing the database schema

Each package that stores data in PostgreSQL declares a `Migrations` list (for example `internal/store` and `internal/identity`), applied through `internal/schema`. To change a schema, append a migration with the next ID; never edit or remove one that has shipped. `TestReleasedMigrationsAreUnchanged` compares every migration with `internal/schema/released.txt`; record a new migration with `RECORD_MIGRATIONS=1 go test ./internal/schema`. When a release is published, add it to the version list in `integration/upgrade/run.sh` so later builds keep upgrading it.

The CI Go job supplies a disposable PostgreSQL service and fails if PostgreSQL checks are skipped. The Mimir job uses a digest-pinned disposable image and exercises collection, rule destinations, query-output identity and independent alert lifecycle timing. Prometheus and Mimir also require real-backend intent-activation receipts: stored definitions/files alone cannot pass; current evaluation/output and collected SLI must be verified separately. The operator job uses an agentless disposable API, real upstream controller, shipped RBAC, actual Nines reconciliation/failover/cleanup and a packaged container smoke check. It does not schedule workload pods. Its runner requires kubectl, curl, base64 and shasum in addition to Docker/Go. Unit tests use local HTTP/identity fixtures; they do not need real provider credentials. Do not point integration tests at production data.

Format Go with `golangci-lint fmt`. Run frontend tests and `npm run build --prefix web` when changing the UI. Add regression tests for calculation, tenant/role boundaries, revision/digest checks and recovery behavior. Keep `nines.dev/v1alpha1` definitions shared between clients and the server. Treat missing data as unknown. Model output must not directly redefine a measurement, lower a target or choose a credential-bearing destination.

Use a least-privilege API key and an explicit tenant for connected CLI/MCP work. Never commit `.env`, API keys, private recordings, database exports or provider responses. Development screenshots and historical lab reports are not public release evidence. The [public source export](docs/public/release.md) uses an allowlist and a file/path scan.

## Pull requests

Describe user-visible changes in a changelog fragment, `changes/<name>.md`, not in `CHANGELOG.md`: see [`changes/README.md`](changes/README.md). Separate files mean pull requests never conflict over the changelog; the release folds them in.

CI runs once per pull request and again on `main` after merging. A pull request that changes only documentation (`docs/`, issue templates and Markdown at the repository root) runs lint, unit and contract tests and skips the integration jobs that start backends, clusters and browsers; `scripts/ci/changes.py` decides, and every other change runs everything.

Describe the user-visible problem, resulting behavior and verification. Keep changes scoped. Call out changes to calculation semantics, YAML fields, role checks or provider routing. A release candidate requires a green clean-checkout CI run; a local passing report alone is not a release.

## Reports

Use the bug template for reproducible failures with version information and redacted configuration. Follow [SECURITY.md](SECURITY.md) for vulnerabilities. GitHub repository protections and private reporting must be configured by the maintainer before public publication.
