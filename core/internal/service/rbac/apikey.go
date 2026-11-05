package rbac

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"billionmail-core/internal/service/public"

	"github.com/gogf/gf/v2/frame/g"
)

// API keys give scripts and other systems access to the admin API. A key acts
// as the account that created it, so the account's roles limit what it can do.
// Only a SHA-256 hash of the key is stored; the plain key is shown once.

const (
	ApiKeyPrefix       = "bm_"
	apiKeyRandomBytes  = 24
	apiKeyShownPrefix  = 10
	DefaultApiKeyRate  = 60
	MaxApiKeyRate      = 6000
	apiKeyCacheSeconds = 30
	apiKeyTouchSeconds = 60
)

var (
	ErrApiKeyInvalid     = errors.New("Invalid API key")
	ErrApiKeyExpired     = errors.New("API key has expired")
	ErrApiKeyRateLimited = errors.New("API rate limit exceeded, please retry later")
)

// ApiKey is an API key as listed in the UI (never includes the key itself).
type ApiKey struct {
	Id         int64  `json:"id"`
	Name       string `json:"name"`
	KeyPrefix  string `json:"key_prefix"`
	AccountId  int64  `json:"account_id"`
	Username   string `json:"username"`
	RateLimit  int    `json:"rate_limit" dc:"Requests per minute"`
	ExpiresAt  int64  `json:"expires_at" dc:"Unix time, 0 = never"`
	Active     int    `json:"active"`
	LastUsedAt int64  `json:"last_used_at"`
	CreateTime int64  `json:"create_time"`
}

// IsApiKey reports whether a credential looks like an API key (not a JWT).
func IsApiKey(raw string) bool {
	return strings.HasPrefix(raw, ApiKeyPrefix) && !strings.Contains(raw, ".")
}

// HashApiKey returns the stored form of a key.
func HashApiKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// NewApiKeyValue generates a random key.
func NewApiKeyValue() (string, error) {
	b := make([]byte, apiKeyRandomBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return ApiKeyPrefix + hex.EncodeToString(b), nil
}

// ApiKeyFromRequest extracts a key from X-API-Key or "Authorization: Bearer bm_...".
func ApiKeyFromRequest(xApiKey, authorization string) string {
	if k := strings.TrimSpace(xApiKey); k != "" {
		return k
	}
	k := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(authorization), "Bearer "))
	if IsApiKey(k) {
		return k
	}
	return ""
}

// ApiKeyForbiddenPath reports paths an API key may never call, so a leaked key
// cannot mint new keys or accounts for itself.
func ApiKeyForbiddenPath(path string) bool {
	switch PathSegment(path) {
	case "api_key", "users", "account", "role", "permission":
		return true
	}
	return false
}

// NormalizeApiKeyRate clamps the per-minute limit.
func NormalizeApiKeyRate(rate int) int {
	if rate <= 0 {
		return DefaultApiKeyRate
	}
	if rate > MaxApiKeyRate {
		return MaxApiKeyRate
	}
	return rate
}

// CreateApiKey stores a new key for the account and returns the plain key.
func CreateApiKey(ctx context.Context, accountId int64, name string, rate int, expiresAt int64) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 128 {
		return "", errors.New("Name is required (at most 128 characters)")
	}
	if expiresAt != 0 && expiresAt <= time.Now().Unix() {
		return "", errors.New("The expiry time must be in the future")
	}
	raw, err := NewApiKeyValue()
	if err != nil {
		return "", err
	}
	_, err = g.DB().Model("api_keys").Ctx(ctx).Data(g.Map{
		"name":        name,
		"key_prefix":  raw[:apiKeyShownPrefix],
		"key_hash":    HashApiKey(raw),
		"account_id":  accountId,
		"rate_limit":  NormalizeApiKeyRate(rate),
		"expires_at":  expiresAt,
		"active":      1,
		"create_time": time.Now().Unix(),
	}).Insert()
	if err != nil {
		return "", err
	}
	return raw, nil
}

// ListApiKeys returns the keys of one account, or of every account when all is set.
func ListApiKeys(ctx context.Context, accountId int64, all bool) ([]ApiKey, error) {
	list := make([]ApiKey, 0)
	m := g.DB().Model("api_keys k").Ctx(ctx).
		LeftJoin("account a", "a.account_id = k.account_id").
		Fields("k.id, k.name, k.key_prefix, k.account_id, COALESCE(a.username, '') AS username, k.rate_limit, k.expires_at, k.active, k.last_used_at, k.create_time").
		Order("k.id DESC")
	if !all {
		m = m.Where("k.account_id", accountId)
	}
	err := m.Scan(&list)
	return list, err
}

