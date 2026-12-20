package password

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
)

func ValidatePassword(password string) error {
	if len(password) < 7 || len(password) > 16 {
		return errors.New("password must be between 7 and 16 characters")
	}
	hasLetter := false
	hasDigit := false
	for _, c := range password {
		switch {
		case 'a' <= c && c <= 'z':
			hasLetter = true
		case 'A' <= c && c <= 'Z':
			hasLetter = true
		case '0' <= c && c <= '9':
			hasDigit = true
		case c < '!' || c > '~':
			return errors.New("密码包含不支持的字符")
		}
	}
	if !hasLetter || !hasDigit {
		return errors.New("密码必须包含字母和数字")
	}

	return nil
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func ComparePassword(password string, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
