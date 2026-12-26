// Zero-dependency HitPay REST client for Node 18+ (native fetch, node:crypto).
//
// Env: HITPAY_API_KEY, HITPAY_WEBHOOK_SALT, HITPAY_ENV ("sandbox" default | "live").

import { createHmac, timingSafeEqual } from 'node:crypto';

export const SANDBOX_BASE_URL = 'https://api.sandbox.hit-pay.com';
export const LIVE_BASE_URL = 'https://api.hit-pay.com';

export type Country = 'SG' | 'MY' | 'PH' | 'AU' | 'HK';

export interface CountryPreset {
  currency: string;
  methods: string[];
  /** Card code differs per account: read it from GET /v1/payment-methods. */
  discoverCard?: boolean;
  /** Only sent when discovery returns it as enabled. */
  verifyFirst?: string[];
}

// Borderless QR rails (paynow_online, duitnow, qrph_netbank, gcash_qr) are paid
// in the customer's home currency and settled to you in AUD or HKD.
export const COUNTRY_PRESETS: Record<Country, CountryPreset> = {
  SG: { currency: 'SGD', methods: ['card', 'paynow_online', 'grabpay_direct'] },
  MY: { currency: 'MYR', methods: ['card', 'fpx', 'duitnow', 'touch_n_go'] },
  // PHP only: no multi-currency or USD cards. Apple Pay / Google Pay are terminal-only.
  PH: { currency: 'PHP', methods: ['card_cybersource', 'qrph_netbank', 'gcash', 'gcash_qr'] },
  // No Australian domestic alternative payment methods are offered.
  AU: {
    currency: 'AUD',
    discoverCard: true,
    methods: ['paynow_online', 'duitnow', 'qrph_netbank', 'gcash_qr'],
    verifyFirst: ['wechat_pay'],
  },
  HK: {
    currency: 'HKD',
    discoverCard: true,
    methods: ['alipay', 'wechat_pay', 'paynow_online', 'duitnow', 'qrph_netbank', 'gcash_qr'],
  },
};

export interface PaymentMethod {
  code: string;
  name: string | null;
  status: 'enabled' | 'pending_approval' | 'requires_information' | 'disabled' | 'rejected';
  reason: string | null;
  confirmation_time: string | null;
  refundable: boolean | null;
  max_refund_days: number | null;
}

export interface PaymentRequest {
  id: string;
  status: string;
  url: string;
  amount: string;
  currency: string;
  reference_number: string | null;
  payment_methods: string[];
  payments?: Array<{ id: string; status: string; amount: string; currency: string }>;
  [key: string]: unknown;
}

export class HitPayError extends Error {
  status: number;
  body: string;
  constructor(status: number, body: string) {
    super(`HitPay API error ${status}: ${body}`);
    this.status = status;
    this.body = body;
  }
}

export function baseUrl(): string {
  return process.env.HITPAY_ENV === 'live' ? LIVE_BASE_URL : SANDBOX_BASE_URL;
}

async function request<T>(
  method: string,
  path: string,
  query?: Record<string, string | number | undefined>,
  form?: URLSearchParams,
): Promise<T> {
  const apiKey = process.env.HITPAY_API_KEY;
  if (!apiKey) throw new Error('HITPAY_API_KEY is not set');
  const url = new URL(path, baseUrl());
  for (const [k, v] of Object.entries(query ?? {})) if (v !== undefined) url.searchParams.set(k, String(v));

  const headers: Record<string, string> = {
    'X-BUSINESS-API-KEY': apiKey,
    'X-Requested-With': 'XMLHttpRequest',
    Accept: 'application/json',
  };
  if (form) headers['Content-Type'] = 'application/x-www-form-urlencoded';

  const res = await fetch(url, { method, headers, body: form, signal: AbortSignal.timeout(30_000) });
  const text = await res.text();
  if (!res.ok) throw new HitPayError(res.status, text);
  return (text ? JSON.parse(text) : null) as T;
}

// --- Payment method discovery ------------------------------------------------

export async function listPaymentMethods(currency: string): Promise<PaymentMethod[]> {
  const res = await request<{ data: PaymentMethod[] }>('GET', '/v1/payment-methods', {
    currency: currency.toLowerCase(),
  });
  return res.data;
}

function isOnlineCard(m: PaymentMethod): boolean {
  if (/present|reader/.test(m.code)) return false;
  return m.code.includes('card') || /card|visa|mastercard/i.test(m.name ?? '');
}

