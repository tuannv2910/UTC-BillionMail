package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestSign(t *testing.T) {
	body := []byte(`{"event":"email.opened"}`)
	got := Sign("secret", 1700000000, body)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write([]byte("1700000000." + string(body)))
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if got != want {
		t.Fatalf("Sign = %s, want %s", got, want)
	}
	if Sign("other", 1700000000, body) == got {
		t.Fatal("signature must depend on the secret")
	}
}

func TestNextRetry(t *testing.T) {
	if d, ok := NextRetry(1); !ok || d != 60 {
		t.Fatalf("first retry: %d %v", d, ok)
	}
	if d, ok := NextRetry(5); !ok || d != 21600 {
		t.Fatalf("fifth retry: %d %v", d, ok)
	}
	if _, ok := NextRetry(maxAttempts); ok {
		t.Fatal("must give up after the last attempt")
	}
}

func TestParseEventsAndSubscribed(t *testing.T) {
	ev, err := ParseEvents([]string{" email.opened", "email.opened", "", EventBounced})
	if err != nil || strings.Join(ev, ",") != "email.opened,email.bounced" {
		t.Fatalf("ParseEvents = %v %v", ev, err)
	}
	if _, err := ParseEvents([]string{"email.nope"}); err == nil {
		t.Fatal("unknown event accepted")
	}
	if !Subscribed("", EventClicked) {
		t.Fatal("empty list means every event")
	}
	if !Subscribed("email.opened,email.clicked", EventClicked) || Subscribed("email.opened", EventClicked) {
		t.Fatal("Subscribed mismatch")
	}
}

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"https://hooks.example.com/x", "http://10.0.0.5:5678/webhook"} {
		if err := ValidateURL(ok); err != nil {
			t.Errorf("%s rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "ftp://x", "example.com/hook", "https://"} {
		if ValidateURL(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSendStatusEvent(t *testing.T) {
	if SendStatusEvent("sent") != EventDelivered || SendStatusEvent("bounced") != EventBounced ||
		SendStatusEvent("deferred") != EventDeferred || SendStatusEvent("expired") != "" {
		t.Fatal("status mapping wrong")
	}
}

func TestNewSecret(t *testing.T) {
	a, b := NewSecret(), NewSecret()
	if a == b || !strings.HasPrefix(a, "whsec_") {
		t.Fatalf("bad secrets %s %s", a, b)
	}
}
