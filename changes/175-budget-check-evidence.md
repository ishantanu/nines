---
section: Alerting
---
- **`nines budget --check` tells a refusal from missing evidence.** Exit code 7 still means the error-budget policy does not permit proceeding; exit code 8 now means the evidence is insufficient to decide, as during a new SLO's first window. `--allow-insufficient-evidence` lets those cases pass with a warning while a team adopts the gate. `nines capabilities` lists both codes, and `--agent` errors name them (`budget_policy`, `budget_evidence_insufficient`).
