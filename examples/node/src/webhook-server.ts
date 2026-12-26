// HITPAY_WEBHOOK_SALT=... node --experimental-strip-types src/webhook-server.ts
//
// Verifies Hitpay-Signature over the raw body, then claims each event once.
// The in-memory Set stands in for a table with a unique key; in production,
// INSERT ... ON CONFLICT DO NOTHING inside the same transaction as your
// fulfilment write (see examples/README.md).

import { createServer } from 'node:http';
import { eventKey, verifySignature } from './hitpay.ts';

const salt = process.env.HITPAY_WEBHOOK_SALT;
if (!salt) throw new Error('HITPAY_WEBHOOK_SALT is not set');

const claimed = new Set<string>();

function applyEvent(name: string, payload: Record<string, any>): void {
  // Check status, amount, currency and reference_number against your stored
  // order before fulfilling. Never confirm a payment from redirect_url.
  if (name === 'payment_request.completed' && payload.status === 'completed') {
    console.log(`paid: payment_request=${payload.id} ref=${payload.reference_number}`);
  } else if (name === 'charge.created' && payload.status === 'succeeded') {
    console.log(`charge: ${payload.id} payment_request=${payload.payment_request_id}`);
  } else if (name === 'payout.created' || name === 'payout.failed') {
    console.log(`${name}: ${payload.id} (reconcile with src/reconcile.ts payout ${payload.id})`);
  }
}

const server = createServer((req, res) => {
  if (req.method !== 'POST' || req.url !== '/webhooks/hitpay') {
    res.writeHead(404).end();
    return;
  }
  const chunks: Buffer[] = [];
  req.on('data', (c: Buffer) => chunks.push(c));
  req.on('end', () => {
    const raw = Buffer.concat(chunks);
    if (!verifySignature(raw, req.headers['hitpay-signature'] as string | undefined, salt)) {
      res.writeHead(401).end();
      return;
    }
    try {
      const payload = JSON.parse(raw.toString('utf8'));
      const obj = String(req.headers['hitpay-event-object'] ?? '');
      const type = String(req.headers['hitpay-event-type'] ?? '');
      const key = eventKey(obj, type, payload);
      if (!claimed.has(key)) {
        applyEvent(`${obj}.${type}`, payload);
        claimed.add(key);
      }
      res.writeHead(200).end();
    } catch {
      res.writeHead(500).end();
    }
  });
});

const port = Number(process.env.PORT ?? 8000);
server.listen(port, () => console.log(`Listening on http://0.0.0.0:${port}/webhooks/hitpay`));
