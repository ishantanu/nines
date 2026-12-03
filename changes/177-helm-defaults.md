---
section: Operations and releases
---
- **Helm chart: GitOps, features, https and a Prometheus Operator preset.** `credentials.generate: false` with `credentials.existingSecret` makes GitOps renderers fail instead of generating a new encryption key on every sync. A `features` value sets `NINES_FEATURES`. An ingress defaults the public URL to https even without a TLS Secret (`ingress.plainHTTP` opts out). `examples/prometheus-operator.yaml` is a values file that ends with burn alerts deployed as `PrometheusRule` resources. Upgrades pass a values file instead of `--reuse-values`.
