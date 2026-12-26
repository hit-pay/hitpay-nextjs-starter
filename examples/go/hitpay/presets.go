package hitpay

import (
	"os"
	"regexp"
	"strings"
)

type CountryPreset struct {
	Currency string
	Methods  []string
	// DiscoverCard: the card code differs per account, so read it from
	// GET /v1/payment-methods instead of hard-coding it.
	DiscoverCard bool
	// VerifyFirst codes are only sent when discovery returns them as enabled.
	VerifyFirst []string
}

// CountryPresets covers the live HitPay markets. Borderless QR rails
// (paynow_online, duitnow, qrph_netbank, gcash_qr) are paid in the customer's
// home currency and settled to you in AUD or HKD.
var CountryPresets = map[string]CountryPreset{
	"SG": {Currency: "SGD", Methods: []string{"card", "paynow_online", "grabpay_direct"}},
	"MY": {Currency: "MYR", Methods: []string{"card", "fpx", "duitnow", "touch_n_go"}},
	// PHP only: no multi-currency or USD cards. Apple Pay / Google Pay are terminal-only.
	"PH": {Currency: "PHP", Methods: []string{"card_cybersource", "qrph_netbank", "gcash", "gcash_qr"}},
	// No Australian domestic alternative payment methods are offered.
	"AU": {
		Currency:     "AUD",
		DiscoverCard: true,
		Methods:      []string{"paynow_online", "duitnow", "qrph_netbank", "gcash_qr"},
		VerifyFirst:  []string{"wechat_pay"},
	},
	"HK": {
		Currency:     "HKD",
		DiscoverCard: true,
		Methods:      []string{"alipay", "wechat_pay", "paynow_online", "duitnow", "qrph_netbank", "gcash_qr"},
	},
}

var cardName = regexp.MustCompile(`(?i)card|visa|mastercard`)

func isOnlineCard(m PaymentMethod) bool {
	if strings.Contains(m.Code, "present") || strings.Contains(m.Code, "reader") {
		return false
	}
	return strings.Contains(m.Code, "card") || (m.Name != nil && cardName.MatchString(*m.Name))
}

// ResolveMethods intersects a country preset with the methods enabled on the account.
func ResolveMethods(country string, discovered []PaymentMethod) []string {
	preset := CountryPresets[country]
	enabled := map[string]bool{}
	var wanted []string
	for _, m := range discovered {
		if m.Status != "enabled" {
			continue
		}
		enabled[m.Code] = true
		if preset.DiscoverCard && os.Getenv("HITPAY_CARD_METHOD_CODE") == "" && isOnlineCard(m) {
			wanted = append(wanted, m.Code)
		}
	}
	if override := os.Getenv("HITPAY_CARD_METHOD_CODE"); preset.DiscoverCard && override != "" {
		wanted = append(wanted, override)
	}
	wanted = append(wanted, preset.Methods...)
	wanted = append(wanted, preset.VerifyFirst...)

	seen := map[string]bool{}
	var out []string
	for _, code := range wanted {
		if enabled[code] && !seen[code] {
			seen[code] = true
			out = append(out, code)
		}
	}
	return out
}
