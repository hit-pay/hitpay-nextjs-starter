package hitpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// VerifySignature checks Hitpay-Signature: hex HMAC-SHA256 of the raw request
// body, keyed with the webhook endpoint's salt. Compare before parsing JSON.
func VerifySignature(rawBody []byte, signature, salt string) bool {
	if signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(salt))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// EventKey builds the dedup key:
// <object>.<type>:<id>:<reference_number>[:<updated_at> for *.updated].
func EventKey(eventObject, eventType string, payload map[string]any) string {
	str := func(k string) string {
		if v, ok := payload[k]; ok && v != nil {
			return fmt.Sprint(v)
		}
		return ""
	}
	updatedAt := ""
	if eventType == "updated" {
		updatedAt = str("updated_at")
	}
	return strings.Join([]string{eventObject + "." + eventType, str("id"), str("reference_number"), updatedAt}, ":")
}
