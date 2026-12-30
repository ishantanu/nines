---
section: Operations and releases
---
- **Separate collectors follow connection changes.** A process started with `-process-role=collector` read saved telemetry connections only at startup, so SLOs on a connection added in the portal were not measured, and a replaced credential kept being used, until it restarted. It now loads them before each job.
