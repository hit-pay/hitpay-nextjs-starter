# HitPay REST examples: Node.js / TypeScript

Native `fetch`, `node:crypto` and `node:http`, with no runtime dependencies. The source uses erasable-only TypeScript, so it runs directly with Node's type stripping:

- **Node 22.6+:** `node --experimental-strip-types src/<file>.ts` (the npm scripts below do this). On Node 23.6+, the flag isn't needed.
- **Node 18 / 20:** `npx tsx src/<file>.ts`

`typescript` and `@types/node` are dev dependencies, used only for `npm run typecheck`.

| File | What it does |
| :- | :- |
| `src/hitpay.ts` | Client, country presets, discovery, signature check, event key, reconciliation calls |
| `src/create-payment-request.ts` | `POST /v1/payment-requests` for SG, MY, PH, AU or HK |
| `src/list-payment-methods.ts` | `GET /v1/payment-methods?currency=<ccy>` |
| `src/webhook-server.ts` | `Hitpay-Signature` verification plus claim-once dedup |
| `src/reconcile.ts` | Payment request → charges → attempts, and payout → charges |
| `src/hitpay.test.ts` | Offline unit tests (`node:test`) |

```bash
export HITPAY_API_KEY=... HITPAY_WEBHOOK_SALT=... HITPAY_ENV=sandbox
npm run methods -- sgd
npm run create -- SG 49.90 order_123
npm run webhook                                 # POST http://localhost:8000/webhooks/hitpay
npm run reconcile -- payment-request <request_id>
npm test
npm install && npm run typecheck
```

In Express or Next.js route handlers, verify the signature against the **raw** body: use `express.raw({ type: 'application/json' })` or `await request.text()`, never a re-serialized `JSON.stringify(req.body)`.

See [`../README.md`](../README.md) for the country × payment rail matrix.
