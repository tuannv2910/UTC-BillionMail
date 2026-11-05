package mailbox_portal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"billionmail-core/internal/service/mail_boxes"
	"billionmail-core/internal/service/mail_service"
	"billionmail-core/internal/service/public"
	"billionmail-core/internal/service/rbac"

	"github.com/GehirnInc/crypt/md5_crypt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-jwt/jwt/v5"
)

// Self-service for mailbox owners: sign in with the mailbox address and
// password, then manage password, out-of-office reply and forwarding.

const (
	tokenSubject   = "mailbox_portal"
	tokenTTL       = 12 * time.Hour
	maxLoginFails  = 5
	loginFailTTL   = 15 * 60
	maxForwardTo   = 10
	vmailRootRel   = "../vmail-data"
	failKeyPattern = "PORTAL_LOGIN_FAIL_%s"
)

var (
	ErrInvalidLogin  = errors.New("Invalid email or password")
	ErrTooManyFails  = errors.New("Too many failed attempts, please try again in 15 minutes")
	ErrInvalidToken  = errors.New("Your session has expired, please sign in again")
	ErrWeakPassword  = errors.New("Password must be at least 8 characters and include upper case, lower case and a digit")
	ErrWrongPassword = errors.New("Current password is incorrect")
)

type portalClaims struct {
	Email string `json:"email"`
	// Pv fingerprints the password hash, so a password change (by the owner
	// or an admin) signs out every older session.
	Pv string `json:"pv"`
	jwt.RegisteredClaims
}

// secret signs portal tokens with the admin JWT secret (overridable in tests).
var secret = func() []byte { return []byte(rbac.JWT().Secret) }

// PasswordFingerprint returns a short, non-reversible tag of a password hash.
func PasswordFingerprint(hash string) string {
	sum := sha256.Sum256(append(secret(), hash...))
	return hex.EncodeToString(sum[:8])
}

// IssueToken signs a portal session token for the mailbox.
func IssueToken(email, passwordHash string, now time.Time) (string, int64, error) {
	exp := now.Add(tokenTTL)
	claims := portalClaims{
		Email: email,
		Pv:    PasswordFingerprint(passwordHash),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   tokenSubject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret())
	return tok, int64(tokenTTL.Seconds()), err
}

// ParseToken returns the mailbox address and password fingerprint of a
// validly signed portal token.
func ParseToken(raw string) (email, pv string, err error) {
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "Bearer "))
	if raw == "" {
		return "", "", ErrInvalidToken
	}
	claims := &portalClaims{}
	tok, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return secret(), nil
	})
	if err != nil || !tok.Valid || claims.Subject != tokenSubject || claims.Email == "" || claims.Pv == "" {
		return "", "", ErrInvalidToken
	}
	return claims.Email, claims.Pv, nil
}

// SessionValid reports whether a token still matches the mailbox: it must be
// active and its password unchanged since the token was issued.
func SessionValid(active int, passwordHash, pv string) bool {
	return active == 1 && PasswordFingerprint(passwordHash) == pv
}

// Session resolves a portal token to its mailbox, re-checking the mailbox on
// every request so that disabling it or changing its password takes effect at once.
func Session(ctx context.Context, raw string) (string, error) {
	email, pv, err := ParseToken(raw)
	if err != nil {
		return "", err
	}
	m, err := loadMailbox(ctx, email)
	if err != nil || !SessionValid(m.Active, m.Password, pv) {
		return "", ErrInvalidToken
	}
	return m.Username, nil
}

type mailboxRow struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	FullName  string `json:"full_name"`
	Quota     int64  `json:"quota"`
	UsedQuota int64  `json:"used_quota"`
	LocalPart string `json:"local_part"`
	Domain    string `json:"domain"`
	Active    int    `json:"active"`
}

func loadMailbox(ctx context.Context, email string) (*mailboxRow, error) {
	var m mailboxRow
	err := g.DB().Model("mailbox").Ctx(ctx).Where("username", strings.ToLower(strings.TrimSpace(email))).Scan(&m)
	if err != nil || m.Username == "" {
		return nil, ErrInvalidLogin
	}
	return &m, nil
}

func verifyPassword(hash, password string) bool {
	return md5_crypt.New().Verify(hash, []byte(password)) == nil
}

// Login checks the mailbox credentials with a per-IP and per-address limit.
func Login(ctx context.Context, email, password, clientIP string) (string, int64, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	keys := []string{fmt.Sprintf(failKeyPattern, "ip:"+clientIP), fmt.Sprintf(failKeyPattern, "user:"+email)}
	for _, k := range keys {
		if n, _ := public.GetCache(k).(int); n >= maxLoginFails {
			return "", 0, ErrTooManyFails
		}
	}
	m, err := loadMailbox(ctx, email)
	if err != nil || m.Active != 1 || !verifyPassword(m.Password, password) {
		for _, k := range keys {
			n, _ := public.GetCache(k).(int)
			public.SetCache(k, n+1, loginFailTTL)
		}
		return "", 0, ErrInvalidLogin
	}
	for _, k := range keys {
		public.RemoveCache(k)
	}
	return IssueToken(m.Username, m.Password, time.Now())
}

// Info is the profile shown on the portal home.
type Info struct {
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	Quota     int64  `json:"quota"`
	UsedQuota int64  `json:"used_quota"`
	Webmail   string `json:"webmail"`
}

// GetInfo returns the mailbox profile.
func GetInfo(ctx context.Context, email string) (*Info, error) {
	m, err := loadMailbox(ctx, email)
	if err != nil {
		return nil, err
	}
	return &Info{Email: m.Username, FullName: m.FullName, Quota: m.Quota, UsedQuota: m.UsedQuota, Webmail: "/roundcube/"}, nil
}

