# HitPay direct-REST examples (Python, Node/TypeScript, PHP/Laravel, Go)

Copy-paste recipes for the [HitPay](https://hitpayapp.com) REST API with **no HitPay SDK**. Each language folder covers the same four tasks:

1. **Create a payment request** (`POST /v1/payment-requests`), using per-country payment method presets.
2. **Discover payment methods at runtime** (`GET /v1/payment-methods?currency=<ccy>`).
3. **Verify webhooks** (HMAC-SHA256 `Hitpay-Signature`) and **claim each event once** (idempotent deduplication).
4. **Reconcile payments to payouts** (payment request → charge → payment attempts → payout).

| Folder | Stack | Runtime dependencies |
| :- | :- | :- |
| [`python/`](python/) | Python 3.9+, `urllib`, `http.server`, `sqlite3` | None (stdlib only) |
| [`node/`](node/) | Node 18+ native `fetch`, TypeScript, `node:http` | None (`typescript` is a dev dependency for type-checking) |
| [`php-laravel/`](php-laravel/) | Laravel `Http::withHeaders`, plus a framework-free PHP webhook | Laravel 10+ (plain PHP: none) |
| [`go/`](go/) | Go 1.21+, `net/http`, `crypto/hmac` | None (stdlib only) |

## Country × payment rail quick matrix

Pass these `code` values in `payment_methods[]`. Every example intersects its preset with `GET /v1/payment-methods` first, so it only sends methods that are `enabled` on your account.

| Country | Currency | Cards | Local rails | Borderless SEA QR (customer pays in home currency) |
| :- | :- | :- | :- | :- |
| Singapore (SG) | `SGD` | `card` | `paynow_online` (PayNow), `grabpay_direct` (GrabPay) | n/a |
| Malaysia (MY) | `MYR` | `card` | `fpx` (FPX), `duitnow` (DuitNow QR), `touch_n_go` (Touch 'n Go eWallet) | n/a |
| Philippines (PH) | `PHP` only | `card_cybersource` | `qrph_netbank` (QR Ph / InstaPay), `gcash` (GCash), `gcash_qr` (GCash QR) | n/a |
| Australia (AU) | `AUD` | Discover the code with `GET /v1/payment-methods?currency=aud` (includes Apple Pay and Google Pay) | `alipay` (Alipay), `wechat_pay` (WeChat Pay) | `paynow_online`, `duitnow`, `qrph_netbank`, `gcash_qr` |
| Hong Kong (HK) | `HKD` | Discover the code with `GET /v1/payment-methods?currency=hkd` | `alipay` (Alipay), `wechat_pay` (WeChat Pay) | `paynow_online`, `duitnow`, `qrph_netbank`, `gcash_qr` |

> [!IMPORTANT]
> **United States: Coming Soon / Early Access.** The US is not a live HitPay market yet. These examples include no USD presets, rates or method codes. Check the [payment methods reference](https://docs.hitpayapp.com/apis/guide/payment-methods-reference) for availability.

Country notes:

- **Philippines:** businesses charge in `PHP` only. Multi-currency and USD card acceptance aren't available. Apple Pay and Google Pay are accepted in person on HitPay terminals only, not in online checkout. `gcash` is the online wallet flow, and `gcash_qr` is the QR flow.
- **Australia:** cards, Apple Pay, Google Pay, Alipay (2.8%) and WeChat Pay (2.8%) are live. Online cards are processed through HitPay's Stripe Standard Connect integration. Apple Pay and Google Pay come through the card method, and the card `code` varies by account, so it is discovered at runtime. **PayID is coming soon and not live**, so it's left out. As in every market, the preset is filtered by `GET /v1/payment-methods?currency=aud`, so `alipay` and `wechat_pay` are only sent when they're `enabled` on the account.
- **Hong Kong:** cards online and in person are processed by Adyen. Discover the card `code` at runtime. Sandbox can't simulate Adyen cards or Alipay.
- **Borderless QR:** `paynow_online` (SGD), `duitnow` (MYR), `qrph_netbank` (PHP) and `gcash_qr` (PHP) are paid by the customer in their home currency and settled to you in AUD or HKD.
- **Optional override:** set `HITPAY_CARD_METHOD_CODE` to pin the AU/HK card code instead of discovering it.

## Setup

```bash
export HITPAY_API_KEY="your_sandbox_api_key"        # Dashboard > Developers
export HITPAY_WEBHOOK_SALT="your_webhook_salt"      # Dashboard > Developers > Webhook Endpoints
export HITPAY_ENV="sandbox"                         # or "live"
```

| Environment | API base URL |
| :- | :- |
| Sandbox | `https://api.sandbox.hit-pay.com` |
| Live | `https://api.hit-pay.com` |

Every request sends `X-BUSINESS-API-KEY: $HITPAY_API_KEY` and `X-Requested-With: XMLHttpRequest`. Payment requests are sent form-encoded (`application/x-www-form-urlencoded`) with `payment_methods[]`, as in HitPay's own quickstarts.

> [!TIP]
> An invalid or missing API key returns **HTTP 404** with `{"message": "Invalid business api key."}`, not 401. Also check that you're using a sandbox key against sandbox and a live key against live.

Build and test on a Singapore sandbox account (`SGD`, `paynow_online` or test card `4242 4242 4242 4242`). Then switch to your live account and currency and run a small live payment that you refund from the dashboard.

## Recipes

### 1. Create a payment request

```bash
python3 python/create_payment_request.py SG 49.90 order_123
cd node && npm run create -- MY 120.00 order_124
cd go && go run ./cmd/create-payment-request PH 500.00 order_125
```

Use your own order ID as `reference_number`. Save the returned `id` against the order **before** redirecting the buyer to `url`. If the create call times out, check your stored record before retrying, so one order doesn't end up with two payment requests.

### 2. Discover payment methods

```bash
python3 python/list_payment_methods.py aud
```

Each item has a `code` (the value for `payment_methods[]`) and a `status`. Only `enabled` methods can take payments now. Other statuses are `pending_approval`, `requires_information`, `disabled` and `rejected`.

### 3. Verify webhooks and claim each event once

Register an endpoint under **Developers > Webhook Endpoints** and subscribe to `payment_request.completed`, `charge.created`, `payout.created` and `payout.failed`.

1. **Verify:** compute hex HMAC-SHA256 over the **raw request body** with that endpoint's salt. Compare it with the `Hitpay-Signature` header in constant time **before** parsing JSON, and reject a mismatch with `401`.
2. **Claim once:** build the key `<Hitpay-Event-Object>.<Hitpay-Event-Type>:<id>:<reference_number>`. For `*.updated` events, append the payload's `updated_at`, so a second real update (for example a second partial refund) isn't dropped.
3. **Enforce with a unique key**, and write the claim in the **same transaction** as your fulfilment. If the transaction rolls back, the claim rolls back too, and HitPay's retry can process the event.
4. **Already claimed:** return `200` and do nothing.

```sql
CREATE TABLE hitpay_webhook_events (
  event_key   text PRIMARY KEY,
  event_type  text NOT NULL,
  object_id   text NOT NULL,
  reference   text,
  received_at timestamptz NOT NULL DEFAULT now()
);
-- INSERT ... ON CONFLICT (event_key) DO NOTHING; act only if 1 row was inserted.
```

The Python, Laravel and plain-PHP receivers persist claims in a database. The Node and Go receivers use an in-memory store to stay dependency-free, so swap in the table above for production.

Confirm payment from a verified webhook, never from `redirect_url`, which anyone can open. Before fulfilling, check that `status`, `amount`, `currency` and `reference_number` match your order.

### 4. Reconcile payments to payouts

| Step | Call | Use |
| :- | :- | :- |
| Payment request | `GET /v1/payment-requests/{request_id}` | `status`, and `payments[]` (each `id` is a charge ID) |
| Charge | `GET /v1/charges/{charge_id}` | `status`, `amount`, `currency`, `all_inclusive_fee`, `payment_provider` |
| Attempts | `GET /v1/charges/{charge_id}/payment-attempts` | Failed tries before success: `status`, `failure.code`, `failure.message`, `three_d_secure` |
| Payout | `GET /v1/payouts/{payout_id}/charges` | Charges settled by a payout, paged with `cursor` / `per_page` |

```bash
python3 python/reconcile.py payment-request <request_id>
python3 python/reconcile.py payout <payout_id>
```

Match on IDs, not amounts. In sandbox, `POST /v1/payouts` (mock payout, sandbox only) pays out the available balance, so you can test the whole chain.

## Checks

```bash
(cd python && python3 -m py_compile *.py && python3 -m unittest test_hitpay.py)
(cd node && npm install && npm run typecheck && npm test)
(cd go && gofmt -l . && go vet ./... && go test ./...)
(cd php-laravel && find . -name '*.php' -exec php -l {} \;)
```

## References

- Payment methods reference: <https://docs.hitpayapp.com/apis/guide/payment-methods-reference>
- Agent operations, reconciliation and safety: <https://docs.hitpayapp.com/apis/guide/agent-operations>
- OpenAPI spec: <https://docs.hitpayapp.com/openapi.json>
- Hosted MCP server (OAuth, live accounts): <https://mcp.hit-pay.com/>
- System status (JSON): <https://status.hitpayapp.com/index.json>
