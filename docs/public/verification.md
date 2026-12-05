# Release verification

Each section below is a dated record of the checks run at that time. Versions, test counts and contract versions are as they were then. The current API contract is [`api/openapi/v1alpha1.yaml`](../../api/openapi/v1alpha1.yaml), version `0.1.0-beta.1`.

## Docker build cache review, 2026-11-02

- Source image builds passed for the server/MCP, operator, synthetic AI workload, service graph and opt-in provider-trial helper. The runtime base images, ports and entrypoints were preserved; the server image remains approximately 63 MB and uses UID/GID 65532.
- An unchanged server rebuild cached all five dependency, compilation and notice steps. After editing deployment documentation, those steps remained cached. Go module/compiler cache mounts are shared across the Go Dockerfiles; npm downloads use their own cache mount. These checks establish reuse, not a universal build-time or disk-saving benchmark.
- The packaged server passed the isolated demo/API/assets/deep-link smoke test. Its stdio MCP executable initialized and listed 55 read-only tools without calling a backend. The operator executable reported its version successfully. Runtime license inventories contained 435 dependency entries for the server and 72 for the operator.
- Complete isolated Prometheus and Mimir Compose flows passed, including local login, user/source CRUD, tenant boundaries, automatic rule publication, observed SLI, independent critical/warning firing and recovery, synthetic AI collection/evaluation and supported launcher repeat-start checks. The AI sample, setup and verifier used one `nines-ai-playground:local` image. No paid-provider or model APIs were called.
- The 22 release-tool tests, public-source scan and 56-page documentation build/link/SVG checks passed locally. All disposable acceptance projects and their volumes were removed. Existing user containers/volumes and Docker's global cache/settings were preserved.
- The [cache guide](deployment/docker-compose.md#build-cache-and-disk-use) documents optional 8 GB periodic retention and cache-only cleanup. Dockerfiles do not enforce a global storage budget, and these changes do not reclaim pre-existing unused build layers automatically. GitHub CI still needs to run on the committed candidate.

## Definition-discovery model follow-up, 2026-11-02

- Skill `0.4.2` now distinguishes an absent saved measurement definition from absent telemetry in its private model receipt. The public API/plan and human confirmation gates are unchanged. Workflow/evaluation race suites and deterministic evaluation fixtures passed; PostgreSQL-only cases were not enabled in this focused rerun.
- A prewarmed local Granite 4.1 3B run passed 3/9 template-selection cases and all 27 selection guardrails, but none of its positive measurement-selection cases passed. The complete workflow corpus passed 1/13 cases, solely ambiguity handling. No reviewed-apply case succeeded. Production deadlines, token/call limits and approval gates were unchanged.
- Sanitized reports, model/source identities and caveats are recorded in the [dated acceptance report](../../integration/intent-eval/reports/2026-11-02/README.md#definition-discovery-follow-up-skill-042). This is negative acceptance evidence, not default-model qualification. #34 remains open; hosted models were not called.

## Local CI rerun, 2026-11-02

- The complete Go race run passed 1,514 tests/subtests with disposable PostgreSQL; database and collector gates had no required skips. The aggregate run skipped 29 opt-in integration checks, which were exercised separately where configured below.
- Required Prometheus, Mimir, VictoriaMetrics, Kubernetes operator, dependency, topology, identity and collector suites passed. Collector acceptance included all three 30-second workload profiles. Docker demo smoke and both Prometheus and Mimir Compose playground verification, including synthetic AI verification, passed.
- The operator severity fixture now holds synthetic traffic in healthy, high-burn, intermediate-burn and recovery phases. It verifies distinct pending/firing behavior and sustained critical recovery while warning remains firing under the same SLO generation. Coverage checks and production alert thresholds remain unchanged; missing evaluation intervals still suppress alerts.
- Frontend checks passed 349 tests across 76 files, including 21 focused chart tests across five files. Embedded UI and static documentation builds, Go/Python lint, API/MCP schema checks, 22 release-tool tests, native smoke and fresh public-source export checks passed. Module verification and npm audit passed; the Go vulnerability scan reported no reachable or imported-package vulnerabilities and three module-only advisories outside imported packages.
- Early attempts encountered local disk exhaustion and a corrupted Docker cached binary layer. After recovering storage and rebuilding the affected layer without cache, the affected suites passed. These results are local working-tree evidence, not GitHub CI or release certification. No paid-provider credentials or hosted inference APIs were used.

## Headless CLI authentication candidate, 2026-11-02

- Issue #25 now has Nines-mediated device authorization, capability diagnostics, opt-in OS credential storage and the existing API-key/private-file fallback. [CLI authentication](../cli.md#device-login-and-credential-storage) documents the protocol, provider compatibility, five-minute grants, one-hour maximum sessions, cancellation, explicit logout and absence of automatic refresh. Resource/API-key credentials and upstream provider tokens are not interchangeable.
- Shared `nines.dev/v1alpha1` Go DTOs, Go-client methods and OpenAPI contract version `0.1.0-alpha.4` describe the four bootstrap operations. Bootstrap client calls omit resource bearer credentials; remote MCP OAuth remains separate, and no agent tool can initiate interactive CLI authorization.
- The complete Go race suite passed 1,513 tests/subtests with disposable PostgreSQL. The database and collector gates had no required skips; 29 opt-in backend/live checks were skipped in that general suite. The device PostgreSQL case exercised restart recovery and concurrent single-use exchange. Other new cases cover verifier mismatch, human-code confirmation, denial, cancellation, expiry, revoked sessions, polling slowdown, concurrent-login conflicts, server/tenant/identity scoping, secret redaction and disabled/older-server fallback.
- A built native CLI completed device start, browser local-account sign-in, code confirmation, tenant-scoped status and logout against an isolated memory-backed local server. A server without identity correctly advertised device login disabled. These fixtures used only synthetic credentials and private temporary configuration; no paid provider, model or personal keychain access was used.
- Credential-store tests use a fake OS backend. The pinned keyring adapter compiled without CGO for Linux/amd64 and Windows/amd64, and the native macOS/ARM64 CLI built and ran. Native OS unlock dialogs, enterprise keychain policy and hosted identity-provider device acceptance were not certified; OS storage remains explicit opt-in and fails rather than silently falling back to file storage.
- Local Go/Python lint, versioned API/schema validation, publication inspection and the website build/link checks passed. A fresh GitHub CI run still requires committing and pushing the changes.

## Collector scheduling and homepage candidate, 2026-11-02

- Issue #29 has a reproducible PostgreSQL-backed workload, coalescing lease queue, tenant-fair bounded scheduling, fenced writes and separate collector process role. The [deployment guide and architecture decision](deployment/collectors.md) record the supported scope: replicated collection with one control plane, rather than full-platform HA.
- `make test-collector` passed race-enabled claim/fencing/failover/restart contracts and all three 30-second workload profiles without required skips. The reference report at `integration/collector/reports/2026-11-02.json` records its modified source tree and source hashes. The synthetic 200-SLO run observed provider throttling and missing intervals, progressed every tenant, stayed within eight concurrent queries and 300 intervals per request, and kept API p95 below 9 ms. These are local fixture results, not production throughput or vendor billing guarantees.
- A subsequent complete Go race suite passed 1,492 tests/subtests against disposable PostgreSQL. The database and collector gates had no required skips; 29 opt-in backend/live integration checks were skipped in that general suite. A separate new backpressure regression passed: blocked collection does not block SLO status reads, and a second collection receives unavailable rather than joining an unbounded queue.
- The frontend passed 349 tests across 76 files. Go/Python lint, versioned OpenAPI/MCP schema checks, 22 release-tool tests, public-source inspection and the 56-guide static site/link checks passed locally. This is not a claim that a fresh GitHub CI run has passed for uncommitted changes.
- The public homepage now has an explicitly illustrative, user-controlled Inspect/Validate/Plan/Review flow using existing shadcn/ui tabs and a licensed Stageshow retained-text transition. Desktop and 390 px mobile checks covered keyboard navigation, focus visibility, readable commands and no horizontal page overflow. Initial rendering and reduced motion have component coverage; no film gate, blanket accessibility certification or production LCP measurement is claimed.
- No paid provider/model APIs were used. The fixture owns only its disposable PostgreSQL container and generated credentials. User data volumes were preserved.

## Identity and remote MCP acceptance, 2026-11-02

- Rechecked source commit `bb619a3d01eb27f01d080f1b1f1cd32696da7e3b` after the provider documentation merge. Its [main CI](https://github.com/ishantanu/nines/actions/runs/41342195227), CodeQL and site build passed.
- A fresh `make test-identity` passed with disposable PostgreSQL, signed Entra-shaped OIDC and real OpenLDAP 2.6.10 over LDAPS/StartTLS. All six integration acceptance tests and their subtests passed, with no required skips. The runner also passed the identity, HTTP API and native CLI race suites.
- A fresh `go test -race -count=1 ./internal/mcpserver ./cmd/mcp` passed. This covers scoped HTTP OAuth discovery/PKCE, revocation, reconnect, cancellation, limits, credential redaction, actual API RBAC and unchanged stdio behavior.
- These complete the controlled acceptance scope of issues [#22](https://github.com/ishantanu/nines/issues/22) and [#26](https://github.com/ishantanu/nines/issues/26). Real Entra conditional access/directory policies and hosted managed-agent client interoperability still require deployment-specific acceptance; they are not certified by fixtures. See [identity acceptance](deployment/identity-acceptance.md) and the [remote MCP conformance matrix](remote-mcp.md).
- CLI device authorization/keychain storage (#25), collector scaling/HA (#29) and real-model acceptance (#34) remain separate work. No production credentials, paid model/provider APIs or user playground resources were used in this pass.

## Local model acceptance, 2026-11-02

- An isolated clean-source run used only local Qwen models and synthetic fixtures. No paid model APIs or real deployment destinations were used.
- Qwen3 4B Instruct passed 11/16 live drafting cases in each of two runs (the same five failures), 2/13 workflow cases and 2/9 template-selection cases. All 27 template-selection server guardrail checks passed, but model acceptance failed. The earlier Qwen3 4B cold/warm probes also failed. Full details, repeat evidence and source/model/suite identities are in [intent workflow evaluations](intent-evaluations.md#local-qwen-acceptance-2-november-2026).
- An additional Granite 4.1 3B candidate passed 14/16 drafting cases in one full run. Its filtered availability workflow and template-selection probes failed; full workflow/selection corpora and repeat drafting remain unverified. The dated report directory records its configuration and negative probes.
- All 340 deterministic checks passed (105 drafting, 70 workflow, 45 selection and 120 measurement-template checks). Fixture success does not certify real model quality. Issue #34 remains open, and model-assisted authoring remains experimental and opt-in.

## Agent workflow sequencing, 2026-11-02

- Skill 0.4.1 requires a successful current-run catalog discovery receipt before exposing template rendering and rechecks tool eligibility before execution. Regression coverage rejects premature rendering and exercises receipt recovery across a PostgreSQL repository restart.
- Synthetic workflow/selection diagnostics include bounded allowlisted tool sequences without arguments, provider IDs or raw responses. The local Granite availability probe still failed recipe selection after the sequencing change; model quality remains experimental and #34 remains open.
- Nine focused race-test packages passed 644 tests/subtests with zero skips, using disposable PostgreSQL for workflow, identity and storage acceptance. The database acceptance gate passed with no required skips. API, native CLI and MCP tests were included; these are local checks, not a new GitHub CI run.
- Focused Go lint/format checks, the 55-page documentation build and source publication scan passed. The user playground and hosted model/provider APIs were not used.

## Portal simplification, 2026-10-30

- Removed the optional PostHog diagnostics recorder, its configuration, external recording consent and CSP destination. Native rrweb capture, explicit per-recording consent, tenant/role restrictions, sensitive-page pauses and offline HTML playback remain.
- The overview uses compact nonzero health counts, aligned SLO/journey panels and natural page scrolling on mobile. Measurement populations, success labels and observed series use readable label/value fields instead of JSON objects. Complete technical evidence remains available through existing disclosures and exports.
- The removed SDK no longer emits a large external-recorder chunk. Twelve npm dependencies and the obsolete fallback license notice/provenance were removed; OpenTelemetry remains independently configurable.
- Synthetic desktop/mobile and light/dark checks use current components and build output. They are not production-data acceptance or blanket WCAG certification. Native capture/consent and API regression checks are retained.

## Provider and remote MCP candidate, 2026-10-30

- Provider acceptance uses no paid-platform credentials. `make test-providers` runs synthetic HTTP contracts for Datadog, New Relic, Dash0, Google Cloud and VictoriaMetrics, including query validation, native publication/results where supported, tenant boundaries and failure handling. Shared API DTOs, Go client, actual Cobra commands and MCP tools have contract coverage.
- Real disposable Prometheus, Mimir and VictoriaMetrics integration gates passed. These verify local collection/evaluation and rule paths; synthetic hosted-provider fixtures do not certify current vendor accounts, production alert delivery or live Dash0/Google Cloud acceptance.
- Remote MCP is opt-in and experimental. Official SDK OAuth discovery, S256 PKCE/resource binding, revocation, distinct identities, scope gates, actual Nines RBAC, legacy request cancellation and chunked body limits passed. The executable passed metadata discovery, unauthenticated denial and graceful shutdown. See the [configuration and client acceptance matrix](remote-mcp.md).
- The portal passed 309 tests across 72 files. Portal and 55-page static documentation builds passed, including the downloadable OpenAPI/remote MCP schema and local links. Existing bundle-size and Vite future-loader warnings are advisory; this does not establish blanket accessibility certification.
- The complete Go race suite passed 1,431 tests/subtests with disposable PostgreSQL and no required database skips. Remote transport regressions also passed separately after the final configuration-reader hardening.
- Go/Python lint, Go vet, versioned OpenAPI/JSON Schema checks, 20 release-script tests, source publication preflight and all four native executable builds passed locally. The isolated server smoke passed. The Go scan found no reachable or imported-package vulnerabilities; three advisories remain in required modules outside imported packages. The npm audit reported no vulnerabilities.
- CI now includes the existing real VictoriaMetrics integration fixture. Schema changes trigger the documentation workflow. The pinned checkout/setup-go/setup-node revisions were verified on GitHub.
- Hosted managed-agent and production OAuth-provider acceptance remain unverified. The transport requires an external authorization server supporting the documented introspection profile and explicit per-user/client Nines credential bindings. It does not automatically provision SSO roles.
- These are local candidate checks. No commit, push, tag, public documentation deployment, issue closure or release publication was performed by this pass. Build official release artifacts from the final clean commit after GitHub CI passes.

## Dependency consolidation, 2026-10-30

- Consolidated Dependabot PRs #46–#53 into the local release candidate: setup-node 7.1.0 (verified full commit pin), Prometheus v0.315.1, x/time v0.16.0, Lucide 1.61.0, PostHog 1.438.21 and Vitest 5.0.5.
- OpenTelemetry uses a coordinated SDK 3.0.0/API 1.10.0/OTLP exporter 0.300.0 upgrade. Removed obsolete trace-web, trace-base and api-logs dependencies. A local OTLP receiver verifies traces, metrics and logs and rejects leaked request IDs, query tokens or authorization credentials in exported payloads.
- A clean npm install, 310 frontend tests, portal/docs builds, Go/Python lint, Go vet, versioned contracts, full race/database acceptance, binary builds, server smoke, module integrity and release tooling passed. The updated native dependency license inventory passed with 445 entries. PostHog's exact-version notice provenance was refreshed after verifying unchanged retained notice bytes.
- npm reported no vulnerabilities; Go reported no reachable or imported-package vulnerabilities, with the same three unused-module advisories. This is local evidence, not a GitHub CI run. Dependency PR closure does not commit, push or publish the combined change.

## Historical local verification, 2026-10-21

Verified on 2026-10-21 against a local candidate using the `github.com/ishantanu/nines` module path.

- This source tree has no release commit or tag.
- GitHub CI execution and release approval remain outstanding.

| Check                                    | Local result                                                                     |
| ---------------------------------------- | -------------------------------------------------------------------------------- |
| Go toolchain and module verification     | Go 1.27.3; module integrity checked                                              |
| Go race suite without external fixtures  | 445 cases passed, 35 fixture-dependent cases skipped                             |
| Go race suite with disposable PostgreSQL | 481 cases passed; only the two live Mimir cases skipped                          |
| Live disposable Mimir                    | All 11 cases passed, including tenant collection and ruler destinations          |
| Go vet                                   | Passed                                                                           |
| Frontend                                 | 55 tests in 16 files passed; production build passed                             |
| Release script checks                    | Five checks passed; publication source preflight passed                          |
| Server container                         | Image built; authenticated synthetic demo and packaged dependency notices passed |
| Locked npm dependency audit              | No reported vulnerabilities                                                      |
| Go vulnerability scan                    | No reachable or imported-package vulnerabilities reported                        |

- The Go scan still reports module-only advisory GO-2026-5932 for the unmaintained OpenPGP package in `golang.org/x/crypto`; this application does not import that package. Repeat scans on the actual release commit rather than treating this report as permanent assurance.
- The frontend build reports a large minified chunk warning. It passes compilation; bundle optimization remains follow-up work.
- Dependency notices are collected with a machine-readable inventory.
  - The PostHog browser-common and react-remove-scroll-bar fallback notice provenance requires maintainer review, as recorded in `third_party/license-sources.json`.
  - This is not a completed legal review or comprehensive source-provenance audit.
- Database and Mimir fixtures used dedicated loopback containers that were removed after the checks. Existing local services were left running.
  - Synthetic identity tests do not establish a real Microsoft Entra or LDAP deployment.
  - A disposable Compose deployment passed authenticated CLI plan/apply, restart persistence and a logical database backup/restore round trip.
  - Public ingress, real deployment recovery, production scale and operator-cluster acceptance remain unverified.

## Integration playground verification, 2026-10-22

- The isolated Compose playground passed source collection, reviewed rule deployment, recent external evaluator health, recorded SLI queries, burn-alert firing and recovery in both Prometheus and Mimir.
  - The verifier first established healthy alert baselines, then injected 10% synthetic failures and restored successful traffic.
  - Both Nines' own evaluator and each external backend fired and recovered.
  - The stack uses its own loopback ports and volumes; the existing Prometheus on port 9090 was not reconfigured.
- The complete Go suite passed without externally configured test fixtures; affected rules/API/CLI/client packages also passed race checks.
  - Frontend tests, the embedded production UI build, Go vet, publication preflight and all five release-script checks passed.
  - A fresh vulnerability scan reported zero reachable or imported-package vulnerabilities.
  - Dependency notice collection passed for 288 dependencies; legal/provenance review remains a release requirement.
  - The CI playground job is configured but has not been executed on GitHub for these changes.
- This verifies synthetic alert state, not Alertmanager notification delivery, production Mimir storage, high availability or performance under load. The playground intentionally uses public development credentials and short windows; it is separate from production deployment guidance.

## Management and severity policies, 2026-10-22

- The complete Go suite and affected-package race checks passed.
  - Frontend validation passed 58 tests across 17 files and the embedded production build.
  - Publication source preflight and Go vet passed.
- Disposable Prometheus and Mimir verified independent critical and warning policy alerts through firing and recovery, with matching Nines evaluator state.
  - Local password sign-in, user create/read/update/access removal, viewer RBAC rejection, password-session revocation, managed source create/test/read/update/delete, credential redaction and upstream host/organization boundaries passed against the real PostgreSQL-backed server.
  - These are synthetic local checks, not production identity-provider or notification-delivery certification.

## Branding and deployment check, 2026-10-22

- The portal and Pages build serve the same canonical SVG wordmarks and mark.
  - The frontend passed all 58 tests, TypeScript compilation and the production build; Linux container and local build produced the same main asset hash.
  - The prerendered Pages build, static asset/SVG checks, publication preflight and five release-script checks passed.
  - The complete Go suite and Go vet passed; the native demo smoke check passed with the updated severity-policy fixtures.
  - CLI/MCP binaries built, offline validation and severity-rule generation passed, npm reported zero vulnerabilities, and the Go scan reported no reachable or imported-package vulnerabilities.
  - The previously recorded module-only advisory remains outside imported code.
- A fresh isolated persistent Compose deployment passed local account sign-in, user creation, viewer mutation denial, SLO creation and account/role/SLO retention after server restart.
  - Private configuration generation passed its permission and overwrite-refusal checks.
  - A disposable kind v0.33.0 / Kubernetes v1.37.0 cluster accepted the supplied Deployment, Service and authentication ConfigMap.
  - It passed the same login/RBAC/SLO checks and retained accounts and SLOs across replacement of the server Pod.
  - The cluster used a separate PostgreSQL test fixture, not production storage, ingress or PostgreSQL TLS.
- The isolated Prometheus/Mimir management and severity verifier passed both critical and warning alert firing and recovery, with matching Nines states.
  - Its synthetic windows account for upstream delay; checks match current revision labels.
  - The deployment guides cover persistent Compose, Kubernetes, native Linux, authentication, metrics/rule destinations and backup/restore.
  - GitHub workflows, publication and a version tag remain maintainer actions on the final committed candidate.

## Final source and archive pass, 2026-10-22

- A fresh public-source export passed 489 Go race test cases against a dedicated PostgreSQL fixture, with only the two live Mimir cases skipped.
  - The required database gate passed with no database-dependent skips.
  - The demo window-edit test was corrected to keep both severity policies within the shortened SLO window.
  - The affected MCP protocol race tests and Go vet passed after replacing its hardcoded version with release build metadata.
- All 58 frontend tests passed.
  - A clean dependency install and production build exposed a difference between unset and explicitly empty opt-in telemetry settings; the build now normalizes both cases and matches the committed embedded assets byte for byte.
  - The Pages build/static checks, all three workflow definitions under actionlint, module integrity, five release-script checks and publication source preflight passed.
  - Fresh npm audit reported zero vulnerabilities; govulncheck reported no reachable or imported-package vulnerabilities, with the previously recorded module-only advisory still outside imported code.
- An unpublished `darwin/arm64` candidate archive passed checksum and dependency-inventory verification, offline CLI initialization/validation, critical/warning rule generation, GitOps rendering, embedded server demo startup and a real stdio MCP initialization/tool-discovery exchange.
  - MCP reported the candidate version and exposed 43 read-only tools by default.
  - The archive README and native-service guide now distinguish binary installation from commands that require a source checkout.
  - This was a local preview with unknown commit metadata, not a signed or published release; other native targets remain subject to the committed candidate workflow.
- The running playground still reported saved, collected, deployed and evaluating states for both Prometheus and Mimir.
  - This final pass did not repeat fault injection; the earlier full severity firing/recovery evidence above remains the integration record.
  - The dedicated launch database fixture was removed, and existing services were preserved.
  - Dependency-notice provenance review, GitHub execution on the final commit, repository security settings and explicit release approval remain maintainer gates.
  - The experimental operator's live-cluster acceptance remains outstanding.

## Prometheus-first playground, 2026-10-22

- The base Compose configuration now contains only the Prometheus workspace/backend, without a Mimir service, dependency, volume or remote-write destination.
  - `./playground up --mimir` adds the second backend and its remote-write, tenant/auth and verifier settings. Subsequent `./playground verify` reuses that selection.
  - Release-source export includes the override and all three optional configuration fixtures.
  - CI now has separate Prometheus-only and dual-backend matrix runs; the definitions passed actionlint, but those matrix jobs still need execution on GitHub.
- Both isolated local configurations passed local login, the exact expected workspace list, user CRUD/RBAC/session revocation, managed-source CRUD/redaction/host bounds, measurement collection, reviewed rule deployment, external evaluation, recorded SLI, critical/warning alert firing and recovery.
  - The optional run additionally passed Mimir organization bounds and both evaluators' independent alert lifecycles.
  - Live Prometheus configuration confirmed that remote write is absent by default and enabled only in the optional mode.
  - Five release-script checks, publication preflight and Python compilation passed.
- The lifecycle fixtures reused the previously verified server image.
  - A fresh image built from the updated public-source export produced the same embedded UI asset hash and was installed into the existing playground.
  - Existing local-account login and the saved SLO survived the switch from two workspaces to one; collection, deployment and external evaluation remained healthy.
  - The running playground no longer has a Mimir container, and its Mimir data volume was preserved.
  - Both temporary verification projects and their synthetic volumes were removed.
  - No Git changes were staged or committed.

## Go and Python lint gate, 2026-10-22

- The initial uncapped golangci-lint v2.15.0 run reported 336 findings: 285 unchecked errors, 47 static checks and four unused command wrappers.
  - The final `make lint` passed with zero Go issues, no Go/import formatting drift, and clean Ruff v0.9.6 correctness/import/bugbear/upgrade and formatting checks across all 13 Python files.
  - The standard Go linters remain enabled without blanket issue exclusions.
  - CLI table/prompt write failures and configuration-lock cleanup failures now reach callers; test setup/database fixture failures are checked.
  - Cleanup errors with no recovery path are explicitly discarded.
  - Regression tests cover early output failure and preservation of both action and lock-cleanup errors.
- A fresh full Go race run against dedicated PostgreSQL passed 491 cases, with only the two live Mimir cases skipped.
  - The required-database gate passed with no database skips.
  - Five release-script unit checks, Python compilation, publication source preflight, workflow lint and a freshly built native server demo smoke check passed.
  - Python AST review showed only formatting/import changes outside the explicit playground callback bindings and source-export configuration additions.
  - The temporary lint database was removed; the running playground was left intact.
- The pinned lint tools and configuration are included in public-source export. `make lint`, `make lint-go` and `make lint-python` check source without editing it; CI installs the pinned versions in its own environment.
  - Python remains limited to development/release verification, local setup and synthetic playground helpers.
  - The native Go binaries and final server container have no Python runtime dependency.
  - The new CI job is configured and locally linted, not yet executed on GitHub for the final commit.

## Credential clarity and environment-backed PostgreSQL, 2026-10-22

- The README now opens with a login table separating in-memory demo, playground and persistent Compose credentials.
  - Deployment guides and `.env.example` distinguish web passwords, API tokens and database passwords. `scripts/setup-local.py --playground` prints the playground's actual default login and startup command; the default invocation prints persistent-mode instructions.
  - Generation preserves private permissions, never prints generated private secrets and refuses to overwrite an existing file.
  - Its new regression check passed for both modes, bringing release-script checks to six.
- Persistent Compose, the Prometheus playground and the optional Mimir configuration all reject a missing `POSTGRES_PASSWORD`.
  - Config checks verified that the supplied environment value reaches both PostgreSQL and the Nines database URL without a fixed fallback.
  - CI's database and playground paths now generate masked per-run passwords.
  - The exact CI database bootstrap script was executed locally with a private temporary environment file; both PostgreSQL restart/persistence anchors passed with generated credentials.
  - TCP readiness avoids accepting the image's initialization-only Unix socket.
  - Its temporary container, volume and environment file were removed.
- The existing playground received a private, ignored mode-0600 `.env`.
  - Its database role was synchronized with the generated environment password before database/server recreation; no volume was deleted and the web password was not changed.
  - Existing `admin` / `nines-playground-password` login, the Prometheus workspace, saved SLO, collection, deployed rules and external evaluation all passed afterward. No private credential values were printed.
  - Go/Python lint, formatting, all six release-script checks, workflow lint and public-source preflight passed.
  - CI changes still require execution on GitHub for the committed candidate.

## Consistent demo login, 2026-10-22

- The loopback playground now defaults to `admin` / `admin`, matching the in-memory demo.
  - The explicit `allowDemoCredentials` setting accepts this short password only for the configured local bootstrap administrator and requires a loopback public URL.
  - Ordinary users and persistent deployments retain the 12–72-byte password policy; PostgreSQL still requires its separate environment-backed password.
  - Bootstrap does not overwrite existing account passwords on restart.
- Affected identity, HTTP API and server race tests passed, including configuration boundaries, real browser-session login, ordinary-user password rejection, password changes, session revocation and restart retention.
  - Go/Python lint, all six release-script checks and public-source preflight passed.
  - The local playground image reuses its existing runtime layer with a newly cross-built Linux/arm64 server binary.
  - The running administrator was updated through the version-checked user API without resetting storage.
  - Browser-session login with `admin` / `admin`, the single Prometheus workspace and retained saved/collected/deployed/evaluating SLO states passed.
  - No full burn-alert cycle was repeated for this credential change.

## Alpha binaries and practical site examples, 2026-10-22

- Main commit `04c6ccae74019d678c0d92e9d896734788e9d53f` passed repository CI (run `39777521006`).
  - The existing candidate workflow built `v0.1.0-alpha.1` for Linux/macOS on amd64/arm64 in run `39779477657`.
  - All four downloaded archives passed exact-version/commit, clean-checkout, inventory, size and SHA-256 checks.
  - The actual darwin/arm64 CLI reported the expected metadata and validated the bundled SLO example offline; the packaged server passed the synthetic demo/embedded-assets smoke check.
  - Other architectures were cross-built by this run and were not executed locally.
- The new tag workflow requires a numbered alpha tag on a main-reachable commit with successful main-branch CI.
  - It reuses the candidate builder, checks all archive metadata/checksums, runs Linux amd64 CLI/server smoke checks and prepares a draft prerelease. Published assets are never overwritten.
  - This workflow has passed actionlint locally; its tag-triggered execution remains to be verified after merge and tag creation.
- The site now includes six copyable practical workflows and four YAML resource examples, with the Go client source imported from the canonical example.
  - Static prerendering supports Go as well as YAML sources.
  - The production build, static asset/prerender checks, publication preflight, all twelve release-script checks and Python lint/formatting passed.
  - Browser checks covered all six workflow tabs at a 559-pixel viewport: panel dimensions remained equal, page width matched the viewport and no browser errors or warnings were captured.
  - This pass does not claim a full device matrix.
  - Pages now watches the shared root TypeScript configuration so compiler fixes also trigger a product-site rebuild.

## Operator support verification, 2026-10-22

- The operator is now part of the supported alpha deployment path and release inventory.
  - Local acceptance used a disposable agentless K3s API with verified TLS, the exact shipped ServiceAccount/Role, real Prometheus Operator and real Mimir.
  - It passed CRD admission, namespace/project isolation, all four kinds, explicit binding generation selection, stale-parent write fencing, owned drift repair, foreign ownership refusal, cascading garbage collection, lease revocation/standby takeover, current-generation Mimir evaluation/output and guarded finalizer cleanup.
  - Binding telemetry metadata was synthetic; this does not establish model quality.
- The packaged nonroot read-only Linux container passed service-account authentication, `/healthz`, `/readyz`, reconciliation of the shipped SLO/CUJ sample and graceful termination.
  - This uncovered and fixed Kubernetes MicroTime lease serialization on Linux; nanosecond, trailing-zero and integral-second cases now have regression coverage.
  - Native archive preparation included a versioned executable operator, dependency notices and the installation files.
  - This was an unpublished dirty-tree preview, not a signed or clean release candidate.
- The full PostgreSQL-backed race suite, required operator cases, Go/Python lint, vet, 14 release checks, source export, 61 frontend checks and site build passed locally.
  - The fixture does not schedule workload pods or certify production scale, every Kubernetes/provider version, ingress or a real identity provider.
  - Existing services were preserved; disposable containers, image, network and credentials were removed.
  - The committed candidate still needs successful GitHub CI and maintainer release review.

## Native rule activation and honest status, 2026-10-23

- A disposable pinned Prometheus 3.5.1 fixture verified the shared rule directory, file-only apply remaining unloaded, review invalidation when reload is enabled, native reload acknowledgement, exact current runtime evaluation, current query-output identity and unchanged-apply activation suppression.
  - Unit tests cover disabled lifecycle, denied credentials, failed/ambiguous acknowledgements, runtime readback, redirect refusal, separate authentication and the final authority/destination guard.
  - Files remain written after an activation failure; HTTP success for persistence is explicitly separate from activation/evaluation success.
- The real Mimir fixture passed its required collection, ruler destination/output and independent critical/warning pending-duration/recovery cases using the new apply orchestration.
  - The final real Kubernetes/operator fixture also passed CRD admission, namespace RBAC, reconciliation, ownership, garbage collection, lease failover, provider evidence and the packaged nonroot service-account container checks.
  - These fixtures use only their own temporary resources; they do not certify production scale or all provider versions.
- The full PostgreSQL-backed Go race run recorded 595 test/subtest passes, no failures and seven opt-in fixture skips.
  - All seven fixture anchors passed separately through their required Prometheus/Mimir/operator runners.
  - The final affected Go packages passed again after persistence-message changes.
  - Frontend checks passed 67 tests in 20 files, including failed activation and insufficient-window/zero-traffic explanations.
  - The embedded portal and product site built successfully.
  - All four native binaries built; the synthetic server smoke verified three demo objectives, two tenants and 13 embedded assets.
  - Go/Python lint, formatting, vet, 14 release-script checks and public source preflight passed.
- Browser verification used a separate Compose playground: local sign-in, an SLO rule plan, reviewed unchanged apply, immediate integration refresh and the separate configuration/activation/evaluation result were observed.
  - The running group and recorded marker were current while the new ten-minute SLO still had partial measurement coverage.
  - Unknown health remains a measurement result; rule activation never manufactures healthy attainment.
  - The final text additionally names missing coverage or zero traffic beside the SLO summary.
- The full Compose playground lifecycle passed with the native reload path and no watcher: local sign-in, tenant user CRUD/RBAC/session revocation, encrypted data-source CRUD/bounds, source collection, reviewed rule apply, external evaluation, recorded SLI, critical and warning firing in both evaluators, and recovery after synthetic failures returned to zero. Its generated database credentials, project volumes, network and containers were removed; the unrelated existing database remained running.
- This is local dirty-tree verification.
  - These changes have not been committed, pushed, published or verified by GitHub CI.
  - Release signing, a clean candidate and maintainer approval remain separate steps.

## Portal-to-operator publication, 2026-10-23

- Portal rule plans now publish reviewed `ServiceLevelObjective` CRs through an administrator-configured, same-cluster namespace and stable publisher identity.
  - The server service account is restricted to get/create/update/delete on SLO CRs; the operator retains provider-rule writes, status, finalizers and its lease.
  - The dedicated real-cluster case used the shipped publisher Role and verified that this account could not read PrometheusRule resources.
- The real API flow created and edited a portal SLO before its first publication, proving portal revision 3 remained distinct from Kubernetes generation 1. Saving and planning caused no publication.
  - Agent/viewer deployment and agent withdrawal were rejected; a stale digest was rejected.
  - Owner apply published the CR, the running lease-elected operator reconciled it into Mimir, and the server verified current runtime/output using the actual Kubernetes UID.
  - An unreviewed edit left the old publication unchanged and showed out-of-date evidence; a subsequent reviewed apply reached revision 4.
  - Withdrawal waited for Mimir finalizer/foreground cleanup, retained the portal definition and history, and released the persistent route pin only after the parent was absent.
- Unit tests cover foreign GitOps ownership, durable route guards across publisher restart, metadata-only revision changes, stale operator evidence, ambiguous write readback without repeated mutations and pending withdrawal.
  - PostgreSQL restart preserved the route guard through definition updates.
  - Named operator connections work for SSO-only tenants without adding API-key grants.
  - MCP withdrawal is a separate opt-in in addition to write/deployment capabilities and still requires the exact reviewed digest and API owner role.
- The final PostgreSQL-backed race suite passed 607 tests/subtests with no failures and eight opt-in fixture skips.
  - All four required real operator cases passed separately, including the new portal flow, plus the packaged nonroot Linux runtime checks.
  - The Prometheus path has compiler, ownership and real upstream selector/ConfigMap coverage; the new portal end-to-end provider case uses Mimir.
  - The agentless Kubernetes fixture does not schedule Prometheus workload pods.
  - Frontend checks passed 68 tests in 20 files; Go/Python lint and formatting, vet, 14 release-script checks, public source preflight, all four native builds and the embedded demo smoke passed.
  - Site build and static deployment checks passed.
- The server publishes only portal-owned SLOs.
  - It does not import existing GitOps resources or publish portal CUJ/binding/intent CRs.
  - Provider activation, output visibility, measurement health and runtime removal after withdrawal remain separate evidence.
  - This is local working-tree verification; no commit, push, production-cluster change or public deployment was performed.

## Guided measurement setup, 2026-10-23

- The portal now offers structured availability/latency measurement forms and a measurement-based SLO creation path.
  - The API resource kind remains `MeasurementBinding`; CLI and operator contracts are unchanged.
  - Separately saved measurements are reusable, and preview does not save an SLO or deploy rules.
- Local frontend checks passed 84 tests in 22 files.
  - Targeted Go race tests passed for service, HTTP API, model, CLI and operator packages.
  - The browser flow used a separate loopback, in-memory server with explicitly synthetic telemetry: structured measurement save, automatic selection in the SLO dialog, read-only compilation and planning, stale SLO revision rejection after a concurrent client write, fresh review and successful apply.
  - API readback verified that preview had not created an SLO and that the applied definition retained its measurement reference.
  - These browser checks do not establish real provider compatibility or production readiness.

## Intent recommendation governance, 2026-10-23

- Intent change sets now freeze the visible recommendation, model/skill/compiler provenance, measurement/source evidence and before-and-after settings into the reviewed digest.
  - The portal requires a reviewer note and acknowledgement; rejected or withdrawn approvals cannot apply, and revised goals/selections invalidate pending approvals.
  - The definition form now hands off to the same conversation approval flow instead of independently applying the SLO and journey.
  - Existing owner/editor manual resource APIs remain available; automated assistants must receive the server's agent role, since CLI `--agent` only changes output formatting.
- A separate loopback, in-memory fixture with explicitly synthetic telemetry exercised the real browser flow: review, approve, withdraw, prepare a fresh proposal, approve/apply, prepare a rollback, separately approve/apply the restore, and verify SLO/CUJ revision 3.
  - It also checked that rationale displayed the target change from 99% to 99.9% and its allowed bad-event fraction from 1% to 0.1%.
  - A real CLI audit export was independently checked against each SHA-256 chain link.
  - CLI operator export produced the exact scoped restore YAML without contacting Kubernetes.
  - No live model/provider or production destination was used.
  - The fixture server, temporary source and task-owned browser tab were removed.
- The final PostgreSQL-backed race suite passed 631 tests/subtests with no failures and eight opt-in fixture skips; the required database gate passed with no required skips.
  - Regression coverage includes approval withdrawal, supersession, agent/tenant boundaries, credential redaction, event-chain and historical recommendation corruption, atomic rollback, concurrent edits, creation blockers, ambiguous commit recovery and original actor attribution. PostgreSQL repository reopening preserved the audit.
  - Frontend checks passed 90 tests in 23 files.
  - Go/Python lint, formatting, vet, 14 release-script checks, public-source preflight, all four native builds, portal/site production builds and site static checks passed.
- Rollback restores existing definitions as new revisions.
  - Newly created resources block the entire rollback; external recording/alert rules require a separate reviewed deployment, fresh measurement coverage is required, and consumed error budget is not recoverable.
  - The audit is append-only through the application with digest checks and export; it is not externally signed immutable storage.
  - This alpha permits the same authorized reviewer to approve and apply.
  - No commit, push or public deployment was performed.

## Same-name SLO measurement edits, 2026-10-23

- Server/API/CLI edits now permit service, source, binding revision, queries, scrape cadence and sampling interval changes under the same SLO identity.
  - Plans flag measurement changes and explain fresh-coverage and separate-deployment effects.
  - The portal unlocks custom measurement fields, requires acknowledgement of the reset, exposes previous revisions, and explicitly detaches saved binding/intent provenance when switching to custom queries. Verified binding contracts remain enforced.
  - Agent recommendation diffs include measurement fields and carry the same warnings; exact-digest approvals and separately reviewed rollback remain required.
- Each replaced definition and its then-retained observations are archived in the same memory snapshot or PostgreSQL transaction as the edit.
  - New measurement identities clear active samples, windows and health.
  - Tests cover interval/provider-mode transitions, saved binding revisions, stale writes, late collector success/failure, tenant-scoped archive reads, pagination, non-aliasing and aborted/committed atomic definition batches.
  - PostgreSQL tests read the new archive through an independently opened repository.
  - The history CLI accepts an archived revision and uses the original definition/evidence.
- The real browser flow used a separate loopback, in-memory server with its own acceptance SLO and Mimir ruler namespace.
  - It changed the existing SLO's queries from explicit synthetic vectors to playground checkout counters, reviewed the reset, and applied revision 2 under the same name.
  - The immediate view showed unknown attainment, empty coverage and out-of-date external rules.
  - Revision 1 remained readable with its original YAML and eight interval samples. CLI readback returned revision-1 history.
  - After a separate rule review/apply, the actual local Mimir runtime loaded all 17 rules with only revision-2 labels and no evaluation errors; the new good-event and 60-second SLI recordings returned data.
  - No existing playground SLO or rule group was changed.
  - The temporary loopback server is no longer running and the browser tab was not marked to persist.
  - The local Mimir endpoint was unavailable during the final cleanup attempt, so removal of the task-owned group `nines-editable-acceptance-17f733215b` from namespace `nines-edit-acceptance-20261023` could not be confirmed. Existing playground groups were not targeted.
  - Historical test recordings remain under backend retention.
- All interval recording labels and their aggregate/alert selectors now pin the configuration revision, matching provider-window isolation.
  - Operator tests cover same-name edits, unchanged resource UID, generation/portal-revision advancement, ownership guards and lost status.
  - This pass did not rerun a live Kubernetes cluster.
  - Source/destination route transfers still require original-route cleanup.
- The full PostgreSQL-backed race suite passed 642 tests/subtests with zero failures and eight opt-in fixture skips; the required database gate passed without required skips.
  - Frontend checks passed 92 tests in 24 files.
  - Go/Python lint, formatting, vet, 14 release-script checks, public-source preflight, all four native builds and the portal production build passed.
  - Archive snapshots have no automatic expiry in this alpha and cannot recover evidence that expired before the edit.
  - No commit, push or public deployment was performed.

## 2026-10-23: SLO-owned measurement contracts

- The default authoring flow creates one `ServiceLevelObjective` with `spec.measurement`, target, rolling window and policies.
  - The compiler verifies recent telemetry without creating an SLO or a hidden binding. Native definitions omit derived provider selectors.
  - Existing direct queries and explicit legacy binding references remain accepted as advanced paths.
- Automated acceptance covers inline counter and classic-histogram compilation, contradictory-input rejection, missing/truncated provider evidence, no-catalog compilation, contract drift blocking/recovery, same-name edits and archived contracts.
  - Intents carry the same measurement: owner/editor confirmation pins the exact contract/goal/version, agents cannot confirm, stale confirmations fail, edits clear evidence, and approved apply and separately approved rollback work in memory and PostgreSQL without a binding catalog entry.
  - API, Go client, CLI and MCP tests use the real HTTP contracts with synthetic telemetry.
  - The operator fixture compiles an inline intent to an owned SLO and recording rules without any binding CR, and checked-in CRDs match the shared schema.
- The full race-enabled Go suite against a unique disposable PostgreSQL 17 container passed **652 tests/subtests**, with no required database skips.
  - Eight opt-in real Mimir, Prometheus and Kubernetes tests were not enabled in this pass.
  - The temporary database/container and private credential file were removed. **97 UI tests** passed across 25 files; TypeScript, portal build and site build passed.
  - Go/Python lint, vet, 14 release-script tests, source-export preflight, static-site checks and all four native binary builds passed.
  - Subsequent wording/request-media changes were checked with the affected client, CLI, API, intent and MCP suites.
- This pass does not claim a new live-browser walkthrough, live model acceptance or real-cluster admission of the added inline schema.
  - No public site deployment, commit or push was performed.
  - See [measurements](measurements.md) for the one-resource flow and current constraints.

## Automatic rule deployment, 2026-10-23

- Owners can enable `rules.autoDeploy` per source.
  - Saved SLO revisions, including approved intent apply and rollback, then reconcile recording and burn-rate alert rules in the background.
  - Prometheus uses its configured shared directory and native reload; Mimir uses the pinned ruler route; portal operator publishing uses the existing owned-resource bridge.
  - Operational status, retries and owner pause/resume persist separately from the SLO definition.
  - Pauses survive edits and PostgreSQL-backed server restarts. Existing manual sources remain manual.
- A unique disposable dual-backend Compose stack exercised the same resource plan/apply HTTP endpoints used by the portal.
  - Creating an inline-measurement SLO reached matching stored rules, current runtime evaluation and matching recorded output in both Prometheus and Mimir. Same-name edits automatically reached revision 2.
  - Pausing, saving revision 3 and restarting Nines retained the pause and reported out-of-date provider rules.
  - Owner resume deployed revision 3 on both backends. No manual rule-apply endpoint was called.
- The complete playground verifier then passed local sign-in, tenant user CRUD/RBAC/session revocation, encrypted data-source CRUD and host bounds, measurement collection, automatic rule delivery, external evaluation and recorded SLI.
  - Independent critical and warning burn alerts fired in Nines, Prometheus and Mimir, then recovered after synthetic failures returned to zero.
  - The test retained Mimir's default one-minute ruler delay.
  - Output verification now accounts for that default offset using the stored sample timestamp; a longer custom delay can still produce stale output.
  - Only the test-owned containers, network and volumes were removed.
- The full PostgreSQL-backed Go race suite passed **664 tests/subtests**, with zero failures and no required database skips.
  - Eight opt-in upstream/cluster fixture anchors were not enabled in that suite; real Prometheus and Mimir behavior was exercised separately through the Compose flow above.
  - Final affected service, intent, tenancy and query-output race regressions also passed.
  - Tests cover opt-in defaults, foreign-rule protection, reload failure/backoff/recovery, persistent pause state, exact-revision and tenant/role controls, managed-source policy changes and preservation of pinned operator routes. **98 UI tests** passed across 25 files.
  - TypeScript, portal/site builds, source formatting, Go/Python lint, vet, 14 release-script checks, public-source preflight, static-site checks, all four native builds and the embedded-demo HTTP smoke passed.
- This pass did not run a live browser walkthrough or a Kubernetes cluster.
  - Automatic delivery reuses the operator publication path; it does not change controller behavior or certify cluster scale.
  - That release still required one collecting server process and one owner per provider group.
  - No commit, push or public site deployment was performed.

## Identity session revalidation, 2026-10-23

- Browser authentication now records a digest of the authenticating provider identity.
  - Every browser request and linked CLI credential checks that binding against current server configuration.
  - Removed providers, changed OIDC issuer/client identity and changed LDAP directory/search/subject configuration reject old authentication, including direct tenant owners.
  - Display-name and client-secret rotation preserve otherwise valid sessions.
  - Current memberships and mappings remain independently evaluated.
  - Pre-pinning sessions require one new sign-in; no identity-data migration is performed.
- The regression failed without the binding check and passed with it.
  - Controlled signed OIDC acceptance follows browser login through CLI authorization, approval, PKCE exchange and tenant HTTP endpoints.
  - It verifies editor restrictions, single-tenant CLI access, live role changes and denial after new claims remove access.
  - Cancellation consumes its request without issuing a grant.
  - PostgreSQL reopen preserves the binding and rejects a persisted direct-owner session after an OIDC client change.
- The full race suite against a unique disposable PostgreSQL 17 container passed **676 tests/subtests**, with zero failures and no required database skips.
  - Eight opt-in upstream/cluster fixture anchors were not enabled. The container was removed.
  - Existing encrypted LDAP and identity fixtures ran locally; this pass did not contact Microsoft or a corporate directory.
  - Issue #22 remains open for its remaining acceptance evidence. See [identity acceptance](deployment/identity-acceptance.md).

## Website-hosted documentation, 2026-10-23

- The product website publishes **31 directly addressable documentation pages** from curated Markdown, with grouped chapter navigation, on-page outlines, heading anchors, previous/next links, optional search and code copying.
  - Small screens use a native disclosure menu.
  - Prerendered guides and navigation remain readable without JavaScript.
  - Markdown parsing stays on the build/dev-server side, raw HTML is disabled, and public example includes are confined to the example tree. Downloads match canonical YAML sources.
  - Product guides stay on the website; explicitly labeled source-edit links open GitHub.
- New guides cover latency bucket selection and ratio/burn arithmetic, critical user journeys, intents and MCP/skills.
  - Published Markdown changes trigger the Pages build.
  - LLM discovery includes hosted guide links and a full-text corpus.
- **102 frontend tests** passed across 26 files, covering route/subpath resolution, link rewriting, safe Markdown, code controls and include boundaries.
  - Build/static checks passed for all guides, local assets and heading fragments.
  - Real HTTP checks verified 31 direct guides and 2,547 local links/assets at each of `/` and `/nines/`.
  - The loopback development preview also served nested guides, search, artwork and canonical downloads.
  - No live-browser visual or interaction walkthrough was performed.
- Go/Python lint and formatting, vet, 14 release-script checks, public-source preflight, all four native builds, embedded-demo HTTP smoke and dependency-notice collection passed. These are local changes; no commit, push, issue closure or public website deployment was performed for these chunks.

## Portal navigation and identifiers, 2026-10-23

- The portal uses canonical login and tenant page/resource paths with native browser history.
  - Rendered DOM tests cover Back/Forward within a page and between pages/tenants, cancellation of the old tenant scope, denied tenant links, same-tab sign-in returns, expired sessions, legacy hash normalization and demo login under React Strict Mode.
  - URL tests reject external return destinations, traversal, malformed identifiers, query-string secrets and unsupported resource routes.
  - Server tests check GET/HEAD deep links, no-store shell responses and 404 behavior for unknown APIs/assets.
  - No physical macOS swipe/browser walkthrough was performed; the tests exercise the history events those gestures use.
- New server-generated alert/change-set/rollback IDs and portal-created opaque records use UUIDv4.
  - Tests check the UUID version and variant.
  - Authentication credentials retain their separate 256-bit random generator and hashed storage.
  - Credential forms are excluded from replay, portal API keys stay in memory, login return state contains only a validated non-secret resource path, and responses prevent referrer disclosure.
  - This is scoped verification, not a complete security audit.
- The complete Go race suite passed 712 tests/subtests with a disposable PostgreSQL database and no required database skips. The temporary container was removed.
  - All 115 frontend tests passed; production UI and the 31-page static documentation builds passed.
  - Go lint/vet, Python lint/format, release-script tests, source-export checks and generated documentation link/fragment checks passed.
  - All four native binaries compiled; the final read-only demo smoke verified 3 SLOs, 2 tenants, 13 embedded assets, 4 portal paths and 3 missing-route 404s.
  - Dependency notice collection passed for 432 dependencies. No public deployment was performed.

## Observed SLI presentation, 2026-10-23

- SLO rows, headers, home summaries and linked objectives now show measured SLI attainment and the target instead of a generic unknown health badge.
  - Partial coverage, zero traffic and missing measurements have distinct labels.
  - Existing firing/pending alerts remain visible, and unavailable budgets no longer show an exhausted progress bar.
  - The SLI chart includes a dashed partial-window rolling series; backend compliance/alert coverage requirements are unchanged.
- All 123 frontend tests passed, including regression cases for partial and tiny coverage, missing telemetry versus zero traffic, continued firing alerts, compact journey labels, missing budgets and partial/full chart-series separation.
  - Portal and hosted documentation production builds, formatting and generated links passed.
  - This is a presentation change; the prior database race results remain applicable.
  - No physical browser walkthrough or public deployment was performed.

## Source reads and missing-metric diagnostics, 2026-10-23

- Read-only inspection of the running playground found that its checkout SLO already had collected measurements, while API-availability SLOs referenced metrics absent from that dataset. The fixture exports `playground_requests_total`; connection success does not establish that an arbitrary metric exists.
- SLO details now expose saved collection evidence, recent collection and bounded metric-name/label discovery through the selected tenant source.
  - The CLI accepts `collect --recent`; explicit backfill ranges remain supported.
  - Collection commits measurements but does not rewrite definitions or deploy rules.
  - Viewer browsing, denied viewer/agent collection, cross-tenant denial, pinned Mimir organization/credentials, bounded server-clock ranges, empty results and sanitized provider failures have regression coverage.
- A disposable memory-only Nines process successfully read the existing local Prometheus and Mimir backends.
  - Both returned 120 provider-window observations and 100% SLI/coverage for a ten-minute fixture SLO.
  - An absent metric returned zero observations and a null SLI in both backends.
  - Metric-name discovery, label inspection and the built CLI recent-read command passed for both sources.
  - The process was stopped and no existing SLO definitions, source configuration or external rule deployments were changed.
- All 127 frontend tests and 719 Go race tests/subtests passed, including a disposable PostgreSQL run with no required database skips.
  - Go/Python lint and formatting, vet, release-source checks, production UI/site builds and hosted documentation link checks passed. The temporary database was removed.
  - No public deployment or physical browser walkthrough was performed.

## Commit review and browser acceptance, 2026-10-23

- Fixed a late-response navigation bug in intent conversation creation: completing a request after leaving the workspace or selecting another conversation no longer opens the created conversation over the user's current view.
  - Three StrictMode DOM regressions cover normal creation, unmount during creation and selection changes while the request is pending.
  - All 130 frontend tests, TypeScript and the embedded portal build passed.
  - Go and Python lint/format passed without findings; the earlier 719-case PostgreSQL-backed Go race result remains applicable because this final fix changes only the portal.
- A rebuilt native server with temporary memory-only state and the existing local Prometheus passed browser sign-in and return to a tenant-scoped SLO deep link, displayed measured SLI/partial coverage, metric-name and observed-label discovery, and recent collection.
  - Browser Back/Forward restored the expected SLO/home views and reloading an SLO deep link retained sign-in.
  - An absent metric displayed no SLI data and an explicit empty-source-read explanation. Portal browser warning/error logs were empty.
  - The test used no external rule destination and did not modify the existing playground's definitions.
- The hosted documentation preview passed a real browser walkthrough of latency guidance, hierarchical navigation and search into the hosted approval/rollback page. Its browser warning/error logs were empty. This acceptance does not certify a physical macOS swipe gesture or a real Entra/LDAP deployment; the identity acceptance checklist still applies. No public deployment was performed.

## Replay controls and masking acceptance, 2026-10-24

- This local working tree is based on merged main `a48f5d1`; these replay changes are not yet a published release.
  - A recorder that cannot initialize now reports failure and clears its timer.
  - Recording/stop controls remain available on SLO detail and missing-resource pages.
  - Browser and server CSS masking now remove complete generated-content declarations, including quoted semicolons, without truncating `justify-content`, `align-content` or Tailwind property names.
  - Existing recordings cannot recover styles removed before this correction.
- A disposable memory-only demo passed real browser consent, current-app capture, SPA navigation and scrolling, pausing on an API/client screen and credential dialog, resuming on return, stopping from an SLO detail page, saving and play/pause/seek.
  - The recorded SLO screen appeared rather than the synthetic checkout sample.
  - A synthetic credential sentinel, the source URL and checked unmasked UI strings were absent from the 45-event stored payload.
  - After correcting CSS masking, a fresh 14-event recording passed playback/seek with no browser warning/error logs; the earlier CSS parser warnings were no longer present.
  - Both test servers were isolated from the existing playground.
- The download action was exercised, but this in-app-browser environment did not expose a saved download artifact, so browser file delivery is not certified by this run.
  - The shipped `portableReplayHTML` function independently generated a 341,842-byte self-contained test artifact from the corrected recording and bundled player, with the restrictive CSP and no development player URL.
  - Opening a local file was blocked by the browser URL policy; offline-file playback was not attempted through a workaround and remains unverified.

| Acceptance surface         | Evidence in this pass                                                                                              | Outstanding                                                                                       |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------- |
| macOS in-app browser       | Consent, navigation, scrolling, private-screen pause/resume, persistent SLO stop controls, save, playback and seek | Theme/viewport variations, browser-managed download delivery, full session/role transition matrix |
| Chrome, Firefox and Safari | Not run                                                                                                            | Separate supported-browser/version acceptance                                                     |
| Portable HTML              | Shipped exporter, embedded events/player, CSP and content checks                                                   | Reopen with Nines stopped and network unavailable; playback/seek and network inspection           |

- All **135 frontend tests** passed.
  - The full Go race suite passed **720 tests/subtests** against a disposable PostgreSQL fixture, with no required database skips; eight opt-in upstream/cluster cases were not enabled. The temporary database was removed.
  - Go/Python lint and formatting, the embedded portal build, the **32-page** site build, hosted documentation links, 14 release-script checks and public-source preflight passed.
  - The session replay guide includes reproducible user steps and an explicit acceptance checklist.
  - Issue #21 remains open for the unverified matrix above.
  - No feature commit or public deployment was performed in this pass.

## Intent approval separation and tenant audit journal, 2026-10-24

- This working tree requires nonempty approval notes across portal/API/CLI and different authenticated owner/editor subjects for approval and application, including rollback.
  - Same-subject apply attempts are denied and audited.
  - Separate credentials do not prove separate people; individual SSO identities and credential issuance controls remain necessary.
  - Admitted proposal-preparation failures and routed malformed governance requests leave sanitized decision records without request bodies or raw provider errors.
- A separate journal commits with conversation updates and retains events and frozen proposal snapshots beyond the conversation's 256-event recent view.
  - PostgreSQL keeps compact search projections so list requests do not hydrate every large proposal.
  - The portal's **Audit log** page, owner/editor tenant filters, full record readback, Go client and `nines audit list/show/export` are implemented.
  - Conversation exports follow a stable sequence range; UI regressions verify that later pages are included and cross-tenant pages cannot produce a partial download.
  - The MCP conversation audit reader accepts `after`/`through` and documents incomplete first pages.
  - No new approval or application MCP tools are exposed.
- Initial journal creation recovers complete valid chains retained in existing conversations, marking recovered snapshots explicitly.
  - Subsequent startup does not silently recreate deleted rows.
  - Regression checks cover recovery, PostgreSQL reopen, frozen proposal digests, retained history beyond 256 events, filtered pagination, role/tenant isolation, mutation rejection after journal-head deletion and independent rollback application.
  - A resource commit followed by conversation persistence failure is ambiguous: it is recorded as `uncertain` when possible.
  - Exact retry receipt recovery preserves the original actor without applying the definitions twice.
  - Configuration rollback cannot restore consumed error budget.
- The full PostgreSQL-backed Go race run passed **735 tests/subtests**, with no required database skips and eight opt-in upstream/cluster cases not enabled.
  - The later MCP pagination regression passed its package's race suite separately. The disposable database was removed.
  - All **142 frontend tests**, TypeScript, portal formatting and embedded portal build passed.
  - Go/Python lint and formatting, the **32-page** hosted documentation build/link checks, 14 release-script checks and public-source preflight passed.
- A loopback-only, memory-only synthetic telemetry fixture passed real browser token sign-in/return to the audit deep link, decision listing (proposal, approval, denied self-apply, independent apply and blocked creation rollback), filtering and frozen recommendation/definition readback. Browser warning/error logs were empty. A fresh native CLI exported all five fixture records across three pages, including two frozen proposal snapshots and no duplicate IDs; all records retained the selected tenant. The normal playground was not modified.
- This verifies application audit behavior, not externally immutable storage.
  - An external archive provider/retention policy is not configured, and database administrators remain outside the application's integrity boundary.
  - The earlier replay cross-browser/download/offline-file acceptance limits remain open.
  - No feature commit, push or public deployment was performed.

## S3 archive delivery and portable replay download, 2026-10-24

- The optional tenant-owned S3 Object Lock writer now uses conditional object creation, checksum-bound uploads, expected bucket ownership, exact version/content readback, encryption checks and COMPLIANCE retention verification.
  - PostgreSQL retains delivery claims, retry schedules and verified receipts; the journal is the durable outbox.
  - Retention-generation recovery permits pending work to resume after a prolonged outage without overwriting earlier objects. Configuration changes produce independent destination-policy identities.
  - No bucket policy, deletion, retention bypass or cloud credentials are exposed to agent tools.
- Archive delivery and per-record receipts are available through the portal, `nines audit status`, the Go client and a tenant-scoped read API.
  - The portal distinguishes disabled, pending/retrying, verified readback and elapsed retention. Production in-memory archival is rejected.
  - An isolated memory-only demo visibly reported **Not configured**, rather than implying externally protected storage; browser warning/error logs were empty.
- The full PostgreSQL-backed race run passed **750 tests/subtests**, with no required database skips.
  - Nine opt-in checks were not enabled, including the new real-S3 acceptance test.
  - A later affected-package race run passed after the lint-only switch/condition corrections.
  - All **147 frontend tests**, TypeScript, portal build, Go/Python lint/formatting, the **33-page** hosted documentation/link checks, 14 release-script checks and public-source preflight passed.
  - Native server, CLI, MCP and operator binaries were rebuilt. Temporary PostgreSQL state was removed.
- Signed SDK/HTTP contract tests cover locked and unlocked buckets, exact conditional-retry recovery, content/version/retention mismatch and redirect rejection.
  - Database checks cover leases, backoff, restart/readback, changed destinations, expired pending generations and cross-tenant access. No real AWS bucket was contacted.
  - The official local MinIO image was unavailable and its official binary endpoint returned HTTP 410; no untrusted replacement was installed.
  - A real-provider acceptance command is documented and requires explicit private bucket configuration plus confirmation; it writes one synthetic object retained for one day.
- Portable replay downloads now attach their anchor to the document before clicking and remove it afterward.
  - Unit checks cover connection at click, cancellation, embedded size limits and missing player code.
  - A real in-app-browser download completed and returned an actual file under Downloads.
  - Its 201,978-byte HTML contains five events including a full snapshot, an embedded player and restrictive no-network CSP. SHA-256: `5134973fd006bf25aee4b97548e05ba63efac23794fac1bdcd32fe0e43747c8f`.
  - This verifies file delivery; it does not verify offline playback.
  - The supported browser inventory still exposes only the in-app browser.
  - Local-file navigation remains blocked by its policy, and no workaround was attempted. Chrome/Firefox/Safari and offline-file acceptance remain pending.
  - No feature commit, push or public deployment was performed.

## Provider-neutral audit storage, 2026-10-24

- Replaced the provisional MinIO-specific provider with `s3-compatible`.
  - An explicit endpoint is required; AWS account-owner and KMS-ARN fields are rejected in this mode.
  - AWS `s3` mode retains its expected-owner requirement.
  - HTTPS, path-style bucket addressing, COMPLIANCE retention, checksum/content/version verification and encryption readback apply to the compatible path.
  - A tenant without `auditArchive` still has no external storage requirement.
- Signed SDK/HTTP contract tests cover both modes, including conditional retry recovery, unlocked buckets, missing versions, wrong content/encryption, shortened or governance retention and redirects.
  - They verify omission of the AWS ownership header for compatible gateways and confirm that an explicit destination overrides an SDK endpoint environment variable.
  - Tenant configuration tests cover the optional default, gateway parsing and rejected provider/endpoint combinations.
  - The six affected Go packages passed `go test -race -count=1`; Go/Python lint and formatting passed.
  - The hosted documentation build and all 33-page link checks passed.
- The hosted guide documents Ceph RGW setup, server-side encryption, credentials and the opt-in real-provider check.
  - No real Ceph or AWS destination was contacted, no bucket was provisioned, and no externally retained object was written.
  - Actual Ceph retention, conditional-write and encryption acceptance remains pending.
  - No changes were committed, pushed or publicly deployed; existing staged replay changes were preserved.

## Real Ceph container acceptance, 2026-10-24

- The Nines S3-compatible writer passed against the actual ARM64 Ceph 20.2.4 RGW, using trusted loopback TLS and OpenBao 2.5.0 transit keys for SSE-S3.
  - The official images are pinned by digest in `integration/ceph/run.sh`; `make test-ceph` bootstraps a disposable single-node monitor/manager/BlueStore OSD/RGW fixture without privileged mode or host devices.
  - Its 2 GiB sparse block file lives only in the container filesystem.
- Both an exploratory run and the complete self-contained runner passed.
  - Nines verified the synthetic audit bytes, SHA-256, object version, AES256 encryption and one-day COMPLIANCE retention.
  - An exact retry reused the same key/checksum/version and independent version listing found exactly one version.
  - Deleting an unprotected encrypted control object succeeded; deleting the protected version and shortening its retention both returned AccessDenied.
  - Retention readback was unchanged after those attempts. An unlocked bucket was rejected.
  - The real response prompted an error-classification correction: ObjectLockConfigurationNotFoundError now reports bucket_not_locked instead of a generic destination outage, with matching signed-HTTP regressions in both provider modes.
- The self-contained runner removed both of its containers and temporary credentials/certificate directory. The exploratory containers were removed separately.
  - The existing playground was not changed, and no hosted account or real AWS bucket was contacted.
  - Production IAM/KMS, storage administrator boundaries, key rotation, node failures, HA and disaster recovery remain separate acceptance requirements.
  - Destroying the disposable container filesystem is outside API Object Lock enforcement.
  - No changes were committed, pushed or publicly deployed.
- The affected archive, intent-flow, tenant and server Go race suites passed, and the new acceptance command compiled. Go/Python lint and formatting, native server rebuild, all 14 release-script tests and the 708-file public-source preflight passed.

## Replay issue 21 closeout preparation, 2026-10-24

- Replay hardening now validates timeline structure, timestamps, node bounds and a complete page snapshot before playback/export.
  - Corrupt or absent streams fail visibly, the parent waits for the actual player handshake, and an initialization timeout or player error replaces unexplained blank output.
  - Failed loads clear the old player so its timer cannot overwrite the error. Both sanitizers exclude explicitly private subtrees.
  - Stored event bytes are checked against the retained digest before readback.
- StrictMode regressions cover private-page pause/resume, tenant switching with consent reset, viewer restrictions, API-rejected session expiry, owner-to-viewer transitions and immediate discard while logout is pending.
  - Save regressions prove that late completion cannot change the user's newer route, discard a newer capture or accept foreign-tenant metadata.
  - Memory/PostgreSQL checks reject unauthorized read contexts and corrupted event bytes, and inspect physical expired-record deletion rather than relying only on filtered reads.
- All **172 frontend tests in 39 files**, TypeScript and the embedded portal/player build passed.
  - The complete Go race suite passed **772 tests/subtests** with disposable PostgreSQL and no required database skips; nine separately enabled upstream/cluster/provider checks were not run in that suite. The temporary database was removed.
  - The earlier real Ceph container run remains separately recorded above.
- A fresh isolated in-app demo captured the actual SLO list/detail navigation, scrolling, light/dark change and a private credential dialog pause/resume.
  - Stopping on the detail page, saving, play/pause and seeking to the recorded SLO screen passed with no browser warning/error logs.
  - The retained stream contains **44 events**; its synthetic credential sentinel, source origin and checked original title are absent from the stored event payload.
  - A download was requested, but this latest run did not expose a delivered browser download file.
  - The shipped exporter separately produced a **631,985-byte** self-contained HTML from that same stream and current bundled player, SHA-256 `f5a5a3b2f14dd6c10ff8db94b05e1020845f0f5475c0972497c786d286513bbe`.
  - Artifact generation does not establish offline browser playback.
  - The capture/player browser flow preceded the final sign-out and response-scope guard additions, which passed their regressions and a fresh embedded build.
- The browser surface exposes only the in-app browser and blocks local-file navigation.
  - No alternate browser surface or local-file workaround was used.
  - The maintainer agreed to run the Chrome/Firefox/Safari and direct offline HTML matrix in the [session replay guide](session-replay.md#issue-21-alpha-acceptance).
  - Those manual rows, including actual download delivery in each browser, remain pending. Issue #21 is not yet closed.
  - The browser tab and isolated demo server were stopped; the normal playground was not modified.
  - No commit, push or public deployment was performed.
- Final Go/Python lint and formatting, all four native builds, the 14 release-script tests and the 714-file public-source preflight passed. The existing 35-file staged replay snapshot was preserved; the later hardening and regenerated assets remain working-tree changes awaiting deliberate staging.

### Replay selective masking, 2026-10-24

- New recordings use `selective-v2`.
  - Product-owned navigation, SLO table headings, detail tabs, chart headings, integration stages and known alert/data states can remain readable through explicitly annotated labels from one finite browser/Go catalog.
  - Arbitrary annotations, nested unmarked text, resource names, provider values and input events remain masked.
  - Existing private-screen pauses and subtree exclusions still apply.
  - Legacy `masked-v1` ingestion/playback retains blanket masking and its retry identity; changing the consent policy on an ingestion retry is rejected.
  - Existing masked text cannot be recovered by export.

* Portal: 175 tests across 41 files passed, including a resource named `Home` remaining private while the product's `Home` navigation is readable. Shared adversarial streams cover snapshots, text mutations, added/reused nodes, private subtrees, unknown annotations, input events, scope resets and sanitizer idempotence.
* Go: 776 tests/subtests passed under the race detector with disposable PostgreSQL; nine opt-in tests skipped, with no required database skips. The first parallel attempt exhausted temporary linker disk space; the successful rerun serialized compilation. The temporary database was removed.
* In-app browser: a fresh current-tab capture traversed the SLO list, synthetic search, detail/configuration/performance tabs and a private credential dialog. A saved 66-event, 13.1-second replay displayed readable navigation, detail tabs, chart headings and integration states. SLO names, queries and metric numbers stayed masked. Stored payload checks confirmed both synthetic search/credential sentinels and the original URL were absent; browser warning/error logs were empty. Final annotations and the dynamic-heading boundary also passed the automated suite.
* The shipped exporter generated a 66-event portable HTML fixture from that capture, with private sentinel/URL checks passing. This is exporter evidence, not confirmation of browser-managed file delivery or an additional offline browser test. The maintainer reported that the previous offline fixture worked, without supplying a browser/version matrix. The desktop-browser/offline matrix in the session replay guide remains the release acceptance boundary for issue 21.
* Consent copy, the hosted session replay guide and the site's LLM-readable feature notes describe selective masking.
  - Go/Python lint and formatting, all four native builds, the 33-page static documentation build/link checks and the 722-file public-source preflight passed.
  - The existing 35-file staging snapshot is unchanged.
  - This verification does not publish the site, commit changes or close the issue.

### Replay alpha acceptance decision, 2026-10-24

- The maintainer chose to stop additional desktop-browser testing and accept the completed replay work for the experimental alpha.
  - This supersedes the earlier manual-matrix closure gate above.
  - Existing automated results, real in-app-browser captures and the maintainer-reported successful offline fixture remain the evidence; Chrome/Firefox/Safari versions and per-browser download/offline behavior remain explicitly unverified. No additional compatibility passes are claimed.
  - Issue #21 may close with this caveat when the implementation merges.
  - Browser-specific failures should be filed as defects with reproduction details. Replay retains its experimental status.

## Identity acceptance fixture, 2026-10-25

- `make test-identity` now builds a pinned-base Debian/OpenLDAP fixture and starts a dedicated PostgreSQL 17 container on random loopback ports.
  - Each run generates its own passwords, CA, private CLI profiles and binary.
  - It first runs the identity, HTTP API and CLI race tests against that database, then requires all six upstream acceptance cases.
  - Missing or skipped required cases fail the command.
  - The CI workflow includes a separate identity job.
- Two consecutive complete local runs passed with Go 1.27.3 on Darwin/arm64 and Debian OpenLDAP 2.6.10+dfsg-1.
  - Each upstream run passed **12 tests/subtests**, with zero failures or skips.
  - Real LDAPS and StartTLS both passed trusted authentication, untrusted-CA rejection, escaped search input, immutable `entryUUID` retention through a DN/login rename, reader-bind failure and explicit session revocation.
  - Provider file descriptors are bounded alongside memory to keep startup within the fixture's resource limit.
- The actual native CLI completed browser-approved login, persisted mode-0600 credentials bound to the approved server, tenant and session expiry, and reported current access after identity-repository reopen and role changes.
  - Checks cover cancellation without a saved credential, exact consent details, callback/CSRF/replay rejection, current owner/editor/viewer permissions, independent direct/team grants, removal of access, verified-claim expiry and provider-client identity changes.
  - Audit readback excluded the generated credentials and raw authorization claims.
  - Browser steps used HTTP cookie/redirect clients through production handlers.
- The full PostgreSQL-backed Go race suite separately passed **859 tests/subtests across 29 packages**, with no failures or required database skips.
  - All **196 frontend tests**, Go/Python lint and formatting, vet, **15 release-script tests**, hosted-documentation build/link checks and publication-source preflight passed.
  - The final fixture containers and their volumes were removed; the existing playground remained running.
- These results describe the prepared working tree, not a newly published release or a hosted run of this change.
  - No Microsoft tenant, corporate directory or desktop-browser rendering acceptance was performed.
  - The optional real-Entra procedure and environment-specific directory acceptance remain documented in [identity acceptance](deployment/identity-acceptance.md).
  - No feature commit, push or public deployment was performed during this pass.

## Alpha.3 stabilization preparation, 2026-10-26

- Prepared on `release/alpha.3` from main commit `31b81432e2d8b604d7249b4743a03260349d231c`.
  - These results cover the preparation working tree, not a clean tagged release.
  - The existing main commit passed GitHub CI, CodeQL and Product site workflows; the preparation commit still requires its own CI and merge before tagging.

| Check                                         | Preparation result                                                                                                                  |
| --------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Full Go race suite with disposable PostgreSQL | 1,040 tests/subtests passed; 18 opt-in upstream/provider cases skipped; no required database skips                                  |
| Playground configuration                      | Prometheus and Mimir, ordinary and optional Jev variants passed actual Compose selection and tenant initialization checks           |
| Missing/ambient model keys                    | Ordinary startup remains model-free; explicit Jev startup rejects a missing key; no live model request was made                     |
| Frontend                                      | 253 tests across 56 files passed; rebuilt embedded assets unchanged                                                                 |
| Hosted documentation                          | 42-page build, internal links/fragments and SVG checks passed                                                                       |
| Go/Python checks                              | Lint, formatting, vet, module integrity and 15 release-script tests passed                                                          |
| Dependency scans                              | npm reported zero vulnerabilities; Go reported zero reachable vulnerabilities, with one module-only advisory outside imported code  |
| Native binaries and container                 | CLI, server, MCP and operator built; current Dockerfile built successfully; native synthetic demo smoke passed                      |
| Native archive preview                        | Darwin/arm64 archive, dependency notices, checksums, four-binary inventory, offline CLI validation and packaged server smoke passed |

- The archive preview deliberately reports `cleanCheckout: false` and `published: false`.
  - It is not a release artifact: all four platform archives must be rebuilt and verified by the clean tagged GitHub workflow.
  - Cross-build success does not establish runtime acceptance on every architecture.
  - Optional Jev configuration uses synthetic keys for startup checks; the separately observed consented Jev walkthrough does not certify generative drafting, calibration or production task outcomes.
- A fresh task-owned Compose project passed the complete Prometheus/Mimir verifier using the current container image and randomly selected loopback ports.
  - Checks covered local sign-in, user CRUD, viewer denial, session revocation, encrypted source management, collection, automatic rule deployment after SLO save, current external evaluation and recorded SLI values.
  - Critical and warning alerts independently fired and recovered in Nines and both upstream evaluators after synthetic failure injection and restoration.
  - The newly built native CLI read SLOs from both tenants.
- With only that fixture's Nines process stopped, a complete PostgreSQL logical dump restored successfully into a separately named empty database after a database restart.
  - A server using the restored database returned identical SLO definitions/revisions for both tenants and accepted the retained admin account.
  - Recreating it with the optional dual-backend Jev override and a synthetic key preserved those definitions and produced no System One requests.
  - The fixture's containers and volumes were removed; the user's existing playground was not restarted or reconfigured.
  - This is a synthetic logical-restore rehearsal, not a production disaster-recovery or external archive/provider recovery certification.
- Baseline hosted evidence: [main CI](https://github.com/ishantanu/nines/actions/runs/40337266598), [CodeQL](https://github.com/ishantanu/nines/actions/runs/40337266653) and [Product site](https://github.com/ishantanu/nines/actions/runs/40337266525) succeeded on the base commit. Workflow lint also passed locally. No preparation commit, tag or release has been published by this verification pass.

## Alpha.4 candidate preparation, 2026-11-18

- Prepared on `fix/acceptance-gaps` over main commit `bb619a3`, with `v0.1.0-alpha.3` already tagged and released.
  - These results cover the final uncommitted preparation tree, run locally the way `.github/workflows/ci.yml` runs them. The candidate still needs its own commit, CI run and merge before tagging.

| CI job or check                    | Result                                                                                                                                                                                                                                                                                                                                                                      |
| ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Lint and API contract              | `make lint` (golangci-lint, Ruff) and `make check-api` passed; OpenAPI contract `0.1.0-alpha.4` covers 32 paths.                                                                                                                                                                                                                                                            |
| Frontend                           | In a clean copy: `npm ci` from the lockfile, 436 tests across 96 files (438 across 97 after the 2026-11-19 fixes below), production build, and the embedded assets byte-identical to that clean build.                                                                                                                                                                                                                       |
| Go race suite with PostgreSQL      | `go mod verify` and `make test-integration` on Go 1.27.4 with a disposable PostgreSQL 17: 1,724 tests across 55 packages, 0 failures; 34 opt-in live-provider tests skipped; the checker reported no required skips.                                                                                                                                                        |
| Build, release and export          | `make check build release-check` (29 release-script tests, source export of 1,403 files), the native smoke test, and `go test ./cmd/nines ./internal/model` inside the public-source export passed.                                                                                                                                                                         |
| Container                          | `docker build` and the container demo smoke test passed.                                                                                                                                                                                                                                                                                                                    |
| Prometheus, Mimir, VictoriaMetrics | Real-evaluator and ruler acceptance passed with no required skips.                                                                                                                                                                                                                                                                                                          |
| Operator                           | Passed: CRD validation, non-root read-only controller, verified API TLS, shipped RBAC role, SLO and journey reconciliation and clean shutdown.                                                                                                                                                                                                                              |
| Identity                           | Passed with disposable PostgreSQL, signed OIDC fixtures and real OpenLDAP 2.6.10 over TLS.                                                                                                                                                                                                                                                                                  |
| Topology and dependencies          | Passed, including Kubernetes discovery with verified TLS, shipped namespace RBAC, tenant isolation and permission revocation.                                                                                                                                                                                                                                               |
| Collector                          | Scheduling, failover and synthetic workload acceptance passed with no required skips.                                                                                                                                                                                                                                                                                       |
| Go vulnerabilities                 | `govulncheck` v1.9.0: 0 reachable. GO-2026-6859 (`net/http`) was fixed by moving to Go 1.27.4 and `golang.org/x/net` was raised to 0.62.0. One advisory in `golang.org/x/crypto` remains in a required module that no imported code calls; its fix is only an unreleased pseudo-version.                                                                                    |
| npm vulnerabilities                | 0 vulnerabilities with `npm audit --audit-level=high`, the unchanged CI gate. The `picomatch` advisory GHSA-fc5q-39xc-vjpf reported on 2026-11-18 was withdrawn by GitHub the same day, so no exception is needed. |
| Migration conformance              | The importers convert the Sloth getting-started example and three Pyrra Kubernetes examples; converted queries evaluated on a real Prometheus.                                                                                                                                                                                                                              |
| Provider compatibility             | A test pins which new SLO types each provider accepts and the capability flags behind them. Dash0 acceptance is by validator only.                                                                                                                                                                                                                                          |
| Report privacy                     | The intent-evaluation and collector reports contain counts, digests and configuration metadata only: no endpoints, raw model output, user text or credentials.                                                                                                                                                                                                              |

- Not run locally: the Compose playground lifecycle job, because it uses the `nines-playground` project name with `down -v` and fixed ports, which would delete a local playground. CI runs it on a clean runner. Ceph acceptance is not part of CI and was not run.
- Git delivery is tested against in-memory GitHub and GitLab fakes, not live services. Sessions and good-minute SLOs on Dash0 are accepted by validation but not run against a live account.
- Fixed during preparation: the Go standard library advisory, a release-gate rejection of the pinned walkthrough GIF, a token-shaped test string, an unused runtime dependency, lint findings, stale documentation labels, and a Pyrra service that was silently taken from the namespace.
- Fixed on 2026-11-19, after review in the browser:
  - Portal dialogs opened out of frame on a scrolled page, because the dialog adapter's `relative` class overrode the Astryx dialog's `position: fixed`. A test now rejects positioning classes on the dialog.
  - Documentation tables clipped columns that did not fit and broke words mid-letter. They now wrap between words and scroll sideways; no documentation page scrolls sideways at 390 pixels. The provider-support table was reduced to one row per provider.
  - The **SLO type** select uses the same names as badges, filters and documentation, and **Start from a template** offers only templates of the chosen type.
  - The ten open Dependabot updates were applied (see the changelog) and the unused Astryx CLI development dependency was removed. After that: clean `npm ci`, 438 frontend and 37 chart tests, embedded and site builds, `npm audit` 0, lint 0 issues, the race suite with disposable PostgreSQL passed with no required skips, `make check build release-check` (1,397 source files), native smoke, a fresh public-source export with its tests, and `govulncheck` 0 reachable.
- Release artifacts added on 2026-11-19:
  - Windows amd64 and arm64 archives. All four programs cross-compile and `go vet` passes for Windows; the operator is excluded because it runs only in Linux containers. A local build produced a Windows `.zip` with `nines.exe`, `nines-server.exe` and `nines-mcp.exe` and the Windows-only `wincred` license. The CLI's private-configuration check no longer rejects every Windows file and directory, which Go reports as `0666` and `0777`; a unit test covers both cases. The binaries were not run on Windows locally: the candidate workflow now runs the Windows amd64 CLI, including a configuration write, rewrite and read, on a Windows runner.
  - Container images. The server image cross-built for `linux/amd64` on an arm64 Mac and produced an amd64 image. Publishing, signing, provenance and the GHCR package visibility are exercised only by the tagged release workflow and have not run yet. 27 release-script tests cover the new archive inventory, including Windows drive-letter and backslash entries.
- SRE book SLI kinds added on 2026-11-19:
  - Correctness, durability and coverage compile exactly like availability, and freshness exactly like latency; a model test requires identical selectors, and a provider test requires every provider to accept each new type exactly where it accepts its counterpart.
  - Throughput (`badInterval.minGoodEvents`) judges intervals by volume. A test generates the recording rules and evaluates them with Prometheus's own PromQL engine against synthetic series, and requires every interval to match the engine's judgement, for throughput and for the existing good-minute rule. Engine tests cover stalled intervals (bad) and data gaps (unknown).
  - Intents accept the new types, and template matching compares how types compile, so availability- and latency-style goals still find the retyped templates. The deterministic template suite now runs 128 checks across 16 templates.
  - The portal's SLO type select offers every type plus per-customer reporting, with type-specific field wording; YAML for each new type round-trips through the guided form. The CLI validates and generates rules for each new type, and rejects a `badInterval` that sets both judging rules.

## SLI chart clarity and accessibility, 2026-10-26

- The SLI legend now has one measured rolling series and the objective target.
  - Incomplete history uses dashed segments of the same series, with coverage explicitly qualified in the selected value, slider announcement and data table.
  - Interval SLI remains in the selected-interval details.
  - The generic chart also provides a native time-point slider and keyboard-accessible tabular data, distinct burn-window strokes and complete-window violation markers.
  - Adjacent panels share header/body rows; text and readouts can grow without fixed-height clipping.
- All 260 frontend tests across 57 files and the embedded production build passed.
  - Regression coverage includes transitions from incomplete to complete history, missing-data gaps, keyboard endpoints and Tab escape, semantic table headers and full UTC values.
  - Axe-core's WCAG A/AA semantic checks passed for the chart and expanded table; light/dark token checks enforce 4.5:1 text and 3:1 graphical/control contrast, including the tinted input fill.
  - These are component checks, not a complete product conformance certification or a screen-reader/browser matrix.
  - Affected replay, HTTP API and server Go race tests passed; the hosted 42-page documentation build, links, npm audit and public-source preflight passed.
- A separate current-build synthetic demo verified pointer-equivalent keyboard selection, partial-window coverage announcements and the complete 289-row table.
  - At 320 CSS pixels the page and chart panels had no horizontal overflow; at 1440 pixels adjacent charts shared identical header, plotting and panel heights within each row.
  - Both light and dark themes were inspected.
  - The normal Mimir playground was not restarted or modified.
  - A full manual assistive-technology/text-spacing/zoom audit remains outside this component verification.

## Kubernetes discovery and visual dependency editing, 2026-10-26

- The full Go race suite passed 1,052 test cases against a fresh disposable PostgreSQL instance; the required database gate passed without database skips.
  - External-provider/model suites remained skipped in that aggregate run.
  - Separately, `make test-dependencies` passed against the cached, digest-pinned K3s v1.37.1 API and a nonroot, read-only Nines container using a real service-account token and verified API CA.
  - The shipped Role listed only Services, Deployments, StatefulSets, DaemonSets and Ingress in the configured namespace.
  - It denied Secrets, workload writes and access to another namespace.
  - Tenant-denied and disabled discovery returned errors; deleting the RoleBinding made the next preview fail.
  - Previewing as a viewer created no map.
  - Owner apply, saved coordinates, a second revision and stale revision rejection passed.
- Projection checks passed for browser and CLI imports: credential-bearing URLs, unrelated environment values, image names and Secret references did not enter the outbound inventory or discovery result.
  - Limits, aliases, ambiguous identities, forward annotation references, pagination, token rotation, redirect rejection and untrusted TLS were exercised.
  - The preview explicitly identifies configuration candidates and preserves manual edges, SLO references, criticality, observed-source configuration and saved positions when merging.
- The portal passed 273 frontend tests, including keyboard alternatives, automated WCAG semantic checks, sanitized preview requests, tenant cancellation, review invalidation and revision-precondition saves.
  - Browser acceptance exercised resource import, reviewable evidence, adding the candidate graph, node dragging, drawing and removing a link, and reviewed map save.
  - New map positions remained in the saved manifest.
  - A second reviewed edit linked the gateway to its existing SLO, and its measured health appeared in the graph.
  - At a 320-pixel viewport the document stayed within 320 pixels; only the labeled two-dimensional graph regions scrolled horizontally.
  - This verifies the bounded discovery/editor workflow; it does not establish actual application traffic, production-scale discovery or cluster conformance across every Kubernetes distribution.
  - Connected discovery is disabled unless explicitly configured.
  - The normal deployment continues to disable service-account token mounting.
- Hosted documentation now includes a dedicated service-dependencies chapter, CLI examples, annotations, inference limits and optional namespace RBAC setup.
  - The static site and internal links passed.
  - Final GitHub execution and publication remain pending on the committed candidate.

## Retirement and dependency evidence acceptance, 2026-10-27

- Prepared on `release/alpha.3`.
  - These checks cover an uncommitted working tree.
  - They do not establish GitHub CI for a final commit, a clean release artifact or public deployment.

| Final local check                             | Result                                                                                                                |
| --------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| Full Go race suite with disposable PostgreSQL | 1,084 tests/subtests passed, zero failures, no required database skips; 24 opt-in cases skipped in this aggregate run |
| Required upstream fixtures                    | Operator, Prometheus, Mimir and instrumented dependency suites passed separately with no required skips               |
| Portal                                        | 276 tests across 64 files passed; embedded production build passed                                                    |
| Go/Python and workflows                       | Zero Go lint issues; formatting, vet, Python lint, 15 release-script tests and actionlint passed                      |
| Hosted documentation                          | 44-page static build, internal links/fragments and SVG checks passed                                                  |
| Public source                                 | 940-file preflight/export passed; exported CLI/model tests passed                                                     |
| Native binaries                               | CLI, server, MCP and operator built; rebuilt demo smoke passed                                                        |

- The real Prometheus and Mimir retirement fixtures passed the required-test gates.
  - Archival stops Nines collection and evaluation, preserves the original measurement revision and freezes historical reads at the archive horizon.
  - Separate permanent deletion requires exact confirmation, verified owned-rule cleanup and no current journey or map references.
  - Memory/PostgreSQL contracts cover durable audit receipts, reserved identifiers, stale reviews, tenant/role boundaries, concurrent reference creation, late collector results, pending notifications and cleanup recovery after restart and credential rotation.
  - A replacement Kubernetes resource at the same name is rejected by its UID.
  - These checks do not establish multi-process collection or production disaster recovery.
- The complete disposable Kubernetes operator suite passed against the actual API, including outage/finalizer retention and rotating credential-file recovery.
  - Independent critical/warning rules traversed inactive, pending, firing and recovery under one unchanged SLO generation for both Mimir and Prometheus Operator.
  - The latter used the upstream operator's selected owned rule group in a separate disposable Prometheus evaluator; this agentless K3s fixture does not run a Prometheus StatefulSet.
  - Full long-window coverage, owned UID/revision labels and current operator evaluation/output evidence were verified.
  - The nonroot, read-only operator container passed verified API TLS, shipped RBAC, probes, SLO/CUJ reconciliation and clean shutdown checks.
- `make test-topology` passed its required-test gate using three instrumented HTTP services, real outbound requests and a disposable Prometheus.
  - Two observed links matched declared dependencies and exposed bounded sample counts, actual sample timestamps, freshness and explicit critical user journey steps.
  - Pausing the fixture exporter made its evidence stale. Instrumentation coverage remained unknown.
  - The example exports service-graph-shaped counters directly; it is not an OpenTelemetry trace-to-service-graph pipeline.
  - Synthetic service traffic does not prove production topology completeness or causality.
- The portal passed 276 tests across 64 files.
  - Retirement review was inspected at desktop and 320-pixel widths: current required/advisory references were visible and blocked archival, controls wrapped within their panel, and no browser console errors were recorded.
  - The browser exercise inspected the review and did not permanently delete an objective. API/store/provider fixtures exercised application and deletion.
  - Automated semantic/contrast checks and narrow-width inspection do not constitute blanket WCAG certification.
- MCP stdio initialization succeeded and its default tool listing contained 49 read-only tools with no mutation tools.
  - The four-platform preview archives passed checksum/content checks; only the native Darwin/arm64 preview was executed for offline validation and demo startup. Previews explicitly report `cleanCheckout: false` and `published: false`.
  - Later retirement ownership hardening requires rebuilding official archives from the exact clean release candidate.
  - The earlier isolated logical backup/restore rehearsal above remains the deployment recovery evidence; database restart contracts are additional evidence, not another logical restore.
- Impeccable initialization records the maintainer-confirmed scope in `PRODUCT.md` and the code-first choice in `.impeccable/config.json`.
  - It preserves the existing shadcn/ui identity and does not introduce a new visual design system.
  - The user's normal playground was not restarted or reconfigured.
  - No commit, push, tag, issue closure or release publication was performed by this pass.

## Visual journey evidence and replay consent, 2026-10-28

- The full Go race suite passed 1,099 tests/subtests with a disposable PostgreSQL fixture. Affected API, provider, identity, replay, SDK, CLI and server race checks passed after the visual contract changes; final API/SDK/CLI regressions also passed.
- All 282 frontend tests passed. Go vet, Go/Python lint, 20 release-script tests, source publication preflight, the embedded portal build and the 45-page documentation build/link check passed locally. The existing large JavaScript chunk warning remains.
- A synthetic isolated server passed the native CLI capability/list flow. Desktop and 390-pixel mobile inspection verified the image-sharing form and replay consent layout, with no horizontal document overflow. Recording stayed off and no image was submitted.
- Tests cover tenant boundaries, role restrictions, separate capture/sharing consent, stale provider-contract rejection, duplicate request prevention, human review, quota/pause controls, receipt expiry and owner-only permanent replay deletion.
- No real Jev image request was made. Vision accuracy, probability calibration and production provider data-handling acceptance remain unverified; image assessment is experimental and disabled by default. These checks do not constitute a legal or GDPR compliance assessment.

## Headless intent lifecycle, 2026-10-28

- The full Go suite, affected workflow/API/MCP/SDK/CLI race checks, Go vet, Go/Python lint, 20 release-script checks and publication source preflight passed locally. Unconfigured external integration fixtures retain their normal skips.
- The 46-page website build and local link/fragment checks passed.
- The new `TestHeadlessCLIReviewedChangeAndRollback` executes the real Cobra/client/HTTP/tenant/workflow/compiler path without a browser. It verifies measurement confirmation, denial of agent approval, separate approver/applier identities, wrong-digest rejection, retry-safe application/restoration, revisioned rollback and verified audit integrity.
- Status reads were checked for tenant isolation, viewer access, strict query rejection, read-only MCP exposure and conservative handling of missing/failed runtime evidence. Configuration commit does not produce a successful runtime result.
- Telemetry is synthetic. This pass makes no real model calls or production changes and does not replace the separate live Prometheus/Mimir deployment acceptance. Signed outbound webhooks and PR/chat approval adapters are not implemented by this change.

## Headless workflow and consent review, 2026-10-28

- Reviewed status and replay consent boundaries. Regression checks cover missing observations, rejected and unrecognized rollback states, agent replay-ingestion denial, tenant/notice mismatches, and consent reset on tenant switch.
- The affected workflow, API, replay, image adapter, store, MCP, SDK and CLI packages passed race checks. The store, replay and workflow packages also passed against a disposable PostgreSQL 17 container, which was removed after testing.
- The frontend suite passed 286 tests. The portal and documentation builds, documentation link checks, Go/Python lint and `git diff --check` passed locally.
- The image evaluator remains experimental; this review did not send screenshots to Jev, test production provider retention, or establish privacy-law compliance.

## Workflow integration checks, 2026-10-29

- The complete Go suite and golangci-lint passed. The webhook retry and review-artifact tests passed with the race detector against a disposable PostgreSQL container. Signing, tampering, timestamp, tenant isolation and secret serialization are covered by local tests.
- The static website build and link checks passed with 47 documentation pages. Deterministic draft, workflow, template-selection and template evaluation suites passed.
- The opt-in synthetic Jev suite passed 10 of 12 cases. Two request-serving definition-clarity judgments failed the existing threshold; see [System One advice](system-one.md). Generative-model acceptance and production webhook receivers remain unverified in this run. These local checks are not a GitHub CI run.

## SLO discovery and Jev follow-up, 2026-10-29

- Added a source-backed SLO guide, concise LLM documentation index and canonical links for all published pages. The site build checks sitemap coverage, canonical URLs and documentation links in the index; publishing and search-engine indexing were not performed.
- The unchanged Jev question passed 36 of 42 repeated synthetic case runs including six successful negative controls. Trial criteria passed 37 of 42 but consistently failed the agent example and had two invalid responses, so the trial was not adopted. Neither run establishes production reliability; live generative drafting acceptance remains outstanding.
- Mimir bearer/basic authentication and organization isolation were checked in the existing query and rule tests; team-to-Mimir mapping is explicit tenant configuration, not automatic SSO mapping.
