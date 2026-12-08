---
section: Operations and releases
---
- **SLOs published through the operator no longer show stale evidence after two minutes.** The portal treated the Ready condition's `lastTransitionTime` as a heartbeat, but it only changes when Ready does, so every healthy published SLO read "operator evidence is stale" two minutes after publishing. Freshness now comes from the evaluation the operator refreshes on every pass. `make test-alerting` checks the whole alerting path on kind: portal, operator container, Prometheus Operator, Alertmanager and a burn in Nines.
