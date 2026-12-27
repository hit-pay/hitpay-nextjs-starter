<?php

/**
 * Framework-free HitPay webhook endpoint (PHP 8.1+, PDO).
 *
 *   HITPAY_WEBHOOK_SALT=... php -S 0.0.0.0:8000 webhook.php
 *
 * Uses SQLite by default; point HITPAY_EVENTS_DSN at MySQL or Postgres in production.
 */

function verify_hitpay_signature(string $rawBody, ?string $signature, string $salt): bool
{
    return $signature !== null && $signature !== ''
        && hash_equals(hash_hmac('sha256', $rawBody, $salt), $signature);
}

function hitpay_event_key(string $object, string $type, array $payload): string
{
    return implode(':', [
        "{$object}.{$type}",
        (string) ($payload['id'] ?? ''),
        (string) ($payload['reference_number'] ?? ''),
        $type === 'updated' ? (string) ($payload['updated_at'] ?? '') : '',
    ]);
}

if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    http_response_code(405);
    exit;
}

$raw = file_get_contents('php://input');
if (! verify_hitpay_signature($raw, $_SERVER['HTTP_HITPAY_SIGNATURE'] ?? null, (string) getenv('HITPAY_WEBHOOK_SALT'))) {
    http_response_code(401);
    exit('Invalid signature');
}

$payload = json_decode($raw, true) ?? [];
$object = $_SERVER['HTTP_HITPAY_EVENT_OBJECT'] ?? '';
$type = $_SERVER['HTTP_HITPAY_EVENT_TYPE'] ?? '';
$event = "{$object}.{$type}";

$pdo = new PDO(getenv('HITPAY_EVENTS_DSN') ?: 'sqlite:' . __DIR__ . '/hitpay_events.sqlite3');
$pdo->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
$pdo->exec('CREATE TABLE IF NOT EXISTS hitpay_webhook_events (
    event_key   VARCHAR(512) PRIMARY KEY,
    event_type  VARCHAR(255) NOT NULL,
    object_id   VARCHAR(255) NOT NULL,
    reference   VARCHAR(255),
    received_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
)');

$columns = 'hitpay_webhook_events (event_key, event_type, object_id, reference) VALUES (?, ?, ?, ?)';
$claimSql = match ($pdo->getAttribute(PDO::ATTR_DRIVER_NAME)) {
    'mysql' => "INSERT IGNORE INTO {$columns}",
    'pgsql' => "INSERT INTO {$columns} ON CONFLICT (event_key) DO NOTHING",
    default => "INSERT OR IGNORE INTO {$columns}",
};

try {
    $pdo->beginTransaction();
    $claim = $pdo->prepare($claimSql);
    $claim->execute([hitpay_event_key($object, $type, $payload), $event, (string) ($payload['id'] ?? ''), $payload['reference_number'] ?? null]);

    if ($claim->rowCount() === 1) {
        // Check status, amount, currency and reference_number against your
        // order, then fulfil it here, inside the same transaction.
        error_log("HitPay {$event} " . ($payload['id'] ?? ''));
    }
    $pdo->commit();
} catch (Throwable $e) {
    if ($pdo->inTransaction()) {
        $pdo->rollBack();
    }
    http_response_code(500);
    exit;
}

http_response_code(200);
echo 'OK';
