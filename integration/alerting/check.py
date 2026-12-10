#!/usr/bin/env python3
"""Checks each stage of the alerting path on the kind cluster that
integration/alerting/run.sh creates, through loopback port-forwards:

  publish       sign in, issue an alerts-only token for Alertmanager, save the
                SLO in the portal and publish its rules through the operator
  deployment    the server reports the operator's rule output and evaluation
  rules         Prometheus loaded the generated group; alert states
  alertmanager  which burn alerts Alertmanager holds
  burn          the burn Nines opened from Alertmanager's webhook

Each check waits for the expected state and fails with what it last saw."""

import argparse
import datetime
import http.cookiejar
import json
import os
import re
import sys
import time
import urllib.parse
import urllib.request

SLO_ID = "checkout-alerting"
# Short windows so a fire-and-recover cycle takes minutes. The generated rule
# shapes are the same as for a 28-day window.
SLO = f"""apiVersion: nines.dev/v1beta1
kind: ServiceLevelObjective
metadata:
  name: {SLO_ID}
  project: default
spec:
  displayName: Checkout alerting
  service: checkout
  target: 0.999
  window: 2m
  step: 15s
  queries:
    good: sum(synthetic:checkout_good:interval)
    total: sum(synthetic:checkout_total:interval)
  policies:
    - name: fast-burn
      severity: critical
      shortWindow: 15s
      longWindow: 30s
      burnRate: 8
      for: 15s
    - name: slow-burn
      severity: warning
      shortWindow: 30s
      longWindow: 60s
      burnRate: 2
      for: 30s
"""


def loopback(url):
    if not re.fullmatch(r"http://127\.0\.0\.1:\d+", url):
        raise SystemExit("use a loopback origin")
    return url


class Client:
    def __init__(self, origin):
        self.origin = loopback(origin)
        self.opener = urllib.request.build_opener(
            urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar())
        )

    def call(self, method, path, body=None, headers=None):
        req = urllib.request.Request(
            self.origin + path, data=body, method=method, headers=headers or {}
        )
        with self.opener.open(req, timeout=10) as res:
            return res.read(4 << 20)

    def json(self, method, path, body=None, headers=None):
        return json.loads(self.call(method, path, body, headers))


def nines(url):
    """A signed-in administrator session and its tenant headers."""
    c = Client(url)
    login = c.json("GET", "/auth/session")
    c.call(
        "POST",
        "/auth/local/local/login",
        json.dumps(
            {"username": "admin", "password": os.environ["NINES_PASSWORD"]}
        ).encode(),
        {"Content-Type": "application/json", "X-CSRF-Token": login["csrfToken"]},
    )
    session = c.json("GET", "/auth/session")
    if not session.get("authenticated"):
        raise SystemExit("the administrator did not sign in")
    return c, {"X-Nines-Tenant": "default", "X-CSRF-Token": session["csrfToken"]}


def wait(what, probe, timeout):
    """Polls probe until it returns a truthy value; probe returns (done, seen)."""
    deadline = time.monotonic() + timeout
    seen = None
    while time.monotonic() < deadline:
        try:
            done, seen = probe()
        except (OSError, ValueError, KeyError) as e:
            done, seen = False, f"{type(e).__name__}: {e}"
        if done:
            return seen
        time.sleep(2)
    raise SystemExit(f"timed out waiting for {what}; last saw: {seen}")


def publish(args):
    c, scope = nines(args.url)
    expires = (
        datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(days=1)
    ).strftime("%Y-%m-%dT%H:%M:%SZ")
    account = c.json(
        "POST",
        "/api/team-access/service-accounts",
        json.dumps(
            {
                "id": "alertmanager",
                "name": "Alertmanager",
                "role": "alerts",
                "expiresAt": expires,
            }
        ).encode(),
        {**scope, "Content-Type": "application/json"},
    )
    # The token is shown once; keep it out of logs.
    fd = os.open(args.token_file, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, "w") as f:
        f.write(account["token"])
    c.call(
        "POST",
        "/api/resources/apply",
        SLO.encode(),
        {**scope, "Content-Type": "application/yaml", "If-Match": '"0"'},
    )
    path = f"/api/slos/{SLO_ID}/rules"
    plan = c.json(
        "POST", path + "/plan", b"{}", {**scope, "Content-Type": "application/json"}
    )
    result = c.json(
        "POST",
        path + "/apply",
        json.dumps({"expectedDigest": plan["digest"]}).encode(),
        {**scope, "Content-Type": "application/json"},
    )
    print(
        json.dumps(
            {
                "alertsToken": "issued (role alerts)",
                "slo": SLO_ID,
                "published": result.get("state"),
                "activation": (result.get("activation") or {}).get("state"),
                "group": result.get("group"),
            }
        )
    )


