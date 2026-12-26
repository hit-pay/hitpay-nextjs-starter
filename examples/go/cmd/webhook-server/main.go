// HITPAY_WEBHOOK_SALT=... go run ./cmd/webhook-server
//
// Verifies Hitpay-Signature over the raw body, then claims each event once.
// The mutex-guarded map stands in for a table with a unique key; in
// production, INSERT ... ON CONFLICT DO NOTHING inside the same transaction as
// your fulfilment write (see examples/README.md).
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/hit-pay/hitpay-nextjs-starter/examples/go/hitpay"
)

type claims struct {
	mu   sync.Mutex
	seen map[string]bool
}

// run executes fn only if key has not been claimed; a failed fn releases the claim.
func (c *claims) run(key string, fn func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen[key] {
		return nil
	}
	if err := fn(); err != nil {
		return err
	}
	c.seen[key] = true
	return nil
}

func applyEvent(name string, p map[string]any) error {
	// Check status, amount, currency and reference_number against your stored
	// order before fulfilling. Never confirm a payment from redirect_url.
	switch {
	case name == "payment_request.completed" && p["status"] == "completed":
		log.Printf("paid: payment_request=%v ref=%v", p["id"], p["reference_number"])
	case name == "charge.created" && p["status"] == "succeeded":
		log.Printf("charge: %v payment_request=%v", p["id"], p["payment_request_id"])
	case name == "payout.created" || name == "payout.failed":
		log.Printf("%s: %v (reconcile with go run ./cmd/reconcile payout %v)", name, p["id"], p["id"])
	}
	return nil
}

func main() {
	salt := os.Getenv("HITPAY_WEBHOOK_SALT")
	if salt == "" {
		log.Fatal("HITPAY_WEBHOOK_SALT is not set")
	}
	store := &claims{seen: map[string]bool{}}

	http.HandleFunc("/webhooks/hitpay", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if !hitpay.VerifySignature(raw, r.Header.Get("Hitpay-Signature"), salt) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var payload map[string]any
		if err := json.Unmarshal(raw, &payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		obj, typ := r.Header.Get("Hitpay-Event-Object"), r.Header.Get("Hitpay-Event-Type")
		key := hitpay.EventKey(obj, typ, payload)
		if err := store.run(key, func() error { return applyEvent(obj+"."+typ, payload) }); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	addr := ":" + envOr("PORT", "8000")
	log.Printf("Listening on http://0.0.0.0%s/webhooks/hitpay", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
