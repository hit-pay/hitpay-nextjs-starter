<?php

namespace App\Console\Commands;

use App\Services\HitPay\HitPay;
use Illuminate\Console\Command;

/**
 * php artisan hitpay:reconcile payment-request <request_id>
 * php artisan hitpay:reconcile payout <payout_id>
 *
 * Match on IDs, not amounts.
 */
class HitPayReconcile extends Command
{
    protected $signature = 'hitpay:reconcile {kind : payment-request|payout} {id}';

    protected $description = 'Trace a HitPay payment from order to bank payout';

    public function handle(HitPay $hitpay): int
    {
        $id = $this->argument('id');

        $result = match ($this->argument('kind')) {
            'payment-request' => $this->paymentRequest($hitpay, $id),
            'payout' => [
                'payout_id' => $id,
                // Mark each charge as settled by this payout in your ledger.
                'charge_ids' => array_column($hitpay->listPayoutCharges($id), 'id'),
            ],
            default => null,
        };

        if ($result === null) {
            $this->error('kind must be payment-request or payout');

            return self::FAILURE;
        }

        $this->line(json_encode($result, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES));

        return self::SUCCESS;
    }

    private function paymentRequest(HitPay $hitpay, string $id): array
    {
        $request = $hitpay->getPaymentRequest($id);

        $charges = array_map(function (array $payment) use ($hitpay) {
            $charge = $hitpay->getCharge($payment['id']);

            return [
                'charge_id' => $charge['id'],
                'status' => $charge['status'] ?? null,
                'amount' => $charge['amount'] ?? null,
                'currency' => $charge['currency'] ?? null,
                'all_inclusive_fee' => $charge['all_inclusive_fee'] ?? null,
                'failed_attempts' => $hitpay->listPaymentAttempts($payment['id'], 'failed'),
            ];
        }, $request['payments'] ?? []);

        return [
            'payment_request_id' => $request['id'],
            'reference_number' => $request['reference_number'] ?? null,
            'status' => $request['status'] ?? null,
            'charges' => $charges,
        ];
    }
}
