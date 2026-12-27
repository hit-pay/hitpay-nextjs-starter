// HITPAY_API_KEY=... go run ./cmd/reconcile payment-request <request_id>
// HITPAY_API_KEY=... go run ./cmd/reconcile payout <payout_id>
//
// Match on IDs, not amounts.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/hit-pay/hitpay-nextjs-starter/examples/go/hitpay"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: reconcile <payment-request|payout> <id>")
		os.Exit(1)
	}
	client, err := hitpay.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	var result any
	switch os.Args[1] {
	case "payment-request":
		result, err = reconcilePaymentRequest(ctx, client, os.Args[2])
	case "payout":
		result, err = reconcilePayout(ctx, client, os.Args[2])
	default:
		log.Fatalf("unknown kind %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
}

func reconcilePaymentRequest(ctx context.Context, c *hitpay.Client, id string) (map[string]any, error) {
	pr, err := c.GetPaymentRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	var charges []map[string]any
	for _, p := range pr.Payments {
		charge, err := c.GetCharge(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		failed, err := c.ListPaymentAttempts(ctx, p.ID, "failed")
		if err != nil {
			return nil, err
		}
		charges = append(charges, map[string]any{
			"charge_id":         charge["id"],
			"status":            charge["status"],
			"amount":            charge["amount"],
			"currency":          charge["currency"],
			"all_inclusive_fee": charge["all_inclusive_fee"],
			"failed_attempts":   failed,
		})
	}
	return map[string]any{
		"payment_request_id": pr.ID,
		"reference_number":   pr.ReferenceNumber,
		"status":             pr.Status,
		"charges":            charges,
	}, nil
}

func reconcilePayout(ctx context.Context, c *hitpay.Client, payoutID string) (map[string]any, error) {
	charges, err := c.ListPayoutCharges(ctx, payoutID)
	if err != nil {
		return nil, err
	}
	ids := make([]any, 0, len(charges))
	for _, ch := range charges {
		ids = append(ids, ch["id"])
	}
	// Mark each charge as settled by payoutID in your ledger.
	return map[string]any{"payout_id": payoutID, "charge_ids": ids}, nil
}
