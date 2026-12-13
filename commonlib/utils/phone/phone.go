package utils

import (
	"errors"
	"strings"
)

// ErrPhoneNumberInvalid 表示手机号格式或国家码无法识别。
var ErrPhoneNumberInvalid = errors.New("phone number invalid")

// ParsePhone 识别国际区号，校验号码长度并去掉本地号码的前导零。
func ParsePhone(phoneNumber string) (*Country, string, error) {
	phoneNumber = Normalize(phoneNumber)
	if !IsAllDigits(phoneNumber) {
		return nil, "", ErrPhoneNumberInvalid
	}
	if len(phoneNumber) < 7 || len(phoneNumber) > 16 {
		return nil, "", ErrPhoneNumberInvalid
	}
	var c *Country
	var cLen int

	for i := 4; i >= 1; i-- {
		v, ok := GetCountry(phoneNumber[:i])
		if ok {
			cLen = i
			c = &v
			break
		}
	}
	if c == nil {
		return nil, "", ErrPhoneNumberInvalid
	}

	//国内格式号码首位为0时，去掉该数字0例如：840912113260更改为84912113260
	national := strings.TrimLeft(phoneNumber[cLen:], "0")
	if c.Length != len(national) && c.Length > 0 && len(national) != 0 {
		return nil, "", ErrPhoneNumberInvalid
	}

	noZeroNumber := phoneNumber[:cLen] + national
	return c, noZeroNumber, nil
}

// IsAllDigits 判断字符串是否非空且仅包含数字 0 到 9。
func IsAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// IsAppleOrGoogle 判断手机号或邮箱是否属于苹果或谷歌审核账号。
func IsAppleOrGoogle(phoneNumber string) bool {
	switch phoneNumber {
	case "8619920248888": //谷歌审核账号
		return true
	case "8619920249999": //谷歌审核账号
		return true
	case "audit.account_1@gmail.com": //谷歌审核账号
		return true
	case "audit.account_2@gmail.com": //谷歌审核账号
		return true
	case "8619920246666": //苹果审核账号
		return true
	case "12024666666": //苹果审核账号
		return true
	case "12024777777": //苹果审核账号
		return true
	}
	return false
}

// DoNotSendSMS 判断手机号是否命中跳过短信发送的规则。
func DoNotSendSMS(phoneNumber string) bool {
	if strings.Contains(phoneNumber, "@") {
		return false
	}
	//审核账号
	if IsAppleOrGoogle(phoneNumber) {
		return true
	}
	//屏蔽垃圾脚本短信
	if strings.HasPrefix(phoneNumber, "254") {
		return true
	}
	//debug
	if strings.HasPrefix(phoneNumber, "86999") || strings.HasPrefix(phoneNumber, "299") {
		return true
	}
	//
	if strings.HasPrefix(phoneNumber, "86162") ||
		strings.HasPrefix(phoneNumber, "86165") ||
		strings.HasPrefix(phoneNumber, "86167") ||
		strings.HasPrefix(phoneNumber, "86170") ||
		strings.HasPrefix(phoneNumber, "86171") ||
		strings.HasPrefix(phoneNumber, "86174") ||
		strings.HasPrefix(phoneNumber, "86140") ||
		strings.HasPrefix(phoneNumber, "86141") ||
		strings.HasPrefix(phoneNumber, "86144") ||
		strings.HasPrefix(phoneNumber, "86146") ||
		strings.HasPrefix(phoneNumber, "86148") ||
		strings.HasPrefix(phoneNumber, "861349") ||
		strings.HasPrefix(phoneNumber, "86192") {
		return true
	}
	return false
}
