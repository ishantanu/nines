---
section: Upgrade notes
---
- **Long schema migrations no longer crash-loop the server.** Opening databases and applying migrations shared one 60-second startup deadline, so a slow migration on a large database rolled back and the server restarted forever. Migrations now run to completion and log each step, each database connection attempt has its own 10-second timeout, and the server answers `/livez` while it starts, with `/healthz` returning 503 until it is ready.
