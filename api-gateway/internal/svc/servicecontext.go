// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/JiagnNan/apd_New/api-gateway/internal/config"
	"github.com/JiagnNan/apd_New/api-gateway/internal/middleware"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config         config.Config
	Auth           authpb.AuthClient
	AuthMiddleware rest.Middleware
}

// NewServiceContext 加载网关依赖，按配置创建认证 RPC 客户端。
func NewServiceContext(c config.Config) *ServiceContext {
	svc := &ServiceContext{Config: c}
	if c.AuthRPC != nil {
		// 避免 RPC 失败或慢调用日志泄露刷新凭证。
		zrpc.DontLogClientContentForMethod(authpb.Auth_RefreshToken_FullMethodName)
		svc.Auth = authpb.NewAuthClient(zrpc.MustNewClient(*c.AuthRPC).Conn())

	}
	svc.AuthMiddleware = middleware.NewAuthMiddleware(svc.Auth).Handle
	return svc
}