def deployment(args):
    c, scope = nines(args.url)

    def probe():
        # The integration status the portal shows: what the operator reported.
        d = c.json("GET", f"/api/slos/{SLO_ID}/integration", headers=scope)
        states = {
            stage: {"state": d[stage]["state"], "message": d[stage].get("message")}
            for stage in ("definition", "deployment", "evaluation")
            if d.get(stage)
        }
        evaluating = (d.get("evaluation") or {}).get("state") == "evaluating"
        return evaluating, states

    print(json.dumps({"deployment": wait("operator evaluation evidence", probe, 300)}))


def prometheus_rules(url):
    with urllib.request.urlopen(loopback(url) + "/api/v1/rules", timeout=10) as res:
        body = json.load(res)
    groups = [
        g
        for g in body["data"]["groups"]
        if any((r.get("labels") or {}).get("nines_slo") == SLO_ID for r in g["rules"])
        or g["name"].startswith("nines-" + SLO_ID)
    ]
    return groups


def rules(args):
    first = []

    def probe():
        groups = prometheus_rules(args.url)
        if not groups:
            return False, "no generated group loaded"
        alerts, records = {}, 0
        for g in groups:
            for r in g["rules"]:
                if r.get("health") == "err" or r.get("lastError"):
                    raise SystemExit(
                        f"rule {r.get('name')} failed: {r.get('lastError')}"
                    )
                if r["type"] == "recording":
                    records += 1
                policy = (r.get("labels") or {}).get("nines_policy")
                if policy:
                    alerts[policy] = r["state"]
        if (
            args.expect == "firing"
            and alerts.get("fast-burn") == "firing"
            and alerts.get("slow-burn") != "firing"
            and not first
        ):
            first.append("fast-burn")
        seen = {
            "group": groups[0]["name"],
            "file": groups[0].get("file"),
            "recordingRules": records,
            "alerts": alerts,
        }
        want = {"inactive": "inactive", "firing": "firing"}[args.expect]
        done = len(alerts) == 2 and all(s == want for s in alerts.values())
        return done, seen

    seen = wait(f"both burn alerts {args.expect}", probe, args.timeout)
    if args.expect == "firing":
        seen["firedFirst"] = first[0] if first else "both at once"
    print(json.dumps({"prometheus": seen}))


def alertmanager(args):
    query = urllib.parse.urlencode({"filter": f'nines_slo="{SLO_ID}"'})

    def probe():
        with urllib.request.urlopen(
            f"{loopback(args.url)}/api/v2/alerts?{query}", timeout=10
        ) as res:
            held = json.load(res)
        active = sorted(
            a["labels"].get("nines_policy", a["labels"]["alertname"])
            for a in held
            if a["status"]["state"] == "active"
        )
        if args.expect == "firing":
            return active == ["fast-burn", "slow-burn"], {"active": active}
        return active == [], {"active": active}

    print(
        json.dumps(
            {
                "alertmanager": wait(
                    f"Alertmanager alerts {args.expect}", probe, args.timeout
                )
            }
        )
    )


def burn(args):
    c, scope = nines(args.url)

    def probe():
        burns = c.json("GET", "/api/burns?limit=20", headers=scope)["burns"]
        mine = [b for b in burns if any(s["id"] == SLO_ID for s in b.get("slos") or [])]
        if not mine:
            return False, "no burn linked to the SLO"
        b = mine[0]
        signals = [
            {"source": s["source"], "title": s["title"], "firing": s["firing"]}
            for s in b.get("signals") or []
        ]
        seen = {
            "id": b["id"],
            "state": b["state"],
            "title": b["title"],
            "slos": [s["id"] for s in b["slos"]],
            "signals": signals,
        }
        if args.expect == "open":
            done = b["state"] == "detected" and any(
                s["source"] == "alertmanager" and s["firing"] for s in signals
            )
        else:
            done = (
                b["state"] == "monitoring"
                and signals
                and not any(s["firing"] for s in signals)
            )
        return done, seen

    print(json.dumps({"burn": wait(f"burn {args.expect}", probe, args.timeout)}))


def main():
    p = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    sub = p.add_subparsers(dest="command", required=True)
    s = sub.add_parser("publish")
    s.add_argument("--url", required=True)
    s.add_argument("--token-file", required=True)
    s.set_defaults(run=publish)
    s = sub.add_parser("deployment")
    s.add_argument("--url", required=True)
    s.set_defaults(run=deployment)
    for name, run, choices in [
        ("rules", rules, ["inactive", "firing"]),
        ("alertmanager", alertmanager, ["firing", "none"]),
        ("burn", burn, ["open", "monitoring"]),
    ]:
        s = sub.add_parser(name)
        s.add_argument("--url", required=True)
        s.add_argument("--expect", required=True, choices=choices)
        s.add_argument("--timeout", type=int, default=300)
        s.set_defaults(run=run)
    args = p.parse_args()
    args.run(args)


if __name__ == "__main__":
    sys.exit(main())
