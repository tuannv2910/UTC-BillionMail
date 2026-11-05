package mailbox_portal

import (
	"testing"
	"time"
)

func TestTokenRoundTrip(t *testing.T) {
	secret = func() []byte { return []byte("test-secret") }
	tok, ttl, err := IssueToken("bob@a.com", "$1$old", time.Now())
	if err != nil || ttl <= 0 {
		t.Fatal(err)
	}
	email, pv, err := ParseToken("Bearer " + tok)
	if err != nil || email != "bob@a.com" {
		t.Fatalf("got %q %v", email, err)
	}
	if !SessionValid(1, "$1$old", pv) {
		t.Error("fresh token should match its mailbox")
	}
	if SessionValid(1, "$1$new", pv) {
		t.Error("token must stop working after a password change")
	}
	if SessionValid(0, "$1$old", pv) {
		t.Error("token must stop working once the mailbox is disabled")
	}

	expired, _, _ := IssueToken("bob@a.com", "$1$old", time.Now().Add(-13*time.Hour))
	if _, _, err := ParseToken(expired); err == nil {
		t.Error("expired token accepted")
	}

	secret = func() []byte { return []byte("other") }
	if _, _, err := ParseToken(tok); err == nil {
		t.Error("token signed with another secret accepted")
	}
	if _, _, err := ParseToken(""); err == nil {
		t.Error("empty token accepted")
	}
}

func TestCleanForwardTargets(t *testing.T) {
	out, err := CleanForwardTargets("me@a.com", []string{"x@b.com, ME@a.com", "y@c.org", "x@b.com"})
	if err != nil || len(out) != 2 || out[0] != "x@b.com" || out[1] != "y@c.org" {
		t.Fatalf("got %v %v", out, err)
	}
	if _, err := CleanForwardTargets("me@a.com", []string{"not-an-email"}); err == nil {
		t.Error("invalid address accepted")
	}
	many := make([]string, 0, 11)
	for i := 0; i < 11; i++ {
		many = append(many, string(rune('a'+i))+"@x.com")
	}
	if _, err := CleanForwardTargets("me@a.com", many); err == nil {
		t.Error("too many targets accepted")
	}
}
