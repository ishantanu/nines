---
section: Definitions
---
- **Re-applying an exported dependency map no longer reports a change.** A map that left out `dependencies` or a service's `sloRefs` was exported with empty lists, and planning that export reported an update. Omitted and empty lists are now the same, including for maps saved by earlier releases.
