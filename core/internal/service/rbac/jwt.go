package rbac

import (
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/public"
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
	"time"

	"github.com/gogf/gf/util/guid"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/golang-jwt/jwt/v5"
)

// JWTCustomClaims defines the custom claims for JWT
type JWTCustomClaims struct {
	AccountId int64    `json:"accountId"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles"`
	ApiToken  bool     `json:"apiToken"`
	jwt.RegisteredClaims
}

// JWTService provides methods for JWT operations
type JWTService struct {
	Secret        string        // Secret key for signing JWT
	AccessExpiry  time.Duration // Duration for access token expiry
	RefreshExpiry time.Duration // Duration for refresh token expiry
}

// newJWTService creates a new JWTService instance
func newJWTService() *JWTService {
	defaultJwtSecret := ""

	if dbpass, err := public.DockerEnv("DBPASS"); err == nil {
		defaultJwtSecret += dbpass
	}

	if redispass, err := public.DockerEnv("REDISPASS"); err == nil {
		defaultJwtSecret += redispass
	}

	if defaultJwtSecret == "" {
		panic("no default jwt secret found")
	}

	return &JWTService{
		Secret:        g.Cfg().MustGet(context.Background(), "jwt.secret", defaultJwtSecret).String(),
		AccessExpiry:  time.Duration(g.Cfg().MustGet(context.Background(), "jwt.accessExpiry", 86400).Int()) * time.Second,
		RefreshExpiry: time.Duration(g.Cfg().MustGet(context.Background(), "jwt.refreshExpiry", 86400*7).Int()) * time.Second,
	}
}

// GenerateToken generates a new JWT token
func (s *JWTService) GenerateToken(accountId int64, username string, roles []string) (string, int64, error) {
	expiryTime := time.Now().Add(s.AccessExpiry)
	claims := &JWTCustomClaims{
		AccountId: accountId,
		Username:  username,
		Roles:     roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiryTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    consts.DEFAULT_SERVER_NAME,
			Subject:   "access_token",
			ID:        guid.S() + guid.S(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.Secret))
	if err != nil {
		return "", 0, err
	}

	return signedToken, expiryTime.Unix(), nil
}

