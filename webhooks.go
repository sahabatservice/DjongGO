package djonggo

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Webhooks signs, verifies, and dispatches HMAC-SHA256 authenticated webhook payloads
// with replay-window protection and SSRF URL enforcement.
type Webhooks struct {
	secret []byte
	client *http.Client
}

// NewWebhooks creates a Webhooks helper keyed with secret.
func NewWebhooks(secret string) *Webhooks {
	return &Webhooks{
		secret: []byte(secret),
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Sign computes a hex-encoded HMAC-SHA256 signature over "<ts>.<payload>".
func (w *Webhooks) Sign(payload []byte, ts int64) string {
	mac := hmac.New(sha256.New, w.secret)
	_, _ = mac.Write([]byte(strconv.FormatInt(ts, 10)))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks an HMAC-SHA256 webhook signature in constant time and enforces
// a replay window of maxAgeSec seconds when maxAgeSec > 0.
func (w *Webhooks) Verify(payload []byte, sig string, ts int64, maxAgeSec int64) bool {
	if maxAgeSec > 0 {
		diff := time.Now().Unix() - ts
		if diff < 0 {
			diff = -diff
		}
		if diff > maxAgeSec {
			return false
		}
	}
	provided := strings.TrimPrefix(strings.TrimSpace(sig), "sha256=")
	if provided == "" {
		return false
	}
	expected := w.Sign(payload, ts)
	return hmac.Equal([]byte(expected), []byte(provided))
}

// Send dispatches a signed POST webhook to targetURL after validating it against IsSafeExternalURL.
func (w *Webhooks) Send(targetURL string, payload []byte) (*http.Response, error) {
	if !IsSafeExternalURL(targetURL) {
		return nil, errors.New("webhook URL blocked by SSRF guard")
	}
	ts := time.Now().Unix()
	sig := w.Sign(payload, ts)

	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("X-Webhook-Signature", "sha256="+sig)

	client := w.client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return client.Do(req)
}
