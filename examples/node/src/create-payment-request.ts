// HITPAY_API_KEY=... node --experimental-strip-types src/create-payment-request.ts SG 49.90 order_123

import { COUNTRY_PRESETS, createCountryPaymentRequest, type Country } from './hitpay.ts';

const [country, amount, referenceNumber] = process.argv.slice(2) as [Country, string, string];
if (!(country in COUNTRY_PRESETS) || !amount || !referenceNumber) {
  console.error('usage: create-payment-request.ts <SG|MY|PH|AU|HK> <amount> <reference_number>');
  process.exit(1);
}

const pr = await createCountryPaymentRequest(country, {
  amount,
  referenceNumber,
  redirectUrl: 'https://example.com/checkout/complete',
});

// Persist pr.id against your order before redirecting the buyer to pr.url.
console.log(JSON.stringify({ id: pr.id, status: pr.status, payment_methods: pr.payment_methods, url: pr.url }, null, 2));
