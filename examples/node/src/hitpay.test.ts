// node --experimental-strip-types --test src/hitpay.test.ts

import assert from 'node:assert/strict';
import { createHmac } from 'node:crypto';
import { test } from 'node:test';
import { COUNTRY_PRESETS, eventKey, resolveMethods, verifySignature, type PaymentMethod } from './hitpay.ts';

test('verifySignature', () => {
  const body = '{"id":"abc","status":"completed"}';
  const sig = createHmac('sha256', 'salt').update(body).digest('hex');
  assert.equal(verifySignature(body, sig, 'salt'), true);
  assert.equal(verifySignature(body + ' ', sig, 'salt'), false);
  assert.equal(verifySignature(body, undefined, 'salt'), false);
});

test('eventKey adds updated_at only for *.updated', () => {
  const p = { id: 'ch_1', reference_number: 'order_1', updated_at: '2026-01-01T00:00:00+08:00' };
  assert.equal(eventKey('charge', 'created', p), 'charge.created:ch_1:order_1:');
  assert.equal(eventKey('charge', 'updated', p), 'charge.updated:ch_1:order_1:2026-01-01T00:00:00+08:00');
});

test('resolveMethods keeps only enabled codes and discovers the card code', () => {
  const m = (code: string, status: PaymentMethod['status'], name: string | null = null): PaymentMethod => ({
    code,
    name,
    status,
    reason: null,
    confirmation_time: null,
    refundable: null,
    max_refund_days: null,
  });
  const discovered = [
    m('stripe_au', 'enabled', 'Visa, Mastercard'),
    m('card_present', 'enabled', 'Card Terminal'),
    m('alipay', 'enabled'),
    m('paynow_online', 'enabled'),
    m('duitnow', 'pending_approval'),
    m('wechat_pay', 'disabled'),
  ];
  assert.deepEqual(resolveMethods('AU', discovered), ['stripe_au', 'alipay', 'paynow_online']);
});

test('no PayID in presets', () => {
  for (const p of Object.values(COUNTRY_PRESETS)) {
    for (const code of p.methods) assert.doesNotMatch(code, /payid/);
  }
});
