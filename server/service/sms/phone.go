package sms

import (
	"fmt"
	"golang.org/x/net/context"
	"time"
)

const authPhoneCodeKey = "auth:send:phone:code:%s"

func (s *SmsSvc) setCode(ctx context.Context, phone, code string) error {
	err := s.redisClient.Set(ctx, fmt.Sprintf(authPhoneCodeKey, phone), code, 5*time.Minute)
	return err
}
