package middleware

import (
	"github.com/JiagnNan/apd_New/commonlib/jwt"
	"net/http"
	"strings"

	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/metadata"
)

type AuthMiddleware struct {
	Auth authpb.AuthClient
}

// NewAuthMiddleware 注入认证服务客户端。
func NewAuthMiddleware(auth authpb.AuthClient) *AuthMiddleware {
	return &AuthMiddleware{Auth: auth}
}

// Handle 校验访问令牌，将认证服务确认的身份传给下游。
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		values := r.Header.Values("Authorization")
		if len(values) != 1 {
			httpx.ErrorCtx(ctx, w, errorx.ERR_AUTH_KEY_INVALID)
			return
		}
		parts := strings.Fields(values[0])
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httpx.ErrorCtx(ctx, w, errorx.ERR_AUTH_KEY_INVALID)
			return
		}
		if m.Auth == nil {
			httpx.ErrorCtx(ctx, w, errorx.ERR_SERVER_INTERNAL)
			return
		}

		// 只给本次鉴权 RPC 附加凭证。
		//从当前 Context 中获取即将发送给其他 RPC 服务的元数据。
		out, _ := metadata.FromOutgoingContext(ctx)
		if out == nil {
			out = metadata.MD{}
		}
		out.Set("authorization", "Bearer "+parts[1])

		rpcCtx := metadata.NewOutgoingContext(ctx, out)
		resp, err := m.Auth.CheckAccessToken(rpcCtx, &authpb.CheckAccessTokenReq{})
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
			return
		}
		if resp == nil || resp.UserId <= 0 || resp.Platform == "" || resp.SessionId == "" {
			httpx.ErrorCtx(ctx, w, errorx.ERR_SERVER_INTERNAL)
			return
		}

		// 保留原请求的设备和网络信息。
		md := *mdata.FromContext(ctx)
		md.UserId = resp.UserId
		md.Platform = resp.Platform
		md.Jti = resp.Jti
		md.TokenExpiresAt = resp.TokenExpiresAt
		md.SessionId = resp.SessionId
		md.TokenHash = jwt.TokenHash(parts[1])

		ctx = mdata.ToContext(ctx, &md)

		next(w, r.WithContext(ctx))
	}
}
