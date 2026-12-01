#!/usr/bin/env python3
"""Decide whether CI runs its integration jobs.

Prints `code=true` unless the event is a pull request that changes only
documentation, which skips the jobs that start real backends, clusters and
browsers. Lint, unit and contract tests always run, because some read the
documentation. Anything unexpected (pushes, manual runs, a diff that cannot
be read) runs everything.
"""

import os
import subprocess
from fnmatch import fnmatch

# Files that never reach a binary, an image, a chart or a test fixture:
# the guides, issue templates and Markdown at the repository root. Markdown
# elsewhere may be code, such as skills, which are compiled and evaluated.
DOCUMENTATION = ("docs/*", ".github/ISSUE_TEMPLATE/*")


def documentation(path):
    if "/" not in path:
        return path.endswith(".md")
    return any(fnmatch(path, p) for p in DOCUMENTATION)


def runs_code(event, paths):
    if event != "pull_request" or not paths:
        return True
    return not all(documentation(p) for p in paths)


def changed(base, head):
    out = subprocess.run(
        ["git", "diff", "--name-only", f"{base}...{head}"],
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    return [line for line in out.splitlines() if line]


def main():
    event = os.environ.get("EVENT", "")
    paths = []
    if event == "pull_request":
        try:
            paths = changed(os.environ["BASE"], os.environ["HEAD"])
        except (KeyError, subprocess.CalledProcessError):
            paths = []
    print("code=" + ("true" if runs_code(event, paths) else "false"))


if __name__ == "__main__":
    main()
