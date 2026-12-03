---
section: Testing and CI
---
- **Changelog fragments.** Pull requests describe their change in `changes/<name>.md` instead of editing `CHANGELOG.md`, so they no longer conflict with each other; `scripts/release/changelog.py release` folds the fragments into the version's sections when a release is tagged, and CI validates them.
