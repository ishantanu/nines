---
section: Testing and CI
---
- **`make verify` checks dependencies too.** A new `make check-dependencies` runs the known-vulnerability scans for Go and npm and checks that every dependency the release images ship has a reviewed license notice, so these failures appear before committing instead of in CI or the container build. CI's test job runs the same target.
