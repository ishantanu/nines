#!/usr/bin/env python3
"""Write Shields endpoint badges, and hold coverage to its floors.

Reads the Go coverage profile, the portal's Vitest json-summary and, on
main, the browser journeys' job result, and writes one
https://shields.io/badges/endpoint-badge JSON file for each. It fails when
coverage falls below the floors in scripts/ci/coverage.json, which are
raised as tests are added until both reach the target.
"""

import argparse
import json
import re
from pathlib import Path

FLOORS = Path(__file__).with_name("coverage.json")

# Test harnesses and fixtures: code that only tests run, not product code.
NOT_PRODUCT = (
    "github.com/ishantanu/nines/integration/",
    "github.com/ishantanu/nines/examples/",
    "github.com/ishantanu/nines/internal/testauth/",
    "github.com/ishantanu/nines/internal/testtelemetry/",
)
BLOCK = re.compile(r"^(.+):\d+\.\d+,\d+\.\d+ (\d+) (\d+)$")


def colour(percent):
    if percent >= 80:
        return "brightgreen"
    if percent >= 70:
        return "green"
    if percent >= 60:
        return "yellow"
    if percent >= 50:
        return "orange"
    return "red"


def badge(label, message, color):
    return {"schemaVersion": 1, "label": label, "message": message, "color": color}


def coverage(label, percent):
    return badge(label, f"{percent:.1f}%", colour(percent))


def go_percent(profile):
    """Statement coverage of product code from a Go coverage profile."""
    blocks = {}
    for line in profile.splitlines()[1:]:
        match = BLOCK.match(line)
        if not match:
            raise ValueError(f"unexpected coverage profile line: {line!r}")
        if match.group(1).startswith(NOT_PRODUCT):
            continue
        key = line.rsplit(" ", 1)[0]
        statements, count = int(match.group(2)), int(match.group(3))
        hit = blocks.get(key, (statements, False))[1] or count > 0
        blocks[key] = (statements, hit)
    total = sum(n for n, _ in blocks.values())
    if not total:
        raise ValueError("the coverage profile has no product code")
    return 100 * sum(n for n, hit in blocks.values() if hit) / total


def portal_percent(summary):
    """Line coverage from a Vitest json-summary report."""
    return float(summary["total"]["lines"]["pct"])


def journeys(result):
    passed = result == "success"
    return badge(
        "e2e", "passing" if passed else "failing", "brightgreen" if passed else "red"
    )


def below_floor(measured, floors):
    """Coverage under its floor, compared to one decimal place as reported."""
    return [
        f"{name} {measured[name]:.1f}% < {floors[name]}%"
        for name in ("go", "portal")
        if round(measured[name], 1) < floors[name]
    ]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--go", required=True, help="Go coverage profile")
    parser.add_argument("--portal", required=True, help="Vitest coverage-summary.json")
    parser.add_argument("--e2e", default="", help="the e2e job result, on main")
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    go = go_percent(Path(args.go).read_text())
    portal = portal_percent(json.loads(Path(args.portal).read_text()))
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    badges = {
        "go-coverage.json": coverage("Go coverage", go),
        "portal-coverage.json": coverage("portal coverage", portal),
    }
    if args.e2e:
        badges["e2e.json"] = journeys(args.e2e)
    for name, value in badges.items():
        (out / name).write_text(json.dumps(value) + "\n")
    print(f"Go {go:.1f}% of statements, portal {portal:.1f}% of lines")
    below = below_floor({"go": go, "portal": portal}, json.loads(FLOORS.read_text()))
    if below:
        raise SystemExit("Coverage fell below its floor: " + "; ".join(below))


if __name__ == "__main__":
    main()
