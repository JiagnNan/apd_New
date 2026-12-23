package auth

type CodeType uint8

const (
	CodeTypeUnknown CodeType = iota
	CodeTypeLogin
	CodeTypeRegister
	CodeTypeChangePhone
	CodeTypeChangeEmail
	CodeTypeSetPassword
	CodeTypeChangePassword
	CodeTypeForgotPassword
	CodeTypeBindPhone // 8 首次绑定手机号
	CodeTypeBindEmail // 9 首次绑定邮箱
	CodeTypeBindNewPhone
	CodeTypeBindNewEmail
)

// Valid 判断验证码用途是否为登录或注册。
func (t CodeType) Valid() bool {
	switch t {
	case CodeTypeLogin, CodeTypeRegister, CodeTypeChangePhone,
		CodeTypeChangeEmail, CodeTypeSetPassword, CodeTypeChangePassword,
		CodeTypeForgotPassword, CodeTypeBindPhone, CodeTypeBindEmail, CodeTypeBindNewPhone, CodeTypeBindNewEmail:
		return true
	default:
		return false
	}
}

type LoginType uint8

const (
	LoginTypeUnknown LoginType = iota
	PasswordLoginType
	PhoneLoginType
	EmailLoginType
)
