<?php

namespace App\Http\Controllers;

use App\Services\HitPay\HitPay;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;

class HitPayCheckoutController extends Controller
{
    public function __construct(private HitPay $hitpay)
    {
    }

    /** POST /checkout/hitpay {country, amount, order_id} */
    public function store(Request $request): RedirectResponse
    {
        $data = $request->validate([
            'country' => ['required', Rule::in(array_keys(HitPay::COUNTRY_PRESETS))],
            'amount' => ['required', 'numeric', 'min:0.3'],
            'order_id' => ['required', 'string', 'max:255'],
        ]);

        $paymentRequest = $this->hitpay->createCountryPaymentRequest($data['country'], [
            'amount' => number_format((float) $data['amount'], 2, '.', ''),
            'reference_number' => $data['order_id'],
            'redirect_url' => route('checkout.complete'),
        ]);

        // Persist $paymentRequest['id'] against the order before redirecting.
        // Confirm payment from the webhook, never from redirect_url.

        return redirect()->away($paymentRequest['url']);
    }

    /** GET /payment-methods/{currency} */
    public function paymentMethods(string $currency): array
    {
        return $this->hitpay->listPaymentMethods($currency);
    }
}
