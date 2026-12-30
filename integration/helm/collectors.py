#!/usr/bin/env python3
"""Checks separate collectors in a Nines installed by the Helm chart: they
measure an SLO on a connection added while they run, and keep measuring it
after one is killed and cannot be replaced. Changes only the disposable
cluster in KUBECONFIG."""

import argparse
import json
import os
import re
import subprocess
import time

from check import Client

SLO = """apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata:
  name: collector-check
  project: default
spec:
  displayName: Collector check
  service: prometheus
  connection: metrics
  target: 0.99
  window: 1h
  step: 1m
  queries:
    good: sum(increase(prometheus_http_requests_total{code!~"5.."}[1m]))
    total: sum(increase(prometheus_http_requests_total[1m]))
"""
COLLECTORS = ("-l", "app.kubernetes.io/name=nines-collector")


def kubectl(*args):
    return subprocess.run(
        ["kubectl", "-n", "nines", *args], check=True, capture_output=True, text=True
    ).stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"http://127\.0\.0\.1:\d+", args.url):
        parser.error("use a loopback origin")
    c = Client(args.url)
    scope = c.sign_in(os.environ["NINES_PASSWORD"])

    def measured_after(moment, seconds):
        """Waits until the SLO has been collected successfully after moment."""
        deadline = time.monotonic() + seconds
        health = {}
        while time.monotonic() < deadline:
            view = c.json("GET", "/api/slos/collector-check", headers=scope)
            health = view.get("collection") or {}
            if health.get("lastSuccessAt", "") > moment:
                return
            time.sleep(2)
        raise SystemExit(f"no successful collection after {moment!r}: {health}")

    connection = {"name": "metrics", "kind": "prometheus", "url": "http://metrics:9090"}
    c.call(
        "POST",
        "/api/connections",
        json.dumps(connection).encode(),
        {**scope, "Content-Type": "application/json"},
    )
    c.call(
        "POST",
        "/api/resources/apply",
        SLO.encode(),
        {**scope, "Content-Type": "application/yaml", "If-Match": '"0"'},
    )
    measured_after("", 60)

    pods = kubectl("get", "pods", *COLLECTORS, "-o", "name").split()
    if len(pods) != 2:
        raise SystemExit(f"expected two collectors, found {pods}")
    lost, survivor = pods
    node = kubectl("get", "nodes", "-o", "name").strip()
    # No replacement can start, so only the surviving collector can measure.
    kubectl("cordon", node)
    try:
        kubectl("delete", lost, "--grace-period=0", "--force")
        killed = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 1))
        # A job the lost collector held is released after its 60 s lease.
        measured_after(killed, 120)
        running = kubectl(
            "get",
            "pods",
            *COLLECTORS,
            "--field-selector=status.phase=Running",
            "-o",
            "name",
        ).split()
        if running != [survivor]:
            raise SystemExit(f"expected only {survivor} to run, found {running}")
    finally:
        kubectl("uncordon", node)
    kubectl("rollout", "status", "deployment/nines-collector", "--timeout=180s")
    print(json.dumps({"status": "passed", "survivedCollectorLoss": True}))


if __name__ == "__main__":
    main()
