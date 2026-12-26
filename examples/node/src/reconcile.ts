// HITPAY_API_KEY=... node --experimental-strip-types src/reconcile.ts payment-request <request_id>
// HITPAY_API_KEY=... node --experimental-strip-types src/reconcile.ts payout <payout_id>
//
// Match on IDs, not amounts.

import { getCharge, getPaymentRequest, iterPayoutCharges, listPaymentAttempts } from './hitpay.ts';

export async function reconcilePaymentRequest(requestId: string) {
  const pr = await getPaymentRequest(requestId);
  const charges = [];
  for (const payment of pr.payments ?? []) {
    const charge = await getCharge(payment.id);
    const attempts = await listPaymentAttempts(payment.id);
    charges.push({
      charge_id: charge.id,
      status: charge.status,
      amount: charge.amount,
      currency: charge.currency,
      all_inclusive_fee: charge.all_inclusive_fee,
      failed_attempts: attempts.filter((a) => a.status === 'failed').map((a) => ({ id: a.id, failure: a.failure })),
    });
  }
  return { payment_request_id: pr.id, reference_number: pr.reference_number, status: pr.status, charges };
}

export async function reconcilePayout(payoutId: string) {
  const chargeIds: unknown[] = [];
  for await (const charge of iterPayoutCharges(payoutId)) chargeIds.push(charge.id);
  // Mark each charge as settled by payoutId in your ledger.
  return { payout_id: payoutId, charge_ids: chargeIds };
}

const [kind, id] = process.argv.slice(2);
if (kind === 'payment-request' && id) console.log(JSON.stringify(await reconcilePaymentRequest(id), null, 2));
else if (kind === 'payout' && id) console.log(JSON.stringify(await reconcilePayout(id), null, 2));
else {
  console.error('usage: reconcile.ts <payment-request|payout> <id>');
  process.exit(1);
}
