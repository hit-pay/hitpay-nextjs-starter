# HitPay REST examples: Python

Stdlib only (`urllib`, `http.server`, `sqlite3`, `hmac`). Python 3.9+. Nothing to install.

If you'd rather use `requests` or `httpx`, replace `_request()` in [`hitpay.py`](hitpay.py). Keep the same headers (`X-BUSINESS-API-KEY`, `X-Requested-With: XMLHttpRequest`) and the form-encoded `payment_methods[]` body.

| File | What it does |
| :- | :- |
| `hitpay.py` | Client, country presets, discovery, signature check, event key, reconciliation calls |
| `create_payment_request.py` | `POST /v1/payment-requests` for SG, MY, PH, AU or HK |
| `list_payment_methods.py` | `GET /v1/payment-methods?currency=<ccy>` |
| `webhook_server.py` | `Hitpay-Signature` verification plus claim-once dedup in SQLite |
| `reconcile.py` | Payment request → charges → attempts, and payout → charges |
| `test_hitpay.py` | Offline unit tests |

```bash
export HITPAY_API_KEY=... HITPAY_WEBHOOK_SALT=... HITPAY_ENV=sandbox
python3 list_payment_methods.py sgd
python3 create_payment_request.py SG 49.90 order_123
python3 webhook_server.py                       # POST http://localhost:8000/webhooks/hitpay
python3 reconcile.py payment-request <request_id>
python3 reconcile.py payout <payout_id>
python3 -m unittest test_hitpay.py
```

See [`../README.md`](../README.md) for the country × payment rail matrix.