// ChangePassword updates the mailbox password after checking the old one.
// Older sessions stop working; the returned token keeps the caller signed in.
func ChangePassword(ctx context.Context, email, oldPassword, newPassword string) (string, int64, error) {
	m, err := loadMailbox(ctx, email)
	if err != nil {
		return "", 0, err
	}
	if !verifyPassword(m.Password, oldPassword) {
		return "", 0, ErrWrongPassword
	}
	if !mail_boxes.IsCompliantPassword(newPassword) {
		return "", 0, ErrWeakPassword
	}
	hash, err := mail_boxes.PasswdMD5Crypt(ctx, newPassword)
	if err != nil {
		return "", 0, err
	}
	if _, err = g.DB().Model("mailbox").Ctx(ctx).Data(g.Map{
		"password":        hash,
		"password_encode": mail_boxes.PasswdEncode(ctx, newPassword),
		"update_time":     time.Now().Unix(),
	}).Where("username", m.Username).Update(); err != nil {
		return "", 0, err
	}
	return IssueToken(m.Username, hash, time.Now())
}

// GetAutoReply returns the stored out-of-office configuration.
func GetAutoReply(ctx context.Context, email string) (AutoReply, error) {
	a := AutoReply{Days: 1}
	row, err := g.DB().Model("mailbox_autoreply").Ctx(ctx).Where("username", email).One()
	if err != nil || row.IsEmpty() {
		return a, err
	}
	a.Enabled = row["enabled"].Int() == 1
	a.Subject = row["subject"].String()
	a.Body = row["body"].String()
	a.StartDate = row["start_date"].String()
	a.EndDate = row["end_date"].String()
	a.Days = row["days"].Int()
	return a, nil
}

// SetAutoReply stores the configuration and installs the Sieve script.
func SetAutoReply(ctx context.Context, email string, a AutoReply) error {
	if err := a.Validate(); err != nil {
		return err
	}
	m, err := loadMailbox(ctx, email)
	if err != nil {
		return err
	}
	if err = ApplyVacation(public.AbsPath(vmailRootRel), m.Username, m.Domain, m.LocalPart, a); err != nil {
		g.Log().Error(ctx, "apply vacation failed:", m.Username, err)
		return errors.New("Failed to save the automatic reply")
	}
	enabled := 0
	if a.Enabled {
		enabled = 1
	}
	_, err = g.DB().Model("mailbox_autoreply").Ctx(ctx).Data(g.Map{
		"username":    m.Username,
		"enabled":     enabled,
		"subject":     a.Subject,
		"body":        a.Body,
		"start_date":  a.StartDate,
		"end_date":    a.EndDate,
		"days":        a.Days,
		"update_time": time.Now().Unix(),
	}).OnConflict("username").Save()
	return err
}

// Forward is the forwarding configuration of one mailbox. A copy always stays
// in the mailbox: Postfix resolves the mailbox itself together with the alias.
type Forward struct {
	Enabled bool     `json:"enabled"`
	To      []string `json:"to"`
}

// GetForward reads the mailbox's own alias row.
func GetForward(ctx context.Context, email string) (Forward, error) {
	f := Forward{To: []string{}}
	row, err := g.DB().Model("alias").Ctx(ctx).Where("address", email).One()
	if err != nil || row.IsEmpty() {
		return f, err
	}
	f.Enabled = row["active"].Int() == 1
	for _, a := range mail_service.ProcessForwardUsers(row["goto"].String()) {
		if !strings.EqualFold(a, email) {
			f.To = append(f.To, a)
		}
	}
	return f, nil
}

// CleanForwardTargets validates and de-duplicates targets, dropping the
// mailbox's own address.
func CleanForwardTargets(email string, to []string) ([]string, error) {
	targets := mail_service.ProcessForwardUsers(strings.Join(to, "\n"))
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		if !strings.EqualFold(t, email) {
			out = append(out, t)
		}
	}
	if invalid := mail_service.InvalidForwardUsers(out); len(invalid) > 0 {
		return nil, fmt.Errorf("Invalid forward address: %s", strings.Join(invalid, ", "))
	}
	if len(out) > maxForwardTo {
		return nil, fmt.Errorf("You can forward to at most %d addresses", maxForwardTo)
	}
	return out, nil
}

// SetForward creates, updates or disables the mailbox's own alias row.
func SetForward(ctx context.Context, email string, f Forward) error {
	m, err := loadMailbox(ctx, email)
	if err != nil {
		return err
	}
	targets, err := CleanForwardTargets(m.Username, f.To)
	if err != nil {
		return err
	}
	if f.Enabled && len(targets) == 0 {
		return errors.New("Enter at least one forward address")
	}
	now := time.Now().Unix()
	exists, err := g.DB().Model("alias").Ctx(ctx).Where("address", m.Username).Count()
	if err != nil {
		return err
	}
	active := 0
	if f.Enabled {
		active = 1
	}
	if exists == 0 {
		if !f.Enabled {
			return nil
		}
		_, err = g.DB().Model("alias").Ctx(ctx).Data(g.Map{
			"address":     m.Username,
			"goto":        strings.Join(targets, ","),
			"domain":      m.Domain,
			"active":      active,
			"create_time": now,
			"update_time": now,
		}).Insert()
		return err
	}
	data := g.Map{"active": active, "update_time": now}
	if len(targets) > 0 {
		data["goto"] = strings.Join(targets, ",")
	}
	_, err = g.DB().Model("alias").Ctx(ctx).Data(data).Where("address", m.Username).Update()
	return err
}
