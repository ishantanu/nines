---
section: Upgrade notes
---
- **API requests have a 30-second deadline.** At the deadline the request's database statements and provider calls are cancelled, the request returns `504` with `Retry-After: 1`, and the server logs the route, instead of the work running on after the client has gone. On-demand collection, Git proposals and intent backtests and evidence keep their own longer budgets. `NINES_REQUEST_TIMEOUT` changes the default, and request headers are limited to 32 KiB.
