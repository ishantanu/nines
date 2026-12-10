#!/bin/sh
# The whole alerting path on a disposable kind cluster, as a user installs it:
# the Helm chart with its Prometheus Operator preset
# (charts/nines/examples/prometheus-operator.yaml), the packaged operator
# image, and a Prometheus and Alertmanager run by Prometheus Operator.
#
#   portal SLO -> published ServiceLevelObjective -> operator container ->
#   PrometheusRule -> Prometheus Operator -> Prometheus evaluates ->
#   Alertmanager -> webhook with an alerts-only token -> a burn in Nines
#
# Synthetic traffic is a recording rule, switched from healthy to burning and
# back. Uses only the cluster it creates; KIND and HELM may name the binaries.
set -eu
kind=${KIND:-kind}
helm=${HELM:-helm}
for tool in docker kubectl curl shasum python3 "$kind" "$helm"; do
  command -v "$tool" >/dev/null || { echo "Missing prerequisite: $tool"; exit 1; }
done
root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
work=$(mktemp -d)
cluster="nines-alerting-$$"
export KUBECONFIG="$work/kubeconfig"
tag="alerting-acceptance-$$"
forwards=''
cleanup() {
  result=$?
  for pid in $forwards; do kill "$pid" 2>/dev/null || true; done
  if [ "$result" != 0 ]; then
    {
      kubectl get pods -A -o wide
      kubectl -n nines get slo,prometheusrules -o yaml
      kubectl -n nines logs deployment/nines-operator --tail=80
      kubectl -n nines logs deployment/nines --tail=80
      kubectl -n monitoring logs statefulset/alertmanager-main --tail=40
    } > alerting-acceptance-diagnostics.log 2>&1 || true
  fi
  "$kind" delete cluster --name "$cluster" >/dev/null 2>&1 || true
  docker image rm "nines:$tag" "nines-operator:$tag" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT HUP INT TERM
umask 077
check() { python3 "$root/integration/alerting/check.py" "$@"; }
free_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'; }
# forward NAMESPACE TARGET PORT REMOTE HEALTH: a loopback port-forward,
# waiting until HEALTH answers.
forward() {
  kubectl -n "$1" port-forward "$2" "$3:$4" >/dev/null 2>&1 &
  forwards="$forwards $!"
  for _ in $(seq 1 60); do
    curl --fail --silent "http://127.0.0.1:$3$5" >/dev/null && return 0
    sleep 1
  done
  echo "$2 did not become reachable"
  exit 1
}
# The synthetic traffic: GOOD of every 100 requests succeed, per interval.
traffic() {
  kubectl apply -f - >/dev/null <<EOF
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: synthetic-checkout
  namespace: monitoring
  labels:
    release: kube-prometheus-stack
spec:
  groups:
    - name: synthetic-checkout
      interval: 5s
      rules:
        - record: synthetic:checkout_good:interval
          expr: vector($1)
        - record: synthetic:checkout_total:interval
          expr: vector(100)
EOF
  echo "Synthetic traffic: $1 of 100 requests succeed"
}

echo 'Building images'
docker build --quiet --tag "nines:$tag" "$root" >/dev/null
docker build --quiet --tag "nines-operator:$tag" -f "$root/deploy/operator/Dockerfile" "$root" >/dev/null
"$kind" create cluster --name "$cluster" --kubeconfig "$KUBECONFIG" --wait 120s >/dev/null 2>&1
echo "Cluster $cluster: Kubernetes $(kubectl version -o json | python3 -c 'import json,sys; print(json.load(sys.stdin)["serverVersion"]["gitVersion"])')"
"$kind" load docker-image --name "$cluster" "nines:$tag" "nines-operator:$tag" >/dev/null

echo 'Installing Prometheus Operator v0.94.1'
# Immutable upstream release, checked by digest.
curl --fail --silent --show-error --location --max-time 180 \
  https://github.com/prometheus-operator/prometheus-operator/releases/download/v0.94.1/bundle.yaml > "$work/bundle.yaml"
printf '%s  %s\n' 7ab177610b271c70c57c7d6fc550a1e934eff4f707a5d8b61dfaa3845d52deea "$work/bundle.yaml" | shasum -a 256 -c - >/dev/null
kubectl apply --server-side -f "$work/bundle.yaml" >/dev/null
kubectl wait --for=condition=Established --timeout=120s \
  crd/prometheuses.monitoring.coreos.com crd/alertmanagers.monitoring.coreos.com \
  crd/prometheusrules.monitoring.coreos.com crd/podmonitors.monitoring.coreos.com >/dev/null
kubectl -n default rollout status deployment/prometheus-operator --timeout=180s >/dev/null

echo 'Installing Nines with the Prometheus Operator preset'
kubectl create namespace nines >/dev/null
password=$(python3 -c 'import secrets; print(secrets.token_hex(24))')
kubectl -n nines create secret generic postgres --from-literal=POSTGRES_PASSWORD="$password" >/dev/null
kubectl -n nines create secret generic nines-database \
  --from-literal=DATABASE_URL="postgres://postgres:$password@postgres:5432/nines?sslmode=disable" >/dev/null
kubectl -n nines apply -f "$root/integration/helm/postgres.yaml" >/dev/null
kubectl -n nines rollout status deployment/postgres --timeout=180s >/dev/null
port=$(free_port)
cat > "$work/values.yaml" <<EOF
publicURL: http://127.0.0.1:$port
features: burns
image:
  repository: nines
  tag: $tag
  pullPolicy: Never
operator:
  image:
    repository: nines-operator
    tag: $tag
    pullPolicy: Never
EOF
"$helm" install nines "$root/charts/nines" --namespace nines \
  --values "$root/charts/nines/examples/prometheus-operator.yaml" \
  --values "$work/values.yaml" --wait --timeout 5m >/dev/null
forward nines service/nines "$port" 8080 /healthz
NINES_PASSWORD=$(kubectl -n nines get secret nines-credentials -o jsonpath='{.data.NINES_BOOTSTRAP_PASSWORD}' | python3 -c 'import base64, sys; print(base64.b64decode(sys.stdin.read()).decode())')
export NINES_PASSWORD

echo 'Publishing an SLO from the portal through the operator'
check publish --url "http://127.0.0.1:$port" --token-file "$work/alerts-token"

echo 'Starting Prometheus and Alertmanager'
kubectl create namespace monitoring >/dev/null
# Alertmanager sends every Nines alert to the burns webhook, firing and
# resolved, with the alerts-only token. The Secret holds the whole config.
python3 - "$work/alerts-token" "$work/alertmanager.yaml" <<'PY'
import json, sys
token = open(sys.argv[1]).read().strip()
config = {
    "route": {"receiver": "nines", "group_by": ["alertname", "nines_slo", "nines_policy"],
              "group_wait": "1s", "group_interval": "5s", "repeat_interval": "1h"},
    "receivers": [{"name": "nines", "webhook_configs": [{
        "url": "http://nines.nines.svc:8080/api/burns/alerts",
        "send_resolved": True,
        "http_config": {"authorization": {"type": "Bearer", "credentials": token}},
    }]}],
}
open(sys.argv[2], "w").write(json.dumps(config))
PY
kubectl -n monitoring create secret generic alertmanager-nines --from-file=alertmanager.yaml="$work/alertmanager.yaml" >/dev/null
traffic 100
kubectl apply -f "$root/integration/alerting/monitoring.yaml" >/dev/null
for set in prometheus-main alertmanager-main; do
  for _ in $(seq 1 60); do kubectl -n monitoring get statefulset "$set" >/dev/null 2>&1 && break; sleep 2; done
  kubectl -n monitoring rollout status "statefulset/$set" --timeout=300s >/dev/null
done
prometheus_port=$(free_port)
alertmanager_port=$(free_port)
forward monitoring service/prometheus-operated "$prometheus_port" 9090 /-/ready
forward monitoring service/alertmanager-operated "$alertmanager_port" 9093 /-/ready
prometheus="http://127.0.0.1:$prometheus_port"
alertmanager="http://127.0.0.1:$alertmanager_port"

echo 'Prometheus scrapes Nines through the chart PodMonitor'
scraped=false
for _ in $(seq 1 60); do
  up=$(curl --fail --silent --get "$prometheus/api/v1/query" --data-urlencode 'query=count(up{namespace="nines"} == 1)' \
    | python3 -c 'import json,sys; r=json.load(sys.stdin)["data"]["result"]; print(r[0]["value"][1] if r else 0)')
  [ "$up" -ge 2 ] && { scraped=true; break; }
  sleep 2
done
[ "$scraped" = true ] || { echo 'Prometheus did not scrape the server and operator'; exit 1; }
echo "{\"scrapedTargets\": $up}"

echo 'The operator container reports evaluation to the portal'
check deployment --url "http://127.0.0.1:$port"

echo 'Healthy: both burn alerts inactive'
check rules --url "$prometheus" --expect inactive

echo 'Burning: 90 of 100 succeed, a 100x burn'
traffic 90
check rules --url "$prometheus" --expect firing
check alertmanager --url "$alertmanager" --expect firing
check burn --url "http://127.0.0.1:$port" --expect open

echo 'Recovered: 100 of 100 succeed'
traffic 100
check rules --url "$prometheus" --expect inactive
check alertmanager --url "$alertmanager" --expect none
check burn --url "http://127.0.0.1:$port" --expect monitoring

echo '{"status": "passed", "path": "portal -> operator -> Prometheus -> Alertmanager -> Nines burn"}'
