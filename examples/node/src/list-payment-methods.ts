// HITPAY_API_KEY=... node --experimental-strip-types src/list-payment-methods.ts aud

import { listPaymentMethods } from './hitpay.ts';

const currency = process.argv[2] ?? 'sgd';
for (const m of await listPaymentMethods(currency)) {
  console.log(`${m.code.padEnd(28)} ${m.status.padEnd(22)} ${m.name ?? ''}`);
}
