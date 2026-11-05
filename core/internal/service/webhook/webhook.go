package webhook

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// Outbound webhooks: mail events (delivered, bounced, opened, clicked, ...)
// are collected from the statistics tables, queued per endpoint and POSTed as
// JSON. Each request is signed so receivers (n8n, CRMs, ...) can verify it:
//
//	X-BillionMail-Signature: sha256=hex(HMAC-SHA256(secret, timestamp + "." + body))
//	X-BillionMail-Timestamp: unix seconds
//	X-BillionMail-Event:     event name

const (
	EventDelivered    = "email.delivered"
	EventBounced      = "email.bounced"
	EventDeferred     = "email.deferred"
	EventOpened       = "email.opened"
	EventClicked      = "email.clicked"
	EventComplained   = "email.complained"
	EventReceived     = "email.received"
	EventUnsubscribed = "contact.unsubscribed"
	EventTest         = "webhook.test"

	maxAttempts = 6
)

// Events lists the events an endpoint can subscribe to.
var Events = []string{
	EventDelivered, EventBounced, EventDeferred, EventOpened, EventClicked,
	EventComplained, EventReceived, EventUnsubscribed,
}

// backoff is the wait (seconds) after the n-th failed attempt.
var backoff = []int64{60, 300, 1800, 7200, 21600}

// NextRetry returns the delay before the next attempt, and false once the
// delivery should be given up.
func NextRetry(attempts int) (int64, bool) {
	if attempts >= maxAttempts {
		return 0, false
	}
	i := attempts - 1
	if i < 0 {
		i = 0
	}
	if i >= len(backoff) {
		i = len(backoff) - 1
	}
	return backoff[i], true
}

// Sign returns the signature header value for a payload.
func Sign(secret string, timestamp int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// NewSecret generates a signing secret.
func NewSecret() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return "whsec_" + hex.EncodeToString(b)
}

// ParseEvents normalises a subscription list; an empty list means all events.
func ParseEvents(in []string) ([]string, error) {
	known := map[string]bool{}
	for _, e := range Events {
		known[e] = true
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, e := range in {
		e = strings.TrimSpace(e)
		if e == "" || seen[e] {
			continue
		}
		if !known[e] {
			return nil, errors.New("Unknown event: " + e)
		}
		seen[e] = true
		out = append(out, e)
	}
	return out, nil
}

// Subscribed reports whether a stored event list ("" = all) includes event.
func Subscribed(stored, event string) bool {
	if strings.TrimSpace(stored) == "" {
		return true
	}
	for _, e := range strings.Split(stored, ",") {
		if strings.TrimSpace(e) == event {
			return true
		}
	}
	return false
}

// ValidateURL accepts absolute http(s) URLs only.
func ValidateURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("The URL must start with http:// or https://")
	}
	return nil
}

// SendStatusEvent maps a Postfix delivery status to an event.
func SendStatusEvent(status string) string {
	switch status {
	case "sent":
		return EventDelivered
	case "bounced":
		return EventBounced
	case "deferred":
		return EventDeferred
	}
	return ""
}
