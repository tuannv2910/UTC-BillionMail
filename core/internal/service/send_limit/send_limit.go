package send_limit

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// Per-domain hourly and daily caps for mail sent by BillionMail (campaigns,
// the send API and automation). Counters live in Redis, keyed by the current
// hour/day window, so they are shared by every worker and survive restarts.

const (
	limitsRefresh = time.Minute
	maxLimit      = 10_000_000
)

// Limit is the configuration of one sending domain (0 = unlimited).
type Limit struct {
	Domain      string `json:"domain"`
	HourlyLimit int    `json:"hourly_limit"`
	DailyLimit  int    `json:"daily_limit"`
	HourlyUsed  int64  `json:"hourly_used"`
	DailyUsed   int64  `json:"daily_used"`
}

// DomainOf returns the lower-cased domain of an address.
func DomainOf(addr string) string {
	addr = strings.TrimSpace(strings.Trim(addr, "<>"))
	if i := strings.LastIndexByte(addr, '@'); i >= 0 {
		addr = addr[i+1:]
	}
	return strings.ToLower(addr)
}

// Windows returns the Redis keys for the hour and day containing now (UTC).
func Windows(domain string, now time.Time) (hourKey, dayKey string) {
	now = now.UTC()
	return fmt.Sprintf("BM_SENDLIMIT:%s:h:%s", domain, now.Format("2006010215")),
		fmt.Sprintf("BM_SENDLIMIT:%s:d:%s", domain, now.Format("20060102"))
}

// Exceeds reports whether one more message would pass a limit.
func Exceeds(used int64, limit int) bool {
	return limit > 0 && used > int64(limit)
}

// Validate checks a configuration.
func (l *Limit) Validate() error {
	l.Domain = DomainOf(l.Domain)
	if l.Domain == "" || strings.ContainsAny(l.Domain, " /\\") {
		return errors.New("Invalid domain")
	}
	if l.HourlyLimit < 0 || l.DailyLimit < 0 || l.HourlyLimit > maxLimit || l.DailyLimit > maxLimit {
		return fmt.Errorf("Limits must be between 0 and %d", maxLimit)
	}
	return nil
}

var (
	cacheMu     sync.RWMutex
	cache       map[string]Limit
	cacheLoaded time.Time
)

func limits(ctx context.Context) map[string]Limit {
	cacheMu.RLock()
	if cache != nil && time.Since(cacheLoaded) < limitsRefresh {
		defer cacheMu.RUnlock()
		return cache
	}
	cacheMu.RUnlock()

	var rows []Limit
	if err := g.DB().Model("domain_send_limits").Ctx(ctx).Scan(&rows); err != nil {
		g.Log().Warning(ctx, "load domain send limits failed:", err)
	}
	m := make(map[string]Limit, len(rows))
	for _, r := range rows {
		m[r.Domain] = r
	}
	cacheMu.Lock()
	cache, cacheLoaded = m, time.Now()
	cacheMu.Unlock()
	return m
}

func invalidate() {
	cacheMu.Lock()
	cache = nil
	cacheMu.Unlock()
}

// counter abstracts Redis for tests.
type counter interface {
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)
	Decr(ctx context.Context, key string)
	Get(ctx context.Context, key string) int64
}

type redisCounter struct{}

func (redisCounter) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	n, err := g.Redis().Incr(ctx, key)
	if err == nil && n == 1 {
		_, _ = g.Redis().Expire(ctx, key, int64(ttl.Seconds()))
	}
	return n, err
}

func (redisCounter) Decr(ctx context.Context, key string) { _, _ = g.Redis().Decr(ctx, key) }

func (redisCounter) Get(ctx context.Context, key string) int64 {
	v, err := g.Redis().Get(ctx, key)
	if err != nil || v == nil {
		return 0
	}
	return v.Int64()
}

var store counter = redisCounter{}

// take reserves one message for the domain under the given limit.
func take(ctx context.Context, c counter, l Limit, now time.Time) bool {
	if l.HourlyLimit <= 0 && l.DailyLimit <= 0 {
		return true
	}
	hourKey, dayKey := Windows(l.Domain, now)
	if l.HourlyLimit > 0 {
		n, err := c.Incr(ctx, hourKey, 2*time.Hour)
		if err != nil {
			return true // fail open: never block mail because Redis is down
		}
		if Exceeds(n, l.HourlyLimit) {
			c.Decr(ctx, hourKey)
			return false
		}
	}
	if l.DailyLimit > 0 {
		n, err := c.Incr(ctx, dayKey, 48*time.Hour)
		if err != nil {
			return true
		}
		if Exceeds(n, l.DailyLimit) {
			c.Decr(ctx, dayKey)
			if l.HourlyLimit > 0 {
				c.Decr(ctx, hourKey)
			}
			return false
		}
	}
	return true
}

// Take reserves one message for the sender's domain. It returns false when the
// domain has reached its hourly or daily limit.
func Take(ctx context.Context, sender string) bool {
	l, ok := limits(ctx)[DomainOf(sender)]
	if !ok {
		return true
	}
	return take(ctx, store, l, time.Now())
}

// Wait blocks until the sender's domain may send one more message, checking
// every interval. It returns ctx.Err() when the context ends first.
func Wait(ctx context.Context, sender string, interval time.Duration) error {
	logged := false
	for !Take(ctx, sender) {
		if !logged {
			g.Log().Info(ctx, "domain send limit reached, waiting:", DomainOf(sender))
			logged = true
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
	return nil
}

// List returns every configured limit with the current usage.
func List(ctx context.Context) ([]Limit, error) {
	var rows []Limit
	if err := g.DB().Model("domain_send_limits").Ctx(ctx).Order("domain").Scan(&rows); err != nil {
		return nil, err
	}
	now := time.Now()
	for i := range rows {
		h, d := Windows(rows[i].Domain, now)
		rows[i].HourlyUsed = store.Get(ctx, h)
		rows[i].DailyUsed = store.Get(ctx, d)
	}
	if rows == nil {
		rows = []Limit{}
	}
	return rows, nil
}

// Save creates or replaces the limit of a domain; 0/0 removes it.
func Save(ctx context.Context, l Limit) error {
	if err := l.Validate(); err != nil {
		return err
	}
	defer invalidate()
	if l.HourlyLimit == 0 && l.DailyLimit == 0 {
		_, err := g.DB().Model("domain_send_limits").Ctx(ctx).Where("domain", l.Domain).Delete()
		return err
	}
	_, err := g.DB().Model("domain_send_limits").Ctx(ctx).Data(g.Map{
		"domain":       l.Domain,
		"hourly_limit": l.HourlyLimit,
		"daily_limit":  l.DailyLimit,
		"update_time":  time.Now().Unix(),
	}).OnConflict("domain").Save()
	return err
}

// Delete removes the limit of a domain.
func Delete(ctx context.Context, domain string) error {
	defer invalidate()
	_, err := g.DB().Model("domain_send_limits").Ctx(ctx).Where("domain", DomainOf(domain)).Delete()
	return err
}
