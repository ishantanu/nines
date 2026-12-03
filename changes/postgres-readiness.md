---
section: Testing and CI
---
- **Disposable PostgreSQL fixtures wait for the real server.** The collector, identity and upgrade checks now test readiness over TCP, so they no longer start while the image restarts after initialisation, and the collector check prints the database log if PostgreSQL never becomes ready.
