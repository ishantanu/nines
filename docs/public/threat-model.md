# Threat model

This page says what Nines protects, whom it trusts, which attacks it is built to stop, and what remains yours to handle. It covers the beta features; [experimental features](maturity.md) that send data elsewhere are listed under [outbound requests](#outbound-requests).

It is the maintainers' own review of the code, not a penetration test. Report a gap privately, as [SECURITY.md](https://github.com/ishantanu/nines/blob/main/SECURITY.md) explains.

## What is protected

- **Tenant data:** objectives, journeys, measurements, error budgets, alerts, reviews and audit history.
- **Credentials:** provider tokens, sign-in sessions, API and CLI tokens, webhook signing keys and the encryption key for saved credentials.
- **Changes to production monitoring:** recording and alert rules, native SLOs and Kubernetes resources that Nines writes.
- **The record of who did what:** a change that cannot be audited is refused.

## Who is trusted

| Who                            | Trusted to                                                    | Not trusted to                                                    |
| ------------------------------ | ------------------------------------------------------------- | ----------------------------------------------------------------- |
| Server administrator           | Everything: configuration, secrets, the database and the host | —                                                                 |
| Platform administrator         | Manage users, memberships and sessions for the whole server   | Read tenant data without being a member                           |
| Tenant owner                   | Manage one tenant's people, connections and definitions       | Reach another tenant, an unapproved host or a saved credential    |
| Other tenant members           | What their role allows in that tenant                         | Anything their role does not list                                 |
| Models, agents and tool output | Suggest changes                                               | Choose credentials or tenants, approve their own proposals        |
| Telemetry providers            | Answer queries                                                | Redirect Nines to another address or return unlimited data        |
| Anyone else on the network     | Sign in                                                       | Anything but the portal's static files, health checks and sign-in |

## Authentication

- **Stolen database:** sessions and tokens are random and stored only as hashes. Local passwords use bcrypt.
- **Password guessing:** each client address gets a short burst of attempts and then one every few seconds. Unknown users take as long as known ones.
- **Forged requests from another site:** browser changes need a token tied to the session and a matching origin. Session cookies are hidden from scripts, and limited to the exact host over HTTPS.
- **Tampered single sign-on:** OIDC sign-in checks state and nonce and uses PKCE.
- **Lingering access:** a password change or a platform administrator's revocation ends that user's existing sessions.
- **Accidental exposure:** the server refuses to listen beyond loopback without authentication configured.

What remains:

- The sign-in limit uses the address that connects to Nines. Behind a reverse proxy every user shares one limit, so add a per-client limit at the proxy.
- Nines does not terminate TLS. Without HTTPS in front of it, passwords and tokens cross the network in clear text.
- Anyone holding a token has its access until it expires, is revoked or is changed.

## Roles

- A test lists every API route with the roles that may use it, calls each one as every role, and fails when a route is missing from the list.
- An agent cannot approve or apply a proposal. One owner or editor approves it, and a different one applies it.
- The last owner of a tenant cannot be removed or demoted.

What remains: owners and editors can also change definitions directly, without a second person. Every change is audited; the experimental [audit archive](deployment/audit-archive.md) keeps a copy outside Nines.

## Tenant isolation

- The tenant comes from the signed-in identity's memberships. Asking for another tenant is refused, and so are requests with two tenant or authorization headers.
- With PostgreSQL, each tenant has its own schema.
- Upstream routes, such as a Mimir organization or a vendor account, are fixed in server configuration. A tenant cannot pick another tenant's.
- A test calls every tenant route with another tenant's credentials.

What remains: all tenants share one server process and one database role. Isolation is enforced by Nines, not by PostgreSQL permissions, so a remote code execution flaw would expose every tenant. Run separate servers and databases for groups that must not share that risk.

## Provider credentials

- Credentials saved in the portal are encrypted with AES-256-GCM, tied to their tenant and connection, and never returned by the API.
- A saved credential goes only to the address it was entered for. Changing the address needs it again.
- Credentials in server configuration are named by environment variable or file, not written into tenant YAML that others can read.

What remains:

- The encryption key and the database together reveal every saved credential. Keep the key elsewhere and back it up separately.
- A connection to an `http://` address sends its credential in clear text. Use `https://` outside a private network.
- Nines uses whatever access the credential has. Give it read-only access unless you publish through it.

## Outbound requests

- Owners can add connections only to hosts listed in `NINES_SOURCE_HOSTS`. The list is empty by default, which turns this off.
- Links to logs, traces and dashboards are opened by a person's browser, never by the server. Only owners set them. They must use HTTPS, carry no credential, and keep a fixed host whatever the SLO's labels say.
- Nines does not follow redirects from providers, webhooks or identity providers, so a response cannot move a request or its credential elsewhere.
- Outbound requests have time limits, and provider responses have size limits.
- Workflow webhooks need HTTPS outside loopback and are signed, so receivers can reject forged or old events.

What remains:

- The host list is shared by every tenant and does not fix the scheme. A host listed without a port allows every port on it, so add the port, such as `prometheus.internal:9090`, and list only telemetry backends.
- Nines trusts DNS for listed hosts. Restrict outbound traffic with a firewall or Kubernetes network policy if an attacker might control those names.
- Model providers, native publishing, Git delivery and telemetry export send tenant content to services you configure. They are off until you do.

## Kubernetes operator

- The operator's role covers one namespace: Nines resources, `PrometheusRule` objects and its own lease. It cannot read secrets.
- Its namespace, tenant and sources are fixed when it starts. A resource cannot select others.
- Publishing from the portal is optional and adds only the right to manage `ServiceLevelObjective` resources.
- The containers run without root, with a read-only filesystem and no added capabilities.

What remains:

- Kubernetes cannot limit the role to rules Nines created, so a compromised operator could change any `PrometheusRule` in its namespace. Give Nines a namespace of its own if that matters.
- Anyone who can create Nines resources in that namespace can create alert and recording rules through the operator. Treat that Kubernetes permission as permission to change alerting.
- The one-time resource migration uses a cluster-wide role. Delete it when the migration finishes.

## Not covered

- Someone who controls the server's host, configuration, database or cluster.
- Flooding the server with traffic. Request sizes, queries and sign-in are bounded, but put a rate limit in front of a public server.
- Flaws in Prometheus, Mimir, PostgreSQL, your identity provider or a vendor's API.

## Checklist for a shared server

- Put HTTPS and a per-client rate limit in front of Nines.
- Use single sign-on, and keep one local owner for recovery.
- List only telemetry backends in `NINES_SOURCE_HOSTS`, with their ports.
- Store `NINES_SOURCE_ENCRYPTION_KEY` in a secret manager, apart from database backups.
- Give each provider credential the least access that works.
- Allow outbound traffic only to the services you use.

## Related guides

- [Server configuration](configuration.md)
- [Platform administration](platform-administration.md)
- [Remote MCP threat model](remote-mcp.md#threat-model-and-operations)
- [Approvals, audit and rollback](intent-governance.md)
