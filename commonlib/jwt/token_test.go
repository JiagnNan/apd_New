package jwt

import (
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v4"
)

// TestRotateTokenPairFixedDeadline 验证多次刷新会更换令牌，但会话截止时间固定。
func TestRotateTokenPairFixedDeadline(t *testing.T) {
	// synctest 使用虚拟时钟，覆盖刷新临界点，无需真实等待。
	synctest.Test(t, func(t *testing.T) {
		m, err := NewManager(Config{
			AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("r", 32),
			AccessTTL: time.Hour, RefreshTTL: 2 * time.Hour,
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		pair, err := m.GenerateTokenPair(42, "session", "web")
		if err != nil {
			t.Fatal(err)
		}
		deadline := start.Add(2 * time.Hour)
		for _, minutes := range []int{30, 95, 119} {
			time.Sleep(time.Until(start.Add(time.Duration(minutes) * time.Minute)))
			old, err := m.ParseRefreshToken(pair.RefreshToken)
			if err != nil {
				t.Fatal(err)
			}
			next, err := m.RotateTokenPair(old)
			if err != nil {
				t.Fatal(err)
			}
			access, err := m.ParseAccessToken(next.AccessToken)
			if err != nil {
				t.Fatal(err)
			}
			refresh, err := m.ParseRefreshToken(next.RefreshToken)
			if err != nil {
				t.Fatal(err)
			}
			wantAccess := start.Add(time.Duration(min(minutes+60, 120)) * time.Minute)
			if !next.AccessExpireAt.Equal(wantAccess) || !access.ExpiresAt.Equal(wantAccess) ||
				!next.RefreshExpireAt.Equal(deadline) || !refresh.ExpiresAt.Equal(deadline) {
				t.Fatalf("minute %d: unexpected expiration times %v / %v", minutes, next.AccessExpireAt, next.RefreshExpireAt)
			}
			if access.ID != next.AccessJTI || next.AccessJTI == pair.AccessJTI || refresh.ID == old.ID {
				t.Fatal("token identifiers did not rotate")
			}
			for _, c := range []*Claims{access, refresh} {
				if c.UserID != 42 || c.Platform != "web" || c.SessionID != "session" || !c.IssuedAt.Equal(time.Now()) {
					t.Fatal("session identity or issuance time changed unexpectedly")
				}
			}
			pair = next
		}
		last, err := m.ParseRefreshToken(pair.RefreshToken)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Until(deadline))
		if _, err := m.ParseRefreshToken(pair.RefreshToken); err == nil {
			t.Fatal("accepted refresh token at the session deadline")
		}
		if _, err := m.RotateTokenPair(last); !errors.Is(err, ErrSessionExpired) {
			t.Fatalf("deadline reached during refresh: %v", err)
		}
	})
}

// TestTokenPair 验证两种令牌的身份信息、有效期和用途限制。
func TestTokenPair(t *testing.T) {
	m, err := NewManager(Config{
		AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("b", 32),
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	sid, err := NewSessionID()
	if err != nil {
		t.Fatal(err)
	}
	pair, err := m.GenerateTokenPair(42, sid, "web")
	if err != nil {
		t.Fatal(err)
	}
	access, err := m.ParseAccessToken(pair.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := m.ParseRefreshToken(pair.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	for _, claims := range []*Claims{access, refresh} {
		if claims.UserID != 42 || claims.SessionID != sid || claims.Platform != "web" {
			t.Fatalf("unexpected identity: %+v", claims)
		}
	}
	if access.ID == refresh.ID || pair.AccessJTI != access.ID ||
		!pair.AccessExpireAt.Equal(access.ExpiresAt.Time) || !pair.RefreshExpireAt.Equal(refresh.ExpiresAt.Time) ||
		!pair.RefreshExpireAt.After(pair.AccessExpireAt) {
		t.Fatal("unexpected token IDs or expiration")
	}
	if _, err := m.ParseAccessToken(pair.RefreshToken); err == nil {
		t.Error("accepted refresh token as access token")
	}
	if _, err := m.ParseRefreshToken(pair.AccessToken); err == nil {
		t.Error("accepted access token as refresh token")
	}
	if _, err := m.GenerateTokenPair(42, sid, "desktop"); err == nil {
		t.Error("accepted unsupported platform")
	}

	expired := *access
	expired.IssuedAt = jwtlib.NewNumericDate(time.Now().Add(-2 * time.Hour))
	expired.ExpiresAt = jwtlib.NewNumericDate(time.Now().Add(-time.Hour))
	noExpiry := *access
	noExpiry.ExpiresAt = nil
	wrongType := *access
	wrongType.TokenType = string(refreshToken)
	for _, tc := range []struct {
		name   string
		alg    jwtlib.SigningMethod
		claims Claims
		key    []byte
	}{
		{"expired", jwtlib.SigningMethodHS256, expired, m.accessKey},
		{"missing expiration", jwtlib.SigningMethodHS256, noExpiry, m.accessKey},
		{"wrong type with valid signature", jwtlib.SigningMethodHS256, wrongType, m.accessKey},
		{"wrong signature", jwtlib.SigningMethodHS256, *access, m.refreshKey},
		{"wrong algorithm", jwtlib.SigningMethodHS384, *access, m.accessKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := jwtlib.NewWithClaims(tc.alg, &tc.claims).SignedString(tc.key)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.ParseAccessToken(raw); err == nil {
				t.Fatal("accepted invalid token")
			}
		})
	}
}
