package middleware

import (
	"github.com/JiagnNan/apd_New/commonlib/jwt"
	"net"
	"net/http"
	"strings"

	"github.com/JiagnNan/apd_New/commonlib/mdata"
)

// Mdata 注入 HTTP 请求上下文，并在调用 RPC 时通过 metadata 继续透传。
func Mdata(accessSecret string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims := claimsFromToken(r, accessSecret)
			md := &mdata.Mdata{
				UserId:         userIDFromClaims(claims),
				Platform:       r.Header.Get("X-Platform"),
				DeviceModel:    r.Header.Get("X-Device-Model"),
				SystemVersion:  r.Header.Get("X-System-Version"),
				AppVersion:     r.Header.Get("X-App-Version"),
				SystemLangCode: r.Header.Get("X-System-Lang-Code"),
				LangPack:       r.Header.Get("X-Lang-Pack"),
				LangCode:       r.Header.Get("X-Lang-Code"),
				ClientIp:       clientIP(r),
				UserAgent:      r.UserAgent(),
			}

			next(w, r.WithContext(mdata.ToContext(r.Context(), md)))
		}
	}
}

// 获取连接来源 IP；未配置可信代理前，不信任客户端可伪造的转发头。
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

// 从 Token claims 中读取用户 ID。
func userIDFromClaims(claims *jwt.Claims) int64 {
	if claims == nil {
		return 0
	}
	return claims.UserID
}

// 从 Authorization 头解析并校验 Token claims，失败时返回 nil。
func claimsFromToken(r *http.Request, secret string) *jwt.Claims {
	token := bearerToken(r)
	if token == "" || secret == "" {
		return nil
	}

	claims, err := jwt.ParseToken(token, secret)
	if err != nil {
		return nil
	}
	return claims
}

// 从 Authorization 头提取 Bearer Token。
func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}

	parts := strings.Fields(auth)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}
