# Changelog fragments

Add one file here per pull request instead of editing `CHANGELOG.md`, so pull requests never conflict over it.

- Name it after the change, such as `157-alerts-role.md`.
- Start with the section it belongs to, then one bullet:

  ```markdown
  ---
  section: Alerting
  ---
  - **An `alerts` role for alert senders.** A server token or service account with the `alerts` role may only send alerts.
  ```

- Sections, in changelog order: Upgrade notes, Accounts and tenants, Definitions, Alerting, Experimental, Operations and releases, Portal, Testing and CI, Dependencies.
- `python3 scripts/release/changelog.py check` validates the fragments; CI runs it.
- When a release is tagged, `python3 scripts/release/changelog.py release vX.Y.Z` moves the fragments into that version's sections of `CHANGELOG.md` and deletes them.
