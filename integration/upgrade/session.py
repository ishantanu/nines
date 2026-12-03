"""Sign in to a Nines server with a local account and read what the upgrade
test checks: the actor and the tenant's access audit. Uses only the browser
sign-in flow every release since v0.1.0-alpha.3 has shipped.

usage: session.py BASE_URL PROVIDER USERNAME (password on stdin)
prints one JSON line: {"actor": ..., "audit": [{"id", "action"}, ...]} for
the default tenant
"""

import http.cookiejar
import json
import sys
import urllib.request


def main():
    base, provider, username = sys.argv[1:4]
    password = sys.stdin.readline().rstrip("\n")
    jar = http.cookiejar.CookieJar()
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))

    def call(method, path, csrf="", body=None):
        data = json.dumps(body).encode() if body is not None else None
        request = urllib.request.Request(base + path, data=data, method=method)
        if data is not None:
            request.add_header("Content-Type", "application/json")
        if csrf:
            request.add_header("X-CSRF-Token", csrf)
        if path.startswith("/api/"):
            request.add_header("X-Nines-Tenant", "default")
        with opener.open(request, timeout=10) as response:
            return json.loads(response.read() or b"null")

    login = call("GET", "/auth/session")
    call(
        "POST",
        f"/auth/local/{provider}/login",
        login["csrfToken"],
        {"username": username, "password": password},
    )
    session = call("GET", "/auth/session")
    if not session.get("authenticated"):
        sys.exit("local sign-in did not authenticate")
    audit = call("GET", "/api/team-access/audit")
    events = audit["items"]
    print(
        json.dumps(
            {
                "actor": session["actor"].get("id"),
                "audit": [
                    {"id": e.get("id"), "action": e.get("action")} for e in events
                ],
            },
            sort_keys=True,
        )
    )


if __name__ == "__main__":
    main()
