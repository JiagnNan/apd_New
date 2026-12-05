package phone

import "golang.org/x/net/context"

type PhoneSvc struct {
}

func NewPhoneSvc() *PhoneSvc {
	return &PhoneSvc{}
}

type ActionType uint8

const (
	ActionTypeUnknown ActionType = iota
	ActionTypeLogin
	ActionTypeRegister
	ActionTypeLogout //退出
	ActionTypeSMS
	ActionTypeAPP
)

func CheckHasOnlineSession(ctx context.Context, userId int64) bool {
	return userId != 0
}
