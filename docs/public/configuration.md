# Configuration

See the [deployment guides](deployment.md) for container, Linux, Kubernetes, identity and recovery setup.

## Demo and persistent server

- `go run ./cmd/server -demo` binds to loopback by default.
  - It uses synthetic in-memory data and disables external integrations.
  - Its `admin` / `admin` UI sign-in does not protect an API deployment. Keep it local.
- For a persistent single tenant, set `DATABASE_URL` and a random `API_TOKEN` of at least 24 characters.
  - Compose reads `.env`; a native process reads only its inherited environment.
  - Use a URL-safe PostgreSQL password in the Compose example because it is interpolated into a connection URL.
  - Back up the volume before changing or upgrading data handling.
  - Nines does not promise zero-downtime upgrades yet.
  - Every database connection limits a statement to 15 seconds (`statement_timeout`), a lock wait to 5 seconds (`lock_timeout`) and an idle open transaction to 30 seconds (`idle_in_transaction_session_timeout`), so a runaway query cannot hold one of a tenant's few connections. Set a parameter of the same name in `DATABASE_URL` to change one, for example `?statement_timeout=60s`. Schema migrations and tenant deletion run without these limits. A request cut off by them returns `503` with `Retry-After: 1`.
  - Each API request has a 30-second deadline; set `NINES_REQUEST_TIMEOUT` (a duration from `1s` to under `3m`, such as `45s`) to change it. At the deadline, the request's database statements and provider calls are cancelled, the request returns `504` with `Retry-After: 1`, and the server logs the route. Routes that deliberately take longer keep their own budgets: on-demand collection (about 2 minutes), Git proposals, intent backtests and intent evidence. Request headers are limited to 32 KiB.
- Set `PROMETHEUS_URL` and optionally `PROMETHEUS_BEARER_TOKEN`, or use `MIMIR_URL`, `MIMIR_TENANT_ID` and optional Mimir authentication.
  - Do not configure both legacy primary provider modes. Sources and rule destinations are administrator-owned.
  - Configure actual metrics and selectors explicitly; the platform does not invent instrumentation.

## Tenant boundaries

- Use `TENANTS_FILE` or `-tenants-file` with `examples/tenants.yaml` for multiple workspaces. Give every tenant independent storage/source configuration.
  - Clients select an authorized tenant with `X-Nines-Tenant`.
  - The server fixes provider credentials and Mimir organization headers; resources and model output cannot override them.
  - Up to 20 named connections plus a primary source are supported per tenant.
- Owners administer tenant access and deployment.
  - Editors can change definitions; viewers read; agent roles prepare bounded proposals within their allowed surface.
  - Do not issue an owner token to an agent to bypass approval restrictions.
  - Project/service labels do not grant access to another tenant.

## Identity and CLI login

