#!/usr/bin/env python3
"""Changelog fragments: one file per pull request under changes/, so pull
requests never conflict over CHANGELOG.md.

  changelog.py check            validate every fragment
  changelog.py release VERSION  move fragments into VERSION's sections
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SECTIONS = [
    "Upgrade notes",
    "Accounts and tenants",
    "Definitions",
    "Alerting",
    "Experimental",
    "Operations and releases",
    "Portal",
    "Testing and CI",
    "Dependencies",
]
HEADER = re.compile(r"\A---\nsection: (?P<section>[^\n]+)\n---\n(?P<body>.+)\Z", re.S)


def fragments(directory):
    """(path, section, body) for every fragment, in name order."""
    out = []
    for path in sorted(directory.glob("*.md")):
        if path.name == "README.md":
            continue
        match = HEADER.match(path.read_text())
        if not match:
            raise ValueError(
                f"{path.name}: start with ---, section: NAME, --- and a bullet"
            )
        section, body = match["section"].strip(), match["body"].strip()
        if section not in SECTIONS:
            raise ValueError(
                f"{path.name}: unknown section {section!r}; use one of {', '.join(SECTIONS)}"
            )
        if not body.startswith("- "):
            raise ValueError(
                f"{path.name}: the entry must be a bullet starting with '- '"
            )
        out.append((path, section, body))
    return out


def release(changelog, version, entries):
    """Insert entries into version's sections, creating the version below
    Unreleased and any missing section, in the standard order."""
    lines = changelog.splitlines()
    heading = f"## {version}"
    if heading not in lines:
        unreleased = lines.index("## Unreleased")
        lines[unreleased + 1 : unreleased + 1] = ["", heading]
    start = lines.index(heading)
    end = next(
        (i for i in range(start + 1, len(lines)) if lines[i].startswith("## ")),
        len(lines),
    )
    for section in SECTIONS:
        new = [body for _, s, body in entries if s == section]
        if not new:
            continue
        title = f"### {section}"
        if title in lines[start:end]:
            at = lines.index(title, start, end) + 1
            while at < end and not lines[at].startswith("### "):
                at += 1
            while lines[at - 1] == "":
                at -= 1
        else:
            later = [f"### {s}" for s in SECTIONS[SECTIONS.index(section) + 1 :]]
            at = next((i for i in range(start, end) if lines[i] in later), end)
            while lines[at - 1] == "":
                at -= 1
            lines[at:at] = ["", title, ""]
            at += 3
        block = "\n".join(new).splitlines()
        lines[at:at] = block
        end = next(
            (i for i in range(start + 1, len(lines)) if lines[i].startswith("## ")),
            len(lines),
        )
    return "\n".join(lines) + "\n"


def main(argv):
    directory = ROOT / "changes"
    if len(argv) == 2 and argv[1] == "check":
        print(f"{len(fragments(directory))} changelog fragments are valid")
        return
    if (
        len(argv) == 3
        and argv[1] == "release"
        and re.fullmatch(r"v\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?", argv[2])
    ):
        entries = fragments(directory)
        path = ROOT / "CHANGELOG.md"
        path.write_text(release(path.read_text(), argv[2], entries))
        for fragment, _, _ in entries:
            fragment.unlink()
        print(f"moved {len(entries)} fragments into {argv[2]}")
        return
    raise SystemExit(__doc__)


if __name__ == "__main__":
    main(sys.argv)
