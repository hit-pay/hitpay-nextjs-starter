<?php

// Add to routes/web.php, or `require __DIR__.'/hitpay.php';` from it.

use App\Http\Controllers\HitPayCheckoutController;
use App\Http\Controllers\HitPayWebhookController;
use Illuminate\Foundation\Http\Middleware\ValidateCsrfToken;
use Illuminate\Support\Facades\Route;

Route::post('/checkout/hitpay', [HitPayCheckoutController::class, 'store'])->name('checkout.hitpay');
Route::get('/checkout/complete', fn () => view('checkout.complete'))->name('checkout.complete');
Route::get('/payment-methods/{currency}', [HitPayCheckoutController::class, 'paymentMethods']);

// HitPay can't send a CSRF token. On Laravel 10, exclude this path in
// App\Http\Middleware\VerifyCsrfToken::$except instead.
Route::post('/webhooks/hitpay', HitPayWebhookController::class)
    ->withoutMiddleware([ValidateCsrfToken::class])
    ->name('webhooks.hitpay');
