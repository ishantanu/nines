---
section: Operations and releases
---
- **Nines reports whether it is evaluating.** New metrics count SLO evaluations by data status (`nines.slo.evaluations`), provider queries per connection (`nines.provider.queries`) and rule deployments by outcome (`nines.rules.writes`). The monitoring guide suggests alerts for Nines not evaluating, SLOs with unknown status, failing connections, failing rule deployments and failing alert webhooks.
