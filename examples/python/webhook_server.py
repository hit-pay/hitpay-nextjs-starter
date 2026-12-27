"""HitPay webhook receiver: signature check plus claim-once deduplication.

    HITPAY_WEBHOOK_SALT=... python3 webhook_server.py   # listens on :8000/webhooks/hitpay

Stdlib only (http.server + sqlite3). The claim and the business write happen
in one transaction, enforced by a PRIMARY KEY, so concurrent or repeated
deliveries of the same event are applied once.
"""

import json
import os
import sqlite3
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import hitpay

DB_PATH = os.environ.get("HITPAY_EVENTS_DB", "hitpay_events.sqlite3")


def init_db() -> None:
    with sqlite3.connect(DB_PATH) as db:
        db.execute(
            """CREATE TABLE IF NOT EXISTS hitpay_webhook_events (
                   event_key   TEXT PRIMARY KEY,
                   event_type  TEXT NOT NULL,
                   object_id   TEXT NOT NULL,
                   reference   TEXT,
                   received_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
               )"""
        )


def apply_event(db: sqlite3.Connection, event_name: str, payload: dict) -> None:
    """Your business logic, run inside the claim transaction.

    Before fulfilling, check status, amount, currency and reference_number
    against your stored order. Never confirm from redirect_url.
    """
    if event_name == "payment_request.completed" and payload.get("status") == "completed":
        print(f"paid: payment_request={payload['id']} ref={payload.get('reference_number')}")
    elif event_name == "charge.created" and payload.get("status") == "succeeded":
        print(f"charge: {payload['id']} payment_request={payload.get('payment_request_id')}")
    elif event_name in ("payout.created", "payout.failed"):
        print(f"{event_name}: {payload['id']} (reconcile with reconcile.py payout {payload['id']})")


class Handler(BaseHTTPRequestHandler):
    def do_POST(self) -> None:
        if self.path != "/webhooks/hitpay":
            return self._reply(404)
        raw = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        if not hitpay.verify_signature(raw, self.headers.get("Hitpay-Signature"),
                                       os.environ["HITPAY_WEBHOOK_SALT"]):
            return self._reply(401)

        payload = json.loads(raw)
        obj = self.headers.get("Hitpay-Event-Object", "")
        typ = self.headers.get("Hitpay-Event-Type", "")
        key = hitpay.event_key(obj, typ, payload)

        db = sqlite3.connect(DB_PATH, timeout=10)
        try:
            with db:
                claimed = db.execute(
                    "INSERT OR IGNORE INTO hitpay_webhook_events (event_key, event_type, object_id, reference)"
                    " VALUES (?, ?, ?, ?)",
                    (key, f"{obj}.{typ}", str(payload.get("id", "")), payload.get("reference_number")),
                ).rowcount == 1
                if claimed:
                    apply_event(db, f"{obj}.{typ}", payload)
        except Exception:
            # The claim rolled back with the transaction, so HitPay's retry can process it.
            return self._reply(500)
        finally:
            db.close()
        self._reply(200)

    def _reply(self, status: int) -> None:
        self.send_response(status)
        self.end_headers()


if __name__ == "__main__":
    init_db()
    port = int(os.environ.get("PORT", "8000"))
    print(f"Listening on http://0.0.0.0:{port}/webhooks/hitpay")
    ThreadingHTTPServer(("0.0.0.0", port), Handler).serve_forever()