func ownedKey(ctx context.Context, id, accountId int64, all bool) (string, error) {
	m := g.DB().Model("api_keys").Ctx(ctx).Where("id", id)
	if !all {
		m = m.Where("account_id", accountId)
	}
	v, err := m.Value("key_hash")
	if err != nil {
		return "", err
	}
	if v.IsEmpty() {
		return "", errors.New("API key not found")
	}
	return v.String(), nil
}

// SetApiKeyActive enables or disables a key.
func SetApiKeyActive(ctx context.Context, id, accountId int64, all bool, active bool) error {
	hash, err := ownedKey(ctx, id, accountId, all)
	if err != nil {
		return err
	}
	val := 0
	if active {
		val = 1
	}
	_, err = g.DB().Model("api_keys").Ctx(ctx).Data(g.Map{"active": val}).Where("id", id).Update()
	public.RemoveCache(apiKeyCacheKey(hash))
	return err
}

// DeleteApiKey revokes a key permanently.
func DeleteApiKey(ctx context.Context, id, accountId int64, all bool) error {
	hash, err := ownedKey(ctx, id, accountId, all)
	if err != nil {
		return err
	}
	_, err = g.DB().Model("api_keys").Ctx(ctx).Where("id", id).Delete()
	public.RemoveCache(apiKeyCacheKey(hash))
	return err
}

type apiKeyRecord struct {
	Id         int64 `json:"id"`
	AccountId  int64 `json:"account_id"`
	RateLimit  int   `json:"rate_limit"`
	ExpiresAt  int64 `json:"expires_at"`
	Active     int   `json:"active"`
	LastUsedAt int64 `json:"last_used_at"`
}

func apiKeyCacheKey(hash string) string { return "API_KEY_" + hash }

// ApiKeyUsable checks a stored key against the current time.
func ApiKeyUsable(active int, expiresAt, now int64) error {
	if active != 1 {
		return ErrApiKeyInvalid
	}
	if expiresAt != 0 && now >= expiresAt {
		return ErrApiKeyExpired
	}
	return nil
}

// apiKeyAllow counts a request in the key's current one-minute window.
var apiKeyAllow = func(ctx context.Context, keyId int64, limit int, now time.Time) bool {
	key := fmt.Sprintf("BM_APIKEY_RATE:%d:%d", keyId, now.Unix()/60)
	n, err := g.Redis().Incr(ctx, key)
	if err != nil {
		// Fail open: losing Redis must not take the API down.
		return true
	}
	if n == 1 {
		_, _ = g.Redis().Expire(ctx, key, 120)
	}
	return n <= int64(limit)
}

// AuthenticateApiKey resolves a key to its account and applies the rate limit.
func AuthenticateApiKey(ctx context.Context, raw string) (accountId int64, err error) {
	if !IsApiKey(raw) {
		return 0, ErrApiKeyInvalid
	}
	hash := HashApiKey(raw)
	rec, ok := public.GetCache(apiKeyCacheKey(hash)).(apiKeyRecord)
	if !ok {
		if err = g.DB().Model("api_keys").Ctx(ctx).Where("key_hash", hash).Scan(&rec); err != nil || rec.Id == 0 {
			return 0, ErrApiKeyInvalid
		}
		public.SetCache(apiKeyCacheKey(hash), rec, apiKeyCacheSeconds)
	}
	now := time.Now()
	if err = ApiKeyUsable(rec.Active, rec.ExpiresAt, now.Unix()); err != nil {
		return 0, err
	}
	if !apiKeyAllow(ctx, rec.Id, NormalizeApiKeyRate(rec.RateLimit), now) {
		return 0, ErrApiKeyRateLimited
	}
	if now.Unix()-rec.LastUsedAt > apiKeyTouchSeconds {
		rec.LastUsedAt = now.Unix()
		public.SetCache(apiKeyCacheKey(hash), rec, apiKeyCacheSeconds)
		_, _ = g.DB().Model("api_keys").Ctx(ctx).Data(g.Map{"last_used_at": rec.LastUsedAt}).Where("id", rec.Id).Update()
	}
	return rec.AccountId, nil
}
