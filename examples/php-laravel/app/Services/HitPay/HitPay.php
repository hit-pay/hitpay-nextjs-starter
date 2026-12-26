<?php

namespace App\Services\HitPay;

use Illuminate\Http\Client\PendingRequest;
use Illuminate\Support\Facades\Http;

/**
 * Direct-REST HitPay client built on Laravel's HTTP client. No HitPay SDK.
 */
class HitPay
{
    /**
     * Per-country presets for the live HitPay markets.
     *
     * - methods: sent as payment_methods[] once discovery confirms they are enabled.
     * - discover_card: the AU/HK card code differs per account; read it from
     *   GET /v1/payment-methods?currency=<ccy> instead of hard-coding it.
     * - verify_first: only sent when discovery returns it as enabled.
     *
     * Borderless QR rails (paynow_online, duitnow, qrph_netbank, gcash_qr) are
     * paid in the customer's home currency and settled to you in AUD or HKD.
     */
    public const COUNTRY_PRESETS = [
        'SG' => ['currency' => 'SGD', 'methods' => ['card', 'paynow_online', 'grabpay_direct']],
        'MY' => ['currency' => 'MYR', 'methods' => ['card', 'fpx', 'duitnow', 'touch_n_go']],
        // PHP only: no multi-currency or USD cards. Apple Pay / Google Pay are terminal-only.
        'PH' => ['currency' => 'PHP', 'methods' => ['card_cybersource', 'qrph_netbank', 'gcash', 'gcash_qr']],
        // No Australian domestic alternative payment methods are offered.
        'AU' => [
            'currency' => 'AUD',
            'discover_card' => true,
            'methods' => ['paynow_online', 'duitnow', 'qrph_netbank', 'gcash_qr'],
            'verify_first' => ['wechat_pay'],
        ],
        'HK' => [
            'currency' => 'HKD',
            'discover_card' => true,
            'methods' => ['alipay', 'wechat_pay', 'paynow_online', 'duitnow', 'qrph_netbank', 'gcash_qr'],
        ],
    ];

    protected function http(): PendingRequest
    {
        return Http::withHeaders([
            'X-BUSINESS-API-KEY' => config('hitpay.api_key'),
            'X-Requested-With' => 'XMLHttpRequest',
        ])
            ->acceptJson()
            ->baseUrl(config('hitpay.base_url'))
            ->timeout(30)
            ->throw();
    }

    // --- Payment method discovery -------------------------------------------

    /** GET /v1/payment-methods?currency=<ccy>. Only status "enabled" can take payments now. */
    public function listPaymentMethods(string $currency): array
    {
        return $this->http()->get('/v1/payment-methods', ['currency' => strtolower($currency)])->json('data', []);
    }

    protected function isOnlineCard(array $method): bool
    {
        $code = $method['code'] ?? '';
        if (str_contains($code, 'present') || str_contains($code, 'reader')) {
            return false;
        }

        return str_contains($code, 'card') || preg_match('/card|visa|mastercard/i', $method['name'] ?? '') === 1;
    }

    /** Intersect a country preset with the methods enabled on this account. */
    public function resolveMethods(string $country, array $discovered): array
    {
        $preset = self::COUNTRY_PRESETS[$country];
        $enabled = array_values(array_filter($discovered, fn ($m) => ($m['status'] ?? null) === 'enabled'));
        $enabledCodes = array_column($enabled, 'code');

        $wanted = [];
        if ($preset['discover_card'] ?? false) {
            $override = config('hitpay.card_method_code');
            $wanted = $override
                ? [$override]
                : array_column(array_filter($enabled, fn ($m) => $this->isOnlineCard($m)), 'code');
        }
        $wanted = array_merge($wanted, $preset['methods'], $preset['verify_first'] ?? []);

        return array_values(array_unique(array_filter($wanted, fn ($c) => in_array($c, $enabledCodes, true))));
    }

    // --- Payment requests ---------------------------------------------------

    /**
     * POST /v1/payment-requests. Store the returned id, then redirect the buyer to url.
     * Omit payment_methods to offer every method enabled on the account.
     */
    public function createPaymentRequest(array $params): array
    {
        return $this->http()->asForm()->post('/v1/payment-requests', array_filter(
            $params,
            fn ($v) => $v !== null && $v !== []
        ))->json();
    }

    public function createCountryPaymentRequest(string $country, array $params): array
    {
        $currency = self::COUNTRY_PRESETS[$country]['currency'];
        $methods = $this->resolveMethods($country, $this->listPaymentMethods($currency));

        return $this->createPaymentRequest($params + [
            'currency' => $currency,
            'payment_methods' => $methods,
        ]);
    }

    // --- Webhooks -----------------------------------------------------------

    /** HMAC-SHA256 of the raw request body, keyed with the webhook endpoint's salt. */
    public static function verifySignature(string $rawBody, ?string $signature, string $salt): bool
    {
        return $signature !== null && $signature !== ''
            && hash_equals(hash_hmac('sha256', $rawBody, $salt), $signature);
    }

    /** Dedup key: <object>.<type>:<id>:<reference_number>[:<updated_at> for *.updated]. */
    public static function eventKey(string $object, string $type, array $payload): string
    {
        return implode(':', [
            "{$object}.{$type}",
            (string) ($payload['id'] ?? ''),
            (string) ($payload['reference_number'] ?? ''),
            $type === 'updated' ? (string) ($payload['updated_at'] ?? '') : '',
        ]);
    }

    // --- Reconciliation -----------------------------------------------------

    public function getPaymentRequest(string $id): array
    {
        return $this->http()->get("/v1/payment-requests/{$id}")->json();
    }

    public function getCharge(string $id): array
    {
        return $this->http()->get("/v1/charges/{$id}")->json();
    }

    public function listPaymentAttempts(string $chargeId, ?string $status = null): array
    {
        return $this->http()
            ->get("/v1/charges/{$chargeId}/payment-attempts", array_filter(['status' => $status]))
            ->json('data', []);
    }

    /** GET /v1/payouts/{payout_id}/charges, following the cursor until exhausted. */
    public function listPayoutCharges(string $payoutId): array
    {
        $charges = [];
        $cursor = null;
        do {
            $page = $this->http()
                ->get("/v1/payouts/{$payoutId}/charges", array_filter(['per_page' => 100, 'cursor' => $cursor]))
                ->json();
            $charges = array_merge($charges, $page['data'] ?? []);
            $cursor = $page['meta']['next_cursor'] ?? $page['next_cursor'] ?? null;
        } while ($cursor);

        return $charges;
    }
}
