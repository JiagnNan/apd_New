package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"strconv"
	"strings"

	"go_api_pld/common/countryx"
	jwtx "go_api_pld/common/jwt"
	"go_api_pld/common/mdata"
)

// Mdata 注入 HTTP 请求上下文，并在调用 RPC 时通过 metadata 继续透传。
func Mdata(accessSecret string, countryConfigs ...countryx.Config) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims := claimsFromToken(r, accessSecret)
			token := bearerToken(r)
			countryCode, minimumAge := requestCountry(r, countryConfigs)
			// 非认证类请求头只作展示或诊断元数据，不能用于权限与租户判断。
			md := &mdata.Mdata{
				UserId:         userIDFromClaims(claims),
				Jti:            jtiFromClaims(claims),
				TokenType:      tokenTypeFromClaims(claims),
				TokenHash:      tokenHash(token),
				TokenExpiresAt: tokenExpiresAtFromClaims(claims),
				Layer:          int32FromHeader(r, "X-Layer"),
				ApiId:          int32FromHeader(r, "X-Api-Id"),
				DeviceModel:    r.Header.Get("X-Device-Model"),
				SystemVersion:  r.Header.Get("X-System-Version"),
				AppVersion:     r.Header.Get("X-App-Version"),
				SystemLangCode: r.Header.Get("X-System-Lang-Code"),
				LangPack:       r.Header.Get("X-Lang-Pack"),
				LangCode:       r.Header.Get("X-Lang-Code"),
				ClientIp:       clientIP(r),
				CountryCode:    countryCode,
				MinimumAge:     minimumAge,
				MerchantId:     int64FromHeader(r, "X-Merchant-Id"),
				Mid:            int64FromHeader(r, "X-Mid"),
				Sid:            int64FromHeader(r, "X-Sid"),
				AuthKeyId:      int64FromHeader(r, "X-Auth-Key-Id"),
				PermAuthKeyId:  int64FromHeader(r, "X-Perm-Auth-Key-Id"),
				UserAgent:      r.UserAgent(),
			}

			next(w, r.WithContext(mdata.ToContext(r.Context(), md)))
		}
	}
}

// requestCountry 只使用服务端域名配置解析国家规则，避免信任客户端传入的国家码。
func requestCountry(r *http.Request, configs []countryx.Config) (int64, int64) {
	if r == nil || len(configs) == 0 {
		return 0, 0
	}
	return configs[0].Resolve(r.Host)
}

// 从 Token claims 中读取用户 ID。
func userIDFromClaims(claims *jwtx.Claims) int64 {
	if claims == nil {
		return 0
	}
	return claims.Uid
}

// 从 Token claims 中读取 jti。
func jtiFromClaims(claims *jwtx.Claims) string {
	if claims == nil {
		return ""
	}
	return claims.Jti
}

// 从 Token claims 中读取 token 类型。
func tokenTypeFromClaims(claims *jwtx.Claims) string {
	if claims == nil {
		return ""
	}
	return claims.TokenType
}

// 从 Token claims 中读取过期时间。
func tokenExpiresAtFromClaims(claims *jwtx.Claims) int64 {
	if claims == nil || claims.ExpiresAt == nil {
		return 0
	}
	return claims.ExpiresAt.Unix()
}

// 对原始 Token 做哈希，避免在上下文或日志中传递明文 Token。
func tokenHash(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// 从 Authorization 头解析并校验 Token claims，失败时返回 nil。
func claimsFromToken(r *http.Request, secret string) *jwtx.Claims {
	token := bearerToken(r)
	if token == "" || secret == "" {
		return nil
	}

	claims, err := jwtx.ParseToken(token, secret)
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

// 获取连接来源 IP；未配置可信代理前，不信任客户端可伪造的转发头。
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

// 从请求头读取 int64 值，解析失败时返回 0。
func int64FromHeader(r *http.Request, key string) int64 {
	v, _ := strconv.ParseInt(r.Header.Get(key), 10, 64)
	return v
}

// 从请求头读取 int32 值，解析失败时返回 0。
func int32FromHeader(r *http.Request, key string) int32 {
	return int32(int64FromHeader(r, key))
}
