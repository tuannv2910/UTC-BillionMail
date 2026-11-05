package rbac

import (
	"strings"
	"testing"
)

func TestNewApiKeyValue(t *testing.T) {
	a, err := NewApiKeyValue()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewApiKeyValue()
	if a == b {
		t.Fatal("keys must be random")
	}
	if !strings.HasPrefix(a, ApiKeyPrefix) || len(a) != len(ApiKeyPrefix)+apiKeyRandomBytes*2 {
		t.Fatalf("unexpected key format %q", a)
	}
	if !IsApiKey(a) {
		t.Fatal("generated key not recognised")
	}
	if HashApiKey(a) == HashApiKey(b) || len(HashApiKey(a)) != 64 {
		t.Fatal("hash must be a distinct sha256 hex")
	}
}

func TestIsApiKey(t *testing.T) {
	cases := map[string]bool{
		"bm_abc":           true,
		"eyJhbGci.eyJ.sig": false,
		"bm_a.b.c":         false,
		"":                 false,
		"abc":              false,
	}
	for in, want := range cases {
		if got := IsApiKey(in); got != want {
			t.Errorf("IsApiKey(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestApiKeyFromRequest(t *testing.T) {
	if got := ApiKeyFromRequest(" bm_x ", "Bearer bm_y"); got != "bm_x" {
		t.Errorf("X-API-Key should win, got %q", got)
	}
	if got := ApiKeyFromRequest("", "Bearer bm_y"); got != "bm_y" {
		t.Errorf("bearer key not read, got %q", got)
	}
	if got := ApiKeyFromRequest("", "Bearer eyJ.a.b"); got != "" {
		t.Errorf("JWT must not be treated as API key, got %q", got)
	}
	if got := ApiKeyFromRequest("", ""); got != "" {
		t.Errorf("empty headers, got %q", got)
	}
}

func TestApiKeyUsable(t *testing.T) {
	if err := ApiKeyUsable(1, 0, 100); err != nil {
		t.Errorf("never-expiring key rejected: %v", err)
	}
	if err := ApiKeyUsable(0, 0, 100); err != ErrApiKeyInvalid {
		t.Errorf("disabled key accepted: %v", err)
	}
	if err := ApiKeyUsable(1, 100, 100); err != ErrApiKeyExpired {
		t.Errorf("expired key accepted: %v", err)
	}
	if err := ApiKeyUsable(1, 101, 100); err != nil {
		t.Errorf("valid key rejected: %v", err)
	}
}

func TestNormalizeApiKeyRate(t *testing.T) {
	if NormalizeApiKeyRate(0) != DefaultApiKeyRate || NormalizeApiKeyRate(-5) != DefaultApiKeyRate {
		t.Error("non-positive rate should use the default")
	}
	if NormalizeApiKeyRate(1e6) != MaxApiKeyRate {
		t.Error("rate should be capped")
	}
	if NormalizeApiKeyRate(120) != 120 {
		t.Error("valid rate changed")
	}
}

func TestApiKeyForbiddenPath(t *testing.T) {
	for _, p := range []string{"/api/api_key/create", "/api/users/accounts", "/api/role/list"} {
		if !ApiKeyForbiddenPath(p) {
			t.Errorf("%s should be forbidden for API keys", p)
		}
	}
	for _, p := range []string{"/api/contact/list", "/api/batch_mail/task/create", "/api/automation/list"} {
		if ApiKeyForbiddenPath(p) {
			t.Errorf("%s should be allowed for API keys", p)
		}
	}
}
