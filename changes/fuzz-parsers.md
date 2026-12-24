---
section: Testing and CI
---
- **Fuzz tests for definitions, queries, imports and API requests.** `make test-fuzz` searches for YAML definitions, PromQL and provider queries, Sloth and Pyrra files, and API request bodies that crash Nines or make it answer with an internal error. CI runs it for a bounded time on every code change.
