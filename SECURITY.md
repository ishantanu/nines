# Security

Nines is in beta. Security fixes go to the latest prerelease only, and are not backported; from `v1.0.0`, the latest minor release and, for 6 months after its successor, the previous one receive them. See [supported releases](docs/public/compatibility.md#supported-releases).

Report vulnerabilities privately through the repository's **Security → Report a vulnerability** channel. Do not include credentials, tenant data, session replay events, raw provider responses or exploit details in a public issue.

Tenant isolation, role bypasses, leaked credentials, unsafe provider routing and untrusted model/tool execution are security issues. State the affected version, deployment mode, prerequisites and a minimal synthetic reproduction. There is no response-time or bounty commitment at this stage.

Deploy evaluation servers behind HTTPS and an appropriately configured authentication boundary. Keep the synthetic demo on loopback. Treat recording exports as sensitive even when masking is enabled. Model calls and telemetry exporters are operator-configured outbound integrations; review their destinations before enabling them.
