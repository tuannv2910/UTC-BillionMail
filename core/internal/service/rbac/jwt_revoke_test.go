package rbac

import "testing"

func TestSessionRevoked(t *testing.T) {
	cases := []struct {
		issuedAt, revokedAt int64
		want                bool
	}{
		{1000, 0, false},    // never revoked
		{999, 1000, true},   // issued before the password change
		{1000, 1000, false}, // the new login in the same second stays valid
		{1001, 1000, false}, // issued after
	}
	for _, c := range cases {
		if got := SessionRevoked(c.issuedAt, c.revokedAt); got != c.want {
			t.Errorf("SessionRevoked(%d, %d) = %v, want %v", c.issuedAt, c.revokedAt, got, c.want)
		}
	}
}
