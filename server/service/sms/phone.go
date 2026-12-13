package sms

import (
	"github.com/JiagnNan/apd_New/commonlib/rediskey"
	"golang.org/x/net/context"
	"time"
)

// setCode 将手机号或邮箱对应的验证码在 Redis 中缓存一分钟。
func (s *SmsSvc) setCode(ctx context.Context, phone, code string) error {
	return s.redisClient.Set(ctx, rediskey.VerificationCode(phone), code, time.Minute)
}
