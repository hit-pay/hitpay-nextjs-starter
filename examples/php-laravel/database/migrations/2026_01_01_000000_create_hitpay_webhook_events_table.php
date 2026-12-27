<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('hitpay_webhook_events', function (Blueprint $table) {
            $table->string('event_key', 512)->primary();
            $table->string('event_type');
            $table->string('object_id');
            $table->string('reference')->nullable();
            $table->timestamp('received_at')->useCurrent();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('hitpay_webhook_events');
    }
};
