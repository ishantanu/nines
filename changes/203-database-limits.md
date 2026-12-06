---
section: Upgrade notes
---
- **Database statements have default limits.** Every connection limits a statement to 15 seconds, a lock wait to 5 seconds and an idle open transaction to 30 seconds, so a runaway query or abandoned transaction cannot hold one of a tenant's few connections. Schema migrations and tenant deletion run without them. An API request cut off by a limit returns `503` with `Retry-After: 1` instead of `500`. Raise a limit with a parameter of the same name in the database URL, such as `?statement_timeout=60s`.
