package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

const DeliverySignatureHeader = "X-Whisk-Delivery-Signature"

func DeliverySignature(key []byte, id, receivedAt string, body []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(id))
	m.Write([]byte("\n"))
	m.Write([]byte(receivedAt))
	m.Write([]byte("\n"))
	m.Write(body)
	return "v1=" + hex.EncodeToString(m.Sum(nil))
}

func VerifyDelivery(key []byte, h http.Header, body []byte) string {
	id, receivedAt, sig := h.Get("X-Whisk-Webhook-Id"), h.Get("X-Whisk-Webhook-Received-At"), h.Get(DeliverySignatureHeader)
	switch {
	case len(key) == 0:
		return "no_key"
	case h.Get("X-Whisk-Service-App") != "":
		return "service_app"
	case id == "" || receivedAt == "" || !strings.HasPrefix(sig, "v1="):
		return "missing"
	case !hmac.Equal([]byte(sig), []byte(DeliverySignature(key, id, receivedAt, body))):
		return "mismatch"
	}
	return ""
}
