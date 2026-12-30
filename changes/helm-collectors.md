---
section: Operations and releases
---
- **Measurement that survives a failed Pod.** The Helm chart's new `collectors.replicas` runs collection and evaluation in separate Pods that take over from each other, spread across nodes and replaced one at a time. The portal, API, rule deployment and notifications stay in the one server Pod. Collectors can also answer health checks, with `-health-addr`.