- The browser sign-in page is `/login`.
  - Workspace pages use `/tenants/<tenant>/<page>` and can be bookmarked or reloaded.
  - See [portal URLs and browser sessions](deployment/identity-and-tenants.md#portal-urls-and-browser-sessions) for reverse-proxy paths, safe sign-in return handling and credential storage.
- Set `AUTH_CONFIG_FILE` or `-auth-file` using `examples/auth.yaml`. Use HTTPS for `publicURL` outside loopback.
  - OIDC providers use discovery, signed ID tokens, state, nonce and PKCE.
  - LDAP supports configured TLS/StartTLS trust. `examples/auth-entra.yaml` shows Microsoft Entra ID OIDC and explicit group/app-role mapping.
  - Native SAML, SCIM and directory synchronization are not implemented; a SAML upstream needs an OIDC broker.
- Authentication alone grants no tenant access.
  - Direct membership, teams and current verified SSO evidence determine the role on each request.
  - OIDC claim freshness limits bound stale upstream grants; this is not continuous access evaluation.
  - Configure a recovery owner and keep provider IDs stable.
- The CLI reads `NINES_API_KEY`, with `API_TOKEN` as an alias.
  - Browser login issues a short-lived single-tenant Nines credential, not an identity-provider token.
  - It reuses the configured provider and current roles. See [CLI authentication and storage](../cli.md).

## Optional outbound integrations

- `ALERT_WEBHOOK_URL` enables at-least-once delivery of alert transitions.
  - Deduplicate the stable event ID at the receiver.
  - Configure standard `OTEL_*` variables to export server telemetry; see [monitor Nines itself](deployment/monitoring.md).
  - Browser OTLP settings are build-time `VITE_*` configuration and are empty by default.
  - Do not put a private server credential in browser configuration.
- Models are optional.
  - Intent/review model calls require explicit workflow consent and trusted provider configuration.
  - The first-release core does not require OpenAI, Anthropic, Gemini or a local model.
  - Review destinations and data sharing before enabling any of them.
  - The [intent evaluation guide](intent-evaluations.md) documents provider/key variables, local Ollama and vLLM endpoints, repeatable checks and measured model limitations.
- Optional [Git delivery](git-delivery.md) uses a tenant `gitOps` block and a credential environment variable. It opens a pull or merge request on GitHub or GitLab for a reviewed SLO or journey and never applies, merges or deploys.
- Optional [System One advice with Jev](system-one.md) uses a separate tenant `systemOne` configuration and per-run `systemOneConsent`.
  - A Jev key alone enables no calls.
  - Guided preparation can use this advisory assessment without a generative model.

## Platform administrators

- Configure exact provider/subject identities under authentication `platformAdmins` to enable the [admin console](platform-administration.md).
  - Platform administration is separate from tenant ownership and does not grant implicit tenant data access.
  - The console manages users, direct memberships, session revocation and per-tenant Jev request policies with an independent platform audit trail.

## Local users

- A configured `local` provider enables server-authenticated username/password sign-in alongside OIDC/LDAP and API credentials. See `examples/auth-local.yaml`.
  - Bootstrap passwords come from environment variables, are hashed with bcrypt cost 12, and are seeded only when absent.
  - Passwords require 12–72 bytes and are never returned by APIs.
  - The loopback playground explicitly enables `allowDemoCredentials` for its `admin` / `admin` bootstrap account only; remote public URLs and other short passwords are rejected.
  - Changing a password increments the session epoch, revoking existing browser and CLI sessions.
  - Configure HTTPS outside loopback and retain a recovery owner.
- Tenant owners use **Access control → Users** to create local identities and tenant membership, edit profiles/passwords, change roles and remove tenant access. External-provider passwords remain with that provider.
  - Shared local profile/password edits require ownership of every tenant the user can access; last-owner protections and revision checks apply.
  - Usernames are unique per local provider across the server.
  - The API does not delete a shared global identity when removing one tenant membership.

## Managed telemetry connections

- Set `NINES_FEATURES` (or `-features`) to turn on experimental features, for example `NINES_FEATURES=create-from-goal,session-replay` or `all`. Without it the server offers only the beta features. See [feature maturity](maturity.md#turn-on-experimental-features).
- Set `NINES_SOURCE_HOSTS` to a comma-separated list of exact approved hosts, such as `prometheus.internal:9090`, to enable **Telemetry connections → Add telemetry connection** for tenant owners.
  - A host with a port allows only that port; without one, any port.
  - Set a private base64 32-byte `NINES_SOURCE_ENCRYPTION_KEY` to permit bearer credentials; keep it outside source control and back it up separately from the database.
  - The encrypted tokens are never included in GET responses.
  - Leaving a token blank on edit preserves it; clearing it is explicit.
  - Changing the query or ruler address needs the credentials again. A saved credential is only sent to the address it was entered for.
  - Managed sources are stored in the tenant's PostgreSQL schema and restored on startup.
- Mimir organization IDs must already be authorized by the tenant's trusted YAML source configuration.
  - Clients cannot select an arbitrary upstream organization.
  - Managed Prometheus rule files use only `NINES_MANAGED_RULE_DIRECTORY`; callers cannot choose filesystem paths. Rule namespaces are server-assigned.
  - Configure a shared mount, `rule_files` and a reload mechanism as described in the metrics guide. The playground includes that mechanism.
- YAML-configured sources remain read-only through HTTP.
  - Managed identity edits/deletions are refused while referenced by SLOs or measurement bindings.
  - Credential rotation is allowed without changing dataset identity.
  - Run one server. [Separate collectors](deployment/collectors.md) load saved connections before each job, so they follow changes without a restart.
  - Keep the host/org policy and encryption key available across restarts; changing them can prevent persisted connections from loading.
- Changing or deleting a connection does not retire previously deployed external rule groups.
  - Before moving an SLO to another connection, retire its old rules using the configured backend and verify they are no longer evaluating.
  - Connection deletion is blocked while an SLO or measurement binding still references it.

## Links to logs, traces and dashboards

Each telemetry connection can carry up to six links to your own tools, such as a Grafana dashboard or a log search. They show on every SLO that uses the connection, filled in for the last hour, and on its [budget burns](budget-burns.md#links-and-action-items), filled in for the burn. Nines builds the links; it never reads, proxies or stores what they open.

Owners set them under **Telemetry connections → Edit telemetry connection → Logs, traces and dashboards**. For a connection in the tenant file, use `links`:

```yaml
source:
  kind: prometheus
  url: http://prometheus:9090
  links:
    - name: Dashboard
      url: https://grafana.example.com/d/api?var-service=${service}&from=${from}&to=${to}
    - name: Logs
      url: https://logs.example.com/search?team=${label.team}&start=${from.iso}&end=${to.iso}
```

| Placeholder | Value |
| --- | --- |
| `${service}`, `${project}`, `${slo}`, `${tenant}` | The SLO's service, project and ID, and the tenant ID |
| `${label.NAME}` | The SLO's label `NAME` |
| `${from}`, `${to}` | The time range in Unix milliseconds, as Grafana uses |
| `${from.seconds}`, `${to.seconds}` | The time range in Unix seconds |
| `${from.iso}`, `${to.iso}` | The time range as `2026-01-02T03:04:05Z` |

- URLs must use HTTPS, and placeholders may only come after the host name, so an SLO cannot change where a link goes.
- Do not put a credential in a URL: everyone who can read the SLO sees it. Nines refuses user names, passwords and common credential parameters such as `api_key` and `token`.
- Values are percent-encoded. When an SLO has no value for a placeholder, or its value contains quotes, backslashes or braces, the link is left out and the page says what it needs.
- Read them with `nines links ID` (add `--from` and `--to` for another range), `GET /api/slos/{id}/evidence-links`, the Go client's `EvidenceLinks`, or the `slo_evidence_links` MCP tool.

## Automatic rule delivery

- `rules.autoDeploy: true` is an owner opt-in per static or managed source.
  - Direct Prometheus sources additionally require `rules.reload: true`, a writable/shared `rules.directory`, a matching Prometheus `rule_files` mount and lifecycle enablement. Mimir uses its pinned ruler URL/namespace/organization.
  - Portal operator mode can publish automatically too.
  - The managed source API accepts `autoDeploy`; the portal exposes the same setting. Existing non-playground sources default to manual.
  - Read [automatic rules](deployment/automatic-rules.md) for retries, pause/resume, status and deployment limits.

## Extension catalogs

- An administrator can provide `nines-server -extension-lock /etc/nines/extensions.lock.yaml` for a shared catalog, or `sloExtensionLock` in individual tenant configurations for private catalogs.
  - Relative tenant lock paths resolve against the tenant configuration file. These options cannot be combined.
  - Only pinned local artifacts load at startup; corrupted/missing content fails startup, and no registry is contacted by rendering.
  - See [SLO extensions](slo-extensions.md) for installation, read-only deployment mounts and upgrades.