// GenerateRefreshToken generates a refresh token
func (s *JWTService) GenerateRefreshToken(accountId int64, username string) (string, error) {
	expiryTime := time.Now().Add(s.RefreshExpiry)
	claims := &JWTCustomClaims{
		AccountId: accountId,
		Username:  username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiryTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    consts.DEFAULT_SERVER_NAME,
			Subject:   "refresh_token",
			ID:        guid.S() + guid.S(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.Secret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

// GenerateApiToken generates a JWT token for API access
func (s *JWTService) GenerateApiToken(accountId int64, username string, roles []string) (string, int64, error) {
	claims := &JWTCustomClaims{
		AccountId: accountId,
		Username:  username,
		Roles:     roles,
		ApiToken:  true,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: nil,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    consts.DEFAULT_SERVER_NAME,
			Subject:   "api_token",
			ID:        guid.S() + guid.S(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.Secret))
	if err != nil {
		return "", 0, err
	}

	return signedToken, 0, nil
}

// ParseToken parses and validates a JWT token
func (s *JWTService) ParseToken(tokenString string) (*JWTCustomClaims, error) {
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	token, err := jwt.ParseWithClaims(tokenString, &JWTCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTCustomClaims); ok && token.Valid && !s.IsTokenBlacklisted(claims) && !s.isSessionRevoked(claims) {
		return claims, nil
	}

	return nil, gerror.New("invalid token")
}

func sessionsRevokedKey(accountId int64) string {
	return fmt.Sprintf("BM_ACCOUNT_SESSIONS_REVOKED:%d", accountId)
}

// RevokeAccountSessions signs out every access/refresh token of the account
// issued before now (used on password change, reset and user deletion). The
// marker only has to outlive the longest token, so it expires with them.
func (s *JWTService) RevokeAccountSessions(ctx context.Context, accountId int64) error {
	ttl := int64(s.RefreshExpiry.Seconds())
	if s.AccessExpiry > s.RefreshExpiry {
		ttl = int64(s.AccessExpiry.Seconds())
	}
	return g.Redis().SetEX(ctx, sessionsRevokedKey(accountId), time.Now().Unix(), ttl)
}

// SessionRevoked reports whether a token issued at issuedAt predates the
// account's last revocation (0 = never revoked).
func SessionRevoked(issuedAt, revokedAt int64) bool {
	return revokedAt > 0 && issuedAt < revokedAt
}

// isSessionRevoked checks login sessions only; the long-lived settings API
// token has its own regenerate action.
func (s *JWTService) isSessionRevoked(claims *JWTCustomClaims) bool {
	if claims.ApiToken || claims.IssuedAt == nil {
		return false
	}
	v, err := g.Redis().Get(context.Background(), sessionsRevokedKey(claims.AccountId))
	if err != nil || v.IsNil() {
		// Fail open like the blacklist: losing Redis must not sign everyone out.
		return false
	}
	return SessionRevoked(claims.IssuedAt.Unix(), v.Int64())
}

// ParseTokenByRequest parses a JWT token from the request context
func (s *JWTService) ParseTokenByRequest(r *ghttp.Request) (*JWTCustomClaims, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, gerror.New("no authorization header found")
	}
	// Parse token from Authorization header
	return s.ParseToken(strings.TrimPrefix(authHeader, "Bearer "))
}

// InvalidateToken invalidates a JWT token
func (s *JWTService) InvalidateToken(token *JWTCustomClaims) error {
	// Using redis to invalidate the token
	now := time.Now()
	if token.RegisteredClaims.ExpiresAt == nil || token.RegisteredClaims.ExpiresAt.Time.Before(now) {
		return nil
	}

	return g.Redis().SetEX(context.Background(), consts.JWT_BLACK_LIST_KEY_PREFIX+token.RegisteredClaims.ID, 0, gconv.Int64(token.RegisteredClaims.ExpiresAt.Sub(now).Seconds()))
}

// IsTokenBlacklisted checks if a token is blacklisted
func (s *JWTService) IsTokenBlacklisted(token *JWTCustomClaims) bool {
	if token.RegisteredClaims.ExpiresAt == nil {
		return false
	}

	exists, err := g.Redis().Exists(context.Background(), consts.JWT_BLACK_LIST_KEY_PREFIX+token.RegisteredClaims.ID)
	if err != nil {
		return false
	}
	return exists > 0
}

// JWTAuthMiddleware provides JWT authentication middleware
func (s *JWTService) JWTAuthMiddleware(r *ghttp.Request) {
	// Skip authentication for login and refresh token endpoints
	if r.URL.Path == "/api/login" ||
		r.URL.Path == "/api/aapanel/sso" ||
		r.URL.Path == "/api/refresh-token" ||
		r.URL.Path == "/api/unsubscribe/user_group" ||
		r.URL.Path == "/api/get_validate_code" ||
		r.URL.Path == "/api/unsubscribe" ||
		r.URL.Path == "/api/unsubscribe_new" ||
		r.URL.Path == "/api/languages/set" ||
		r.URL.Path == "/api/languages/get" ||
		r.URL.Path == "/api/batch_mail/api/send" ||
		r.URL.Path == "/api/batch_mail/api/batch_send" ||
		r.URL.Path == "/api/subscribe/submit" ||
		r.URL.Path == "/api/subscribe/confirm" ||
		strings.HasPrefix(r.URL.Path, "/api/portal/") {
		// Mailbox portal routes authenticate with their own token.
		r.Middleware.Next()
		return
	}

	resp := public.CodeMap[401]

	// no message
	resp.Msg = ""

	// API keys (X-API-Key or "Authorization: Bearer bm_...") act as their account.
	if raw := ApiKeyFromRequest(r.Header.Get("X-API-Key"), r.Header.Get("Authorization")); raw != "" {
		if ApiKeyForbiddenPath(r.URL.Path) {
			r.Response.WriteJson(g.Map{"code": 403, "msg": "API keys cannot manage users or API keys"})
			r.Exit()
			return
		}
		accountId, err := AuthenticateApiKey(r.GetCtx(), raw)
		if err != nil {
			resp.Msg = err.Error()
			if errors.Is(err, ErrApiKeyRateLimited) {
				resp.Code = 429
			}
			r.Response.WriteJson(resp)
			r.Exit()
			return
		}
		r.SetCtxVar("accountId", accountId)
		r.SetCtxVar("apiKey", true)
		r.Middleware.Next()
		return
	}

	// Get token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		resp.Msg = "no authorization"
		r.Response.WriteJson(resp)
		r.Exit()
		return
	}

	// Parse token
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := s.ParseToken(tokenString)
	if err != nil {
		//resp.Msg = fmt.Sprintf("invalid token: %s", err.Error())
		r.Response.WriteJson(resp)
		r.Exit()
		return
	}

	// Set account info in context
	r.SetCtxVar("accountId", claims.AccountId)
	r.SetCtxVar("username", claims.Username)

	// Retrieve roles from cache or database
	cacheKey := fmt.Sprintf("ACCOUNT_ROLES_%d", claims.AccountId)
	roles := public.GetCache(cacheKey)

	if roles == nil {
		roles, err = Account().GetAccountRoles(r.GetCtx(), claims.AccountId)
		if err != nil {
			resp.Msg = "failed to get account roles"
			r.Response.WriteJson(resp)
			r.Exit()
			return
		}

		public.SetCache(cacheKey, roles, 20)
	}
	r.SetCtxVar("roles", roles)

	// Update Session
	err = r.Session.Set("SignedToken", tokenString)

	if err != nil {
		g.Log().Warning(r.GetCtx(), "Save SignedToken failed ", err)
	}

	r.Middleware.Next()
}
