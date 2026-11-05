package send_limit

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memCounter struct {
	m    map[string]int64
	fail bool
}

func (c *memCounter) Incr(_ context.Context, key string, _ time.Duration) (int64, error) {
	if c.fail {
		return 0, errors.New("down")
	}
	c.m[key]++
	return c.m[key], nil
}
func (c *memCounter) Decr(_ context.Context, key string)      { c.m[key]-- }
func (c *memCounter) Get(_ context.Context, key string) int64 { return c.m[key] }

func TestDomainOf(t *testing.T) {
	cases := map[string]string{
		"News@Example.COM":   "example.com",
		"<a@b.io>":           "b.io",
		"example.org":        "example.org",
		" x@sub.example.net": "sub.example.net",
	}
	for in, want := range cases {
		if got := DomainOf(in); got != want {
			t.Errorf("DomainOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWindows(t *testing.T) {
	now := time.Date(2026, 10, 30, 7, 59, 0, 0, time.UTC)
	h, d := Windows("example.com", now)
	if h != "BM_SENDLIMIT:example.com:h:2026103007" || d != "BM_SENDLIMIT:example.com:d:20261030" {
		t.Fatalf("unexpected keys %s %s", h, d)
	}
	h2, _ := Windows("example.com", now.Add(time.Minute))
	if h2 == h {
		t.Fatal("next hour must use a new window")
	}
}

func TestTakeHourly(t *testing.T) {
	c := &memCounter{m: map[string]int64{}}
	l := Limit{Domain: "example.com", HourlyLimit: 3}
	now := time.Now()
	for i := 0; i < 3; i++ {
		if !take(context.Background(), c, l, now) {
			t.Fatalf("message %d should pass", i+1)
		}
	}
	if take(context.Background(), c, l, now) {
		t.Fatal("4th message must be blocked")
	}
	h, _ := Windows(l.Domain, now)
	if c.m[h] != 3 {
		t.Fatalf("blocked attempts must not count, counter=%d", c.m[h])
	}
	if !take(context.Background(), c, l, now.Add(time.Hour)) {
		t.Fatal("next hour should pass again")
	}
}

func TestTakeDailyRollsBackHourly(t *testing.T) {
	c := &memCounter{m: map[string]int64{}}
	l := Limit{Domain: "example.com", HourlyLimit: 100, DailyLimit: 2}
	now := time.Now()
	take(context.Background(), c, l, now)
	take(context.Background(), c, l, now)
	if take(context.Background(), c, l, now) {
		t.Fatal("daily limit must block")
	}
	h, d := Windows(l.Domain, now)
	if c.m[h] != 2 || c.m[d] != 2 {
		t.Fatalf("counters after block: hour=%d day=%d", c.m[h], c.m[d])
	}
}

func TestTakeUnlimitedAndFailOpen(t *testing.T) {
	c := &memCounter{m: map[string]int64{}, fail: true}
	if !take(context.Background(), c, Limit{Domain: "a.com"}, time.Now()) {
		t.Fatal("no limits must always pass")
	}
	if !take(context.Background(), c, Limit{Domain: "a.com", HourlyLimit: 1}, time.Now()) {
		t.Fatal("a counter error must not block sending")
	}
}

func TestValidate(t *testing.T) {
	l := Limit{Domain: "Mail@Example.com", HourlyLimit: 10}
	if err := l.Validate(); err != nil || l.Domain != "example.com" {
		t.Fatalf("valid limit rejected: %v %q", err, l.Domain)
	}
	for _, bad := range []Limit{{Domain: ""}, {Domain: "a b"}, {Domain: "a.com", HourlyLimit: -1}, {Domain: "a.com", DailyLimit: maxLimit + 1}} {
		b := bad
		if b.Validate() == nil {
			t.Errorf("invalid limit accepted: %+v", bad)
		}
	}
}
