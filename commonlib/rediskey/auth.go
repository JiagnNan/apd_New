package rediskey

import "fmt"

// AuthSession 按用户 ID 和平台定位会话。String 保存会话 JSON，随刷新令牌过期。
func AuthSession(userID int64, platform string) string {
	return fmt.Sprintf("auth:session:%d:%s", userID, platform)
}

func AuthSessionByUserId(userID int64) string {
	return fmt.Sprintf("auth:session:%d", userID)
}

// VerificationCode 按手机号或邮箱定位验证码 String，缓存 5 分钟，现有格式不区分登录和注册。
func VerificationCode(account string) string {
	return "auth:send:phone:code:" + account
}

func VerifyToken(tokenHash string) string {
	return fmt.Sprintf("auth:verify:token:%s", tokenHash)
}
