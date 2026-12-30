# Security

Nines is in beta. Security fixes go to the latest prerelease only, and are not backported; from `v1.0.0`, the latest minor release and, for 6 months after its successor, the previous one receive them. See [supported releases](docs/public/compatibility.md#supported-releases).

Report vulnerabilities privately through the repository's **Security → Report a vulnerability** channel. Do not include credentials, tenant data, session replay events, raw provider responses or exploit details in a public issue.

Tenant isolation, role bypasses, leaked credentials, unsafe provider routing and untrusted model/tool execution are security issues. State the affected version, deployment mode, prerequisites and a minimal synthetic reproduction. The [threat model](docs/public/threat-model.md) says what Nines defends against and what it leaves to you.

## What to expect

- **Within 7 days:** we acknowledge your report.
- **Within 14 days:** we tell you whether we can confirm it and how serious we think it is.
- **Fix:** the date is decided case by case, depending on severity and the risk of the change. Please keep the report private until a fix is released.
- There is no bug bounty.

## Running Nines safely

Deploy evaluation servers behind HTTPS and an appropriately configured authentication boundary. Keep the synthetic demo on loopback. Treat recording exports as sensitive even when masking is enabled. Model calls and telemetry exporters are operator-configured outbound integrations; review their destinations before enabling them.
