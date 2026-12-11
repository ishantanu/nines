# Release checklist

The release goal is one reproducible path from a clean clone to a working local SLO/CUJ workspace, plus deterministic offline CLI use.

- Freeze feature expansion while correcting release failures.
- Keep experimental capabilities documented without promoting them to supported production behavior.

## Release gates

- [x] Project license chosen: Apache-2.0.
- [x] Product README and focused public setup/operation documentation.
- [x] Source export excludes the parent directory, local profiles, binaries, recordings and historical lab evidence by construction.
- [x] Candidate workflow definitions for frontend, race/database checks, live disposable Mimir, container build and cross-platform artifact preparation.
- [x] Select `ishantanu/nines` and use `github.com/ishantanu/nines` consistently for the Go module and imports.
- [ ] Review the exported source and dependency notices; run current vulnerability scans and resolve blocking findings.
- [ ] Run the committed workflows successfully in the actual repository; record run links and the exact candidate commit.
- [ ] Verify clean install/demo, persistent container startup, auth configuration, source queries, reviewed rule deployment and restore on the candidate.
- [ ] Enable branch protections, secret scanning and private vulnerability reporting; confirm maintainer contact.
- [ ] Review candidate assets, checksums, dependency inventory and release notes, then explicitly publish the prerelease.
- [ ] List every new deprecation and removal under **Deprecations** in the release notes, matching the [compatibility policy](compatibility.md) table; the notes script refuses notes without that section.
- The [local verification record](verification.md) records completed checks and limitations.
  - These checkboxes track implemented release preparation, not GitHub execution results. The public source repository is `ishantanu/nines`.
  - The manual candidate workflow never creates tags or releases.
  - The release tag workflow prepares a draft prerelease for maintainer review; publication remains explicit.

## Source export

```sh
make public-source
# Review dist/public-source/ and dist/public-source-manifest.json.
```

- Only the platform's allowed source/configuration trees, focused public docs and release files are copied. `.git`, `.env`, node_modules, binaries, editor profiles, parent analysis files and historical evidence are excluded.
  - The export refuses symlinks, private absolute paths, common credential markers and broken local documentation links.
  - This is a bounded preflight, not a complete secret or provenance audit; manual review remains mandatory.
- The existing Nines checkout can be committed directly after reviewing its staged and unstaged changes.
  - The export is an optional clean-source review artifact; do not initialize another Git repository inside this checkout. Preserve third-party notices.
  - The selected repository is `ishantanu/nines`; the Go module and SDK examples use `github.com/ishantanu/nines`.

## Candidate assets

- `make release VERSION=v0.1.0-beta.1` prepares archives for the selected build targets; it does not publish anything.
  - Override `RELEASE_TARGETS` for a smaller local proof.
  - The builder requires a version, collects dependency notices, includes CLI/server/MCP/operator binaries and emits SHA-256 checksums and build metadata.
  - The operator is included, with executable/archive checks and a container recipe for extracted Linux archives.
  - Operator CRDs, namespaced deployment and Kustomize resources ship alongside the binaries.
  - The server container includes application and dependency notices under `/licenses/`.
- The manual GitHub candidate workflow builds and uploads reviewable artifacts with read-only repository permissions.
  - It neither creates a tag nor publishes a GitHub release.
  - A maintainer reviews the exact commit, all release gates and assets before taking the final publication step.
  - Public SDK installation requires the selected repository and version to be published.

## Tag-based releases

- After merging the release workflow into `main`, wait for a successful **CI** run on the exact commit you intend to release. Tags such as `v0.1.0-beta.1` trigger **Release**. The workflow accepts only numbered alpha or beta tags, such as `v0.1.0-alpha.4` or `v0.1.0-beta.1`, on commits reachable from `main` with successful main-branch CI.

```sh
git fetch origin --tags
git tag -s v0.1.0-beta.1 <tested-main-commit> -m "Nines v0.1.0-beta.1"
git push origin v0.1.0-beta.1
```

- Choose the next unused version; never move a published version tag.
  - Tag signing uses your local Git signing configuration.
  - If CI is still running when the tag is pushed, validation fails with an explanation; rerun the workflow after CI succeeds.
- Before tagging, fold the changelog fragments into the release: `python3 scripts/release/changelog.py release vX.Y.Z` moves each `changes/*.md` entry into that version's sections of `CHANGELOG.md` and deletes the fragment. Review the result and commit it with the preparation PR.
- Before tagging, update `deploy/kubernetes/deployment.yaml` and `deploy/operator/operator.yaml` to the new version's `ghcr.io/ishantanu/...` image tags, and `charts/nines/Chart.yaml` to the new `version` (without the `v`) and `appVersion`. Validation refuses a tag whose manifests or chart reference another version.
- The workflow reuses the candidate builder to prepare Linux, macOS and Windows archives for amd64 and arm64.
  - Linux and macOS `.tar.gz` archives contain the CLI, server, MCP adapter and Kubernetes operator; Windows `.zip` archives contain the CLI, server and MCP adapter as `.exe` files. All include examples, docs and dependency licenses. `SHA256SUMS` covers all archives and `build.json`; the manifest identifies the exact version, commit and targets.
  - The workflow verifies metadata, archive inventory and checksums, smoke-tests the Linux amd64 CLI and server, and runs the Windows amd64 CLI on a Windows runner, including a configuration write and read.
  - Other architectures are cross-built, not run by those smoke tests.
