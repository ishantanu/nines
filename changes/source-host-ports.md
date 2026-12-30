---
section: Accounts and tenants
---
- **Approved telemetry hosts can name a port.** `NINES_SOURCE_HOSTS` and the chart's `connections.allowedHosts` ignored entries such as `prometheus.monitoring.svc:9090`, although the Helm guide used them, so adding the connection was refused. Such an entry now allows exactly that port; a host without a port still allows any.
