package rediskey

import (
	"testing"
	"time"
)

// 防止重构时意外切换到新 Key，导致现有数据不可见。
func TestExistingKeys(t *testing.T) {
	day := time.Date(2026, 1, 2, 0, 30, 0, 0, time.FixedZone("UTC+8", 8*3600))
	for _, tc := range []struct{ got, want string }{
		{UserIDCounter, "userIdx"},
		{UserCodePool, "auth:user_code:available"},
		{UserCodeCursor, "auth:user_code:cursor"},
		{IPBlacklist, "sms:ip:blacklist"},
		{CountryBlacklist, "sms:country:blacklist"},
		{AuthSession(42, "web"), "auth:session:42:web"},
		{VerificationCode("a@example.com"), "auth:send:phone:code:a@example.com"},
		{SMSIPLimit(day, "127.0.0.1"), "sms:ip:limit:2026.01.02:127.0.0.1"},
		{SMSDeviceLimit(day, "dev1"), "sms:device:limit:2026.01.02:dev1"},
		{EmailLimit(day), "email:limit:2026.01.02"},
		{EmailIPLimit(day, "127.0.0.1"), "email:ip:limit:2026.01.02:127.0.0.1"},
		{EmailDeviceLimit(day, "dev1"), "email:device:limit:2026.01.02:dev1"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}