- The **images** job builds `ghcr.io/ishantanu/nines` and `ghcr.io/ishantanu/nines-operator` for `linux/amd64` and `linux/arm64` from the same commit.
  - It smoke-tests the amd64 server image before pushing, pushes only the version tag (never `latest`), signs both digests with keyless Cosign and verifies the signatures, and records GitHub build provenance and an SBOM.
  - It needs `packages: write`, `id-token: write` and `attestations: write`, granted to that job only.
  - The first push creates each package as **private**. Once, after the first release, open each package's settings on GitHub and set its visibility to **Public**, so `docker pull` works without signing in.
  - The draft release notes end with both image digests.
- The **chart** job packages `charts/nines` with the image digests just published, pushes it to `oci://ghcr.io/ishantanu/charts/nines` and signs it with keyless Cosign. The draft notes add the install command and the chart digest. Like the images, the chart package starts **private**; make it public once after the first release that publishes it.
- Only the final draft job receives release-write permission.
  - It creates a **draft prerelease**, not a public announcement.
  - Review the assets, release notes and checksums in GitHub Releases, then publish the draft when satisfied.
  - Before drafting, it writes an SPDX SBOM for each archive with Syft, records GitHub build provenance for the archives, SBOMs, `SHA256SUMS` and `build.json`, and signs each archive, SBOM and `SHA256SUMS` with keyless Cosign, verifying every `.sigstore.json` bundle against the release workflow's identity. It needs `id-token: write` and `attestations: write` for that.
  - Reruns may refresh a draft for the same commit; they refuse to overwrite published releases or drafts for another commit.
  - The binaries are not Windows code-signed or Apple-notarized: that needs a publisher certificate and an Apple developer account, which the project does not have. On macOS, people approve the downloaded binaries once under Privacy & Security.
- For an unpublished preview before tagging, manually run **Prepare release candidate** with the desired version. Its artifacts remain attached to the workflow run; it does not create a Git tag or release.

## Before the first push

From a clean checkout with Go 1.27.5, Node 24, Python 3 and Docker Compose:

```sh
npm ci --prefix web --no-audit --no-fund
npm test --prefix web
npm run build --prefix web
go test ./...
make check build release-check
npm run build:site --prefix web
python3 scripts/site/check.py
python3 scripts/release/source.py --publication
```

- Run the [integration playground verifier](deployment/playground.md) for collection, managed users/sources, both severity policies and recovery.
  - Review `git status`, the final diff and dependency notices; do not stage `.env`, generated binaries or local evidence.
  - Commit with your configured signing key, push to `ishantanu/nines`, and inspect the CI and Pages runs before tagging a release.
  - See the [local verification record](verification.md) for the checks already performed and their limits.

## Beta.1 preparation

- The next release is `v0.1.0-beta.1`, the first beta: the Beta milestone is complete and the [compatibility and deprecation policy](compatibility.md) applies from it. `v0.1.0-alpha.4` is published; never move or reuse it.
  - The [release notes](release-notes.md) describe this release, its upgrade notes, deprecations and experimental boundaries.
  - The preparation PR updates the image tags in `deploy/`, the chart version, the OpenAPI contract version and the changelog.
- Before tagging, merge the preparation PR, require green CI on that exact main commit, and confirm the Product site build.
- Rehearse an upgrade from `v0.1.0-alpha.4`: CI's upgrade test covers the database, and the operator test covers the v1beta1 CRD migration.
  - On a clean Prometheus and Mimir deployment, verify sign-in, CLI reads, collection, automatic recording and burn rules, and their current runtime output.
  - Install the chart from the checkout on a disposable cluster (`make test-helm`).
  - Run the alerting path on a disposable cluster (`make test-alerting`): a portal SLO, the operator container, Prometheus Operator, Alertmanager and a burn in Nines.
  - Never run destructive verifiers against a user's normal playground.

After the tested commit is merged, create the tag:

```sh
git fetch origin --tags
git tag -s v0.1.0-beta.1 <tested-main-commit> -m "Nines v0.1.0-beta.1"
git push origin v0.1.0-beta.1
```

- The Release workflow prepares a draft.
  - Verify its exact-commit `build.json`, all archives, `SHA256SUMS` and their signatures (the commands in the [release notes](release-notes.md)), the image and chart digests, and smoke-test the locally runnable archive, then review and publish that draft.
  - After publishing, make the chart package public once, and add `v0.1.0-beta.1` to the version list in `integration/upgrade/run.sh` so later builds keep upgrading it.
  - Notarization remains unavailable.
