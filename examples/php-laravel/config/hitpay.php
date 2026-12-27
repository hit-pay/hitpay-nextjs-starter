<?php

return [
    'api_key' => env('HITPAY_API_KEY'),
    'webhook_salt' => env('HITPAY_WEBHOOK_SALT'),
    'base_url' => env('HITPAY_ENV', 'sandbox') === 'live'
        ? 'https://api.hit-pay.com'
        : 'https://api.sandbox.hit-pay.com',
    // Optional: pin the AU/HK card code instead of discovering it.
    'card_method_code' => env('HITPAY_CARD_METHOD_CODE'),
];
