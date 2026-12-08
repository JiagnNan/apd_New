package middleware

import (
	"net"
	"net/http"

	"github.com/JiagnNan/apd_New/commonlib/mdata"
)

// Mdata 注入 HTTP 请求上下文，并在调用 RPC 时通过 metadata 继续透传。
func Mdata() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			md := &mdata.Mdata{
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
