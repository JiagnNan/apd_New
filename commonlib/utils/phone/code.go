package utils

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
)

// RandomDigits 使用加密随机数生成指定长度的数字验证码。
func RandomDigits(length int) (string, error) { return randDigits(length) }

// 逐位生成验证码，不依赖整数位宽且避免取模偏差。
func randDigits(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("invalid code length")
	}
	var result strings.Builder
	result.Grow(length)
	for i := 0; i < length; i++ {
		upper := int64(10)
		if i == 0 && length > 1 {
			upper = 9
		}
		digit, err := rand.Int(rand.Reader, big.NewInt(upper))
		if err != nil {
			return "", err
		}
		value := digit.Int64()
		if i == 0 && length > 1 {
			value++
		}
		result.WriteByte(byte('0' + value))
	}
	return result.String(), nil
}
