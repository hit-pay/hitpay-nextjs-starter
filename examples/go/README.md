# HitPay REST examples: Go

Stdlib only (`net/http`, `crypto/hmac`, `crypto/sha256`). Go 1.21+.

| Path | What it does |
| :- | :- |
| `hitpay/client.go` | Client, discovery, payment requests, reconciliation calls |
| `hitpay/presets.go` | Country presets and `ResolveMethods` |
| `hitpay/webhook.go` | `VerifySignature` and `EventKey` |
| `cmd/create-payment-request` | `POST /v1/payment-requests` for SG, MY, PH, AU or HK |
| `cmd/list-payment-methods` | `GET /v1/payment-methods?currency=<ccy>` |
| `cmd/webhook-server` | `Hitpay-Signature` verification plus claim-once dedup |
| `cmd/reconcile` | Payment request → charges → attempts, and payout → charges |

```bash
export HITPAY_API_KEY=... HITPAY_WEBHOOK_SALT=... HITPAY_ENV=sandbox
go run ./cmd/list-payment-methods sgd
go run ./cmd/create-payment-request SG 49.90 order_123
go run ./cmd/webhook-server                     # POST http://localhost:8000/webhooks/hitpay
go run ./cmd/reconcile payout <payout_id>
gofmt -l . && go vet ./... && go test ./...
```

The webhook server keeps claims in memory. In production, claim with `INSERT ... ON CONFLICT DO NOTHING` inside the same `sql.Tx` as your fulfilment write.

See [`../README.md`](../README.md) for the country × payment rail matrix.
