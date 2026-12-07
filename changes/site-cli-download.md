---
section: Operations and releases
---
- **The website's offline CLI example downloads the release.** It fetches the archive for the reader's platform, checks it against `SHA256SUMS` and runs the bundled examples, with no Go toolchain. The version follows the Helm chart's `appVersion`. The workflow step tabs also put a space between each number and its label.
