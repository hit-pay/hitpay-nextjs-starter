// HITPAY_API_KEY=... go run ./cmd/list-payment-methods aud
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hit-pay/hitpay-nextjs-starter/examples/go/hitpay"
)

func main() {
	currency := "sgd"
	if len(os.Args) > 1 {
		currency = os.Args[1]
	}
	client, err := hitpay.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	methods, err := client.ListPaymentMethods(context.Background(), currency)
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range methods {
		name := ""
		if m.Name != nil {
			name = *m.Name
		}
		fmt.Printf("%-28s %-22s %s\n", m.Code, m.Status, name)
	}
}
