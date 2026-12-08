package phone

import (
	utils "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	"golang.org/x/net/context"
)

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

// 所有账号统一生成加密随机五位验证码，不因短信开关或测试账号返回固定码。
func RandPhoneCode(_ string) (string, error) {
	return utils.RandomDigits(5)
}
