---
section: Upgrade notes
---
- **Default burn-rate alerts follow the SLO window.** The standard alerts spend 2%, 5% and 10% of the budget in their long windows, but used the 30-day rates 14.4, 6 and 1 for every window. They now scale to the SLO window, never below 1: 13.44, 5.6 and 1 for the default 28 days. The CLI and portal single-policy defaults scale the same way. SLOs saved earlier keep their rates until their YAML is applied again.
