# hitpay-nextjs-starter

## HitPay API examples: Python, Node/TypeScript, PHP/Laravel, Go

**[`examples/`](examples/)** has zero-SDK, direct-REST recipes for the [HitPay](https://hitpayapp.com) API, written for developers and AI coding agents:

- Create payment requests (`POST /v1/payment-requests`) with per-country payment method presets
- Discover payment methods at runtime (`GET /v1/payment-methods`)
- Verify webhooks with HMAC-SHA256 (`Hitpay-Signature`) and deduplicate events idempotently
- Reconcile payments to bank payouts (charges, payment attempts, payout charges)

| Country | Currency | Payment rails |
| :- | :- | :- |
| Singapore (SG) | SGD | Cards, PayNow, GrabPay |
| Malaysia (MY) | MYR | Cards, FPX, DuitNow QR, Touch 'n Go eWallet |
| Philippines (PH) | PHP | Cards, QR Ph, GCash, GCash QR |
| Australia (AU) | AUD | Cards, Apple Pay, Google Pay, Alipay, WeChat Pay, plus Borderless QR (PayNow, DuitNow QR, QR Ph, GCash QR). PayID coming soon |
| Hong Kong (HK) | HKD | Cards, Alipay, WeChat Pay, plus Borderless QR (PayNow, DuitNow QR, QR Ph, GCash QR) |
| United States (US) | n/a | Coming Soon / Early Access |

See the [country × payment rail matrix](examples/README.md#country--payment-rail-quick-matrix) for exact method codes.
