# Upgrading

How to upgrade a Nines installation, and what each release needs from you, newest first. Which releases still receive fixes is in the [support policy](compatibility.md#supported-releases).

## Every upgrade

1. **Read the notes** for every release between yours and the target, below. Each lists what you must change; anything not listed needs nothing.
2. **Back up** the complete PostgreSQL database, the tenant and authentication files and the managed-connection encryption key. See [backup, restore and upgrades](deployment/backup-and-restore.md).
3. **Replace the server**, then the collectors and the operator, with the same release. Database migrations run once when the first server starts, under a lock, and only move forward.
4. **Check** sign-in, `nines status` for an SLO, collection and the generated rules before you rely on it.

- **Skipping releases.** You can upgrade directly from any release listed here, including several releases at once. CI upgrades databases written by every published release from `v0.1.0-alpha.3` on each build.
- **Rolling back.** A server refuses to start against a database a newer release migrated, and names the migration. To roll back, restore the backup from step 2 and start the older release. Rolling back configuration never restores error budget already spent.
- **Verify the download** before installing; the [release notes](release-notes.md#downloads) show how.

## v0.1.0-beta.1

From `v0.1.0-alpha.4` or earlier.

- **Generated alerts no longer carry `nines_revision`**, and gain `service`, `owner`, `runbook_url` and, when the server has a public URL, `slo_url`. Alertmanager routes or silences that matched `nines_revision` should match `nines_slo`, `service` or `owner` instead.
- **Kubernetes probes.** The chart and manifests probe `/livez` for liveness and `/healthz` for readiness. If you copied the manifests, update their probes the same way.
- **Schema migrations run to completion.** Startup no longer gives databases and migrations 60 seconds in total. Each connection attempt times out after 10 seconds (set `connect_timeout` in the database URL to change it), migrations run as long as they need, and the server logs each one. While starting, `/livez` answers and `/healthz` returns 503, so Kubernetes waits for a long migration instead of restarting the pod.
- **Database statements have default limits.** Statements stop after 15 seconds, lock waits after 5 seconds and idle open transactions after 30 seconds; an API request cut off by them returns `503` with `Retry-After: 1`. Migrations are not limited. If a deployment has legitimately slow queries, raise the limit in the database URL, for example `?statement_timeout=60s`.
- **API requests have a 30-second deadline.** A request still running after 30 seconds is cancelled and returns `504` with `Retry-After: 1`; on-demand collection, Git proposals and intent backtests and evidence keep their longer budgets. Set `NINES_REQUEST_TIMEOUT` (for example `45s`) if a deployment needs longer. Request headers are now limited to 32 KiB.
- **Default burn rates follow the SLO window.** When `policies` is omitted, each standard alert spends the workbook's share of the budget for the SLO's own window: 13.44, 5.6 and 1 for the default 28 days instead of the 30-day 14.4, 6 and 1. SLOs saved earlier keep their rates until their YAML is applied again. Policies you wrote yourself do not change.
- **Burn alerts no longer go silent after an edit or a short gap.** Generated interval series are keyed on what they measure, not on the SLO revision, so editing a target, name or policy keeps alerts working. New definitions default `minCoverage` to 0.8 instead of 1, and a new `NinesSLOMeasurementMissing` warning fires when an SLO is not being measured. SLOs saved earlier keep `minCoverage: 1`; re-apply their YAML without it to adopt the new default. Redeploy rules (automatic deployment does this) so they pick up the new labels; alerts already firing restart their `for` timer once.
- **Experimental features are off by default.** If you use Create from a goal, reliability reviews, workflows, agent evidence, session replay, Sloth and Pyrra migration, observed dependency discovery or budget burns, list them in `NINES_FEATURES` (or set it to `all`). A tenant on an experimental telemetry provider (VictoriaMetrics, Datadog, New Relic, Dash0 or Google Cloud) stops startup and names the setting to add.
- **Operator users:** the SLO, journey and binding CRDs serve `nines.dev/v1beta1` only. Apply the transitional CRDs and run the one-time migration Job, as in [upgrade to v1beta1](deployment/operator.md#upgrade-to-v1beta1). `nines operator convert` converts GitOps manifests offline. Do this before moving an existing operator to the Helm chart; see [replacing an alpha operator](deployment/kubernetes.md#the-operator).
- `nines.dev/v1alpha1` YAML keeps working and is stored unchanged; Nines warns where it is used. Convert with `nines export` at your own pace.
- **Budget burns** (experimental, formerly incidents): turn them on with `NINES_FEATURES=burns` (`incidents` still works) and point alert senders at `/api/burns/alerts`. The other `/api/incidents` routes are now `/api/burns`.
- The platform API no longer sets passwords through `users/update`: issue a setup link instead.
- Creating tenants in the console needs the identity service and PostgreSQL. Servers without it keep tenants in configuration only.
- The [Helm chart](deployment/kubernetes.md#install-with-helm) is new and optional; the plain manifests change only their image tags.

## v0.1.0-alpha.4

From `v0.1.0-alpha.3`.

- Container images are now published for each release. To move from a binary to a container, pin the digest from the release notes and keep the same database and files.
- Nothing else needs changing.

## v0.1.0-alpha.3

The first published release; `v0.1.0-alpha.1` and `v0.1.0-alpha.2` were never published. Install it new.
