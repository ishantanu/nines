---
section: Upgrade notes
---
- **Replicas starting together on an empty database no longer fail or hang.** Components migrating at once could race to create the shared migration record and fail, and a failed migration left the server waiting forever instead of exiting with the error. The upgrade test now also covers earlier revisions, a local account and the access audit, and every component's migrations.
