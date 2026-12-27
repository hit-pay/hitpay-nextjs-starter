<?php

namespace App\Http\Controllers;

use App\Services\HitPay\HitPay;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;

class HitPayWebhookController extends Controller
{
    /** POST /webhooks/hitpay */
    public function __invoke(Request $request): Response
    {
        $raw = $request->getContent();
        if (! HitPay::verifySignature($raw, $request->header('Hitpay-Signature'), (string) config('hitpay.webhook_salt'))) {
            return response('Invalid signature', 401);
        }

        $payload = json_decode($raw, true) ?? [];
        $object = (string) $request->header('Hitpay-Event-Object');
        $type = (string) $request->header('Hitpay-Event-Type');
        $event = "{$object}.{$type}";
        $key = HitPay::eventKey($object, $type, $payload);

        // The claim and the business write share one transaction; the primary
        // key makes concurrent deliveries of the same event apply once. If the
        // transaction rolls back, the claim does too and HitPay's retry wins.
        DB::transaction(function () use ($key, $event, $payload) {
            $claimed = DB::table('hitpay_webhook_events')->insertOrIgnore([
                'event_key' => $key,
                'event_type' => $event,
                'object_id' => (string) ($payload['id'] ?? ''),
                'reference' => $payload['reference_number'] ?? null,
                'received_at' => now(),
            ]);

            if ($claimed === 1) {
                $this->applyEvent($event, $payload);
            }
        });

        return response('OK', 200);
    }

    /**
     * Check status, amount, currency and reference_number against your stored
     * order before fulfilling.
     */
    protected function applyEvent(string $event, array $payload): void
    {
        match (true) {
            $event === 'payment_request.completed' && ($payload['status'] ?? null) === 'completed' =>
                Log::info('HitPay paid', ['payment_request' => $payload['id'], 'ref' => $payload['reference_number'] ?? null]),
            $event === 'charge.created' && ($payload['status'] ?? null) === 'succeeded' =>
                Log::info('HitPay charge', ['charge' => $payload['id'], 'payment_request' => $payload['payment_request_id'] ?? null]),
            in_array($event, ['payout.created', 'payout.failed'], true) =>
                Log::info("HitPay {$event}", ['payout' => $payload['id']]),
            default => null,
        };
    }
}
