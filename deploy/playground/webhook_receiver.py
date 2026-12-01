"""Playground receiver for Nines workflow webhooks.

Listens on 127.0.0.1:8099 inside the Nines container's network, verifies each
event's signature and timestamp as docs/public/workflow-webhooks.md describes,
and prints one line per event. See them with:

    docker compose -f compose.playground.yaml logs -f webhook-receiver
"""

import hashlib
import hmac
import json
import os
import time
from http.server import BaseHTTPRequestHandler, HTTPServer

KEY = os.environ["NINES_WORKFLOW_WEBHOOK_SECRET"].encode()
SKEW = 300
seen = set()


class Receiver(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        if length <= 0 or length > 64 * 1024:
            return self.answer(413, "body too large")
        body = self.rfile.read(length)
        stamp = self.headers.get("X-Nines-Timestamp", "")
        signature = self.headers.get("X-Nines-Signature", "")
        event_id = self.headers.get("X-Nines-Event-Id", "")
        if not stamp.isdigit() or abs(time.time() - int(stamp)) > SKEW:
            return self.answer(401, "stale or missing timestamp")
        expected = (
            "v1="
            + hmac.new(KEY, stamp.encode() + b"." + body, hashlib.sha256).hexdigest()
        )
        if not hmac.compare_digest(expected, signature):
            return self.answer(401, "bad signature")
        event = json.loads(body)
        if event.get("id") != event_id:
            return self.answer(400, "event ID mismatch")
        if event_id in seen:
            print(f"duplicate {event_id}, already handled", flush=True)
            return self.answer(204, "")
        seen.add(event_id)
        if event.get("action") == "workflow.notify":
            print(
                f"workflow {event.get('workflow')} run {event.get('workflowRun')} step {event.get('step')}: {event.get('message')}",
                flush=True,
            )
        else:
            print(
                f"{event.get('action')} {event.get('outcome')} conversation {event.get('conversation')}",
                flush=True,
            )
        self.answer(204, "")

    def answer(self, code, text):
        self.send_response(code)
        self.end_headers()
        if text:
            self.wfile.write(text.encode())

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    print("Nines playground webhook receiver on 127.0.0.1:8099", flush=True)
    HTTPServer(("127.0.0.1", 8099), Receiver).serve_forever()
