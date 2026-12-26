package hitpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"id":"abc","status":"completed"}`)
	mac := hmac.New(sha256.New, []byte("salt"))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))
	if !VerifySignature(body, sig, "salt") {
		t.Fatal("valid signature rejected")
	}
	if VerifySignature(append(body, ' '), sig, "salt") || VerifySignature(body, "", "salt") {
		t.Fatal("invalid signature accepted")
	}
}

func TestEventKey(t *testing.T) {
	p := map[string]any{"id": "ch_1", "reference_number": "order_1", "updated_at": "2026-01-01T00:00:00+08:00"}
	if got := EventKey("charge", "created", p); got != "charge.created:ch_1:order_1:" {
		t.Fatalf("got %q", got)
	}
	if got := EventKey("charge", "updated", p); got != "charge.updated:ch_1:order_1:2026-01-01T00:00:00+08:00" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveMethods(t *testing.T) {
	name := func(s string) *string { return &s }
	discovered := []PaymentMethod{
		{Code: "stripe_au", Name: name("Visa, Mastercard"), Status: "enabled"},
		{Code: "card_present", Name: name("Card Terminal"), Status: "enabled"},
		{Code: "paynow_online", Status: "enabled"},
		{Code: "duitnow", Status: "pending_approval"},
		{Code: "wechat_pay", Status: "disabled"},
	}
	if got, want := ResolveMethods("AU", discovered), []string{"stripe_au", "paynow_online"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNoPayID(t *testing.T) {
	for country, p := range CountryPresets {
		for _, code := range append(append([]string{}, p.Methods...), p.VerifyFirst...) {
			if strings.Contains(code, "payid") {
				t.Fatalf("%s preset contains %s", country, code)
			}
		}
	}
}
