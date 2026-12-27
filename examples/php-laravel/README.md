# HitPay REST examples: PHP / Laravel

Laravel's HTTP client (`Http::withHeaders`) with no HitPay SDK, plus a framework-free PHP webhook in [`plain-php/`](plain-php/). The files mirror a Laravel app's layout, so you can copy them into place.

| File | What it does |
| :- | :- |
| `config/hitpay.php` | Reads `HITPAY_API_KEY`, `HITPAY_WEBHOOK_SALT`, `HITPAY_ENV` |
| `app/Services/HitPay/HitPay.php` | Client, country presets, discovery, signature check, event key, reconciliation calls |
| `app/Http/Controllers/HitPayCheckoutController.php` | Creates a payment request and redirects to HitPay checkout |
| `app/Http/Controllers/HitPayWebhookController.php` | `Hitpay-Signature` verification plus claim-once dedup with `insertOrIgnore` in a transaction |
| `app/Console/Commands/HitPayReconcile.php` | `php artisan hitpay:reconcile payment-request|payout <id>` |
| `database/migrations/..._create_hitpay_webhook_events_table.php` | Claim table with a primary key on `event_key` |
| `routes/hitpay.php` | Routes. The webhook skips CSRF |
| `plain-php/webhook.php` | Same webhook flow with PDO and no framework |

```bash
cp -r app config database routes /path/to/your-laravel-app/
echo "require __DIR__.'/hitpay.php';" >> /path/to/your-laravel-app/routes/web.php
php artisan migrate
```

```dotenv
HITPAY_API_KEY=your_sandbox_api_key
HITPAY_WEBHOOK_SALT=your_webhook_salt
HITPAY_ENV=sandbox
```

Read the raw body with `$request->getContent()` for signature verification, not `$request->all()`. On Laravel 10, add `webhooks/hitpay` to `VerifyCsrfToken::$except` instead of using `ValidateCsrfToken`.

Plain PHP:

```bash
HITPAY_WEBHOOK_SALT=... php -S 0.0.0.0:8000 plain-php/webhook.php
```

See [`../README.md`](../README.md) for the country × payment rail matrix.
