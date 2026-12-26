// HITPAY_API_KEY=... go run ./cmd/create-payment-request SG 49.90 order_123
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
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: create-payment-request <SG|MY|PH|AU|HK> <amount> <reference_number>")
		os.Exit(1)
	}
	client, err := hitpay.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	pr, err := client.CreateCountryPaymentRequest(context.Background(), os.Args[1], hitpay.CreatePaymentRequestInput{
		Amount:          os.Args[2],
		ReferenceNumber: os.Args[3],
		RedirectURL:     "https://example.com/checkout/complete",
	})
	if err != nil {
		log.Fatal(err)
	}
	// Persist pr.ID against your order before redirecting the buyer to pr.URL.
	out, _ := json.MarshalIndent(map[string]any{
		"id": pr.ID, "status": pr.Status, "payment_methods": pr.PaymentMethods, "url": pr.URL,
	}, "", "  ")
	fmt.Println(string(out))
}