/** Intersect a country preset with the methods enabled on this account. */
export function resolveMethods(country: Country, discovered: PaymentMethod[]): string[] {
  const preset = COUNTRY_PRESETS[country];
  const enabled = discovered.filter((m) => m.status === 'enabled');
  const enabledCodes = new Set(enabled.map((m) => m.code));
  const wanted: string[] = [];
  if (preset.discoverCard) {
    const override = process.env.HITPAY_CARD_METHOD_CODE;
    wanted.push(...(override ? [override] : enabled.filter(isOnlineCard).map((m) => m.code)));
  }
  wanted.push(...preset.methods, ...(preset.verifyFirst ?? []));
  return [...new Set(wanted)].filter((code) => enabledCodes.has(code));
}

// --- Payment requests --------------------------------------------------------

export interface CreatePaymentRequestInput {
  amount: string;
  currency: string;
  referenceNumber: string;
  redirectUrl: string;
  /** Omit to offer every method enabled on the account. */
  paymentMethods?: string[];
  email?: string;
  name?: string;
  purpose?: string;
}

/** POST /v1/payment-requests. Store the returned id, then redirect the buyer to url. */
export async function createPaymentRequest(input: CreatePaymentRequestInput): Promise<PaymentRequest> {
  const form = new URLSearchParams({
    amount: input.amount,
    currency: input.currency,
    reference_number: input.referenceNumber,
    redirect_url: input.redirectUrl,
  });
  for (const code of input.paymentMethods ?? []) form.append('payment_methods[]', code);
  if (input.email) form.set('email', input.email);
  if (input.name) form.set('name', input.name);
  if (input.purpose) form.set('purpose', input.purpose);
  return request<PaymentRequest>('POST', '/v1/payment-requests', undefined, form);
}

export async function createCountryPaymentRequest(
  country: Country,
  input: Omit<CreatePaymentRequestInput, 'currency' | 'paymentMethods'>,
): Promise<PaymentRequest> {
  const { currency } = COUNTRY_PRESETS[country];
  const methods = resolveMethods(country, await listPaymentMethods(currency));
  return createPaymentRequest({ ...input, currency, paymentMethods: methods.length ? methods : undefined });
}

// --- Webhooks ----------------------------------------------------------------

/** HMAC-SHA256 of the raw request body, keyed with the webhook endpoint's salt. */
export function verifySignature(rawBody: Buffer | string, signature: string | undefined, salt: string): boolean {
  if (!signature) return false;
  const expected = Buffer.from(createHmac('sha256', salt).update(rawBody).digest('hex'));
  const received = Buffer.from(signature);
  return expected.length === received.length && timingSafeEqual(expected, received);
}

/** Dedup key: <object>.<type>:<id>:<reference_number>[:<updated_at> for *.updated]. */
export function eventKey(eventObject: string, eventType: string, payload: Record<string, unknown>): string {
  const updatedAt = eventType === 'updated' ? String(payload.updated_at ?? '') : '';
  return [`${eventObject}.${eventType}`, String(payload.id ?? ''), String(payload.reference_number ?? ''), updatedAt].join(
    ':',
  );
}

// --- Reconciliation ----------------------------------------------------------

export const getPaymentRequest = (id: string) => request<PaymentRequest>('GET', `/v1/payment-requests/${id}`);

export const getCharge = (id: string) => request<Record<string, unknown>>('GET', `/v1/charges/${id}`);

export async function listPaymentAttempts(chargeId: string, status?: string): Promise<Array<Record<string, unknown>>> {
  const res = await request<{ data: Array<Record<string, unknown>> }>(
    'GET',
    `/v1/charges/${chargeId}/payment-attempts`,
    { status },
  );
  return res.data;
}

/** GET /v1/payouts/{payout_id}/charges, following the cursor until exhausted. */
export async function* iterPayoutCharges(payoutId: string, perPage = 100): AsyncGenerator<Record<string, unknown>> {
  let cursor: string | undefined;
  do {
    const page = await request<{
      data?: Array<Record<string, unknown>>;
      meta?: { next_cursor?: string | null };
      next_cursor?: string | null;
    }>('GET', `/v1/payouts/${payoutId}/charges`, { per_page: perPage, cursor });
    yield* page.data ?? [];
    cursor = page.meta?.next_cursor ?? page.next_cursor ?? undefined;
  } while (cursor);
}
