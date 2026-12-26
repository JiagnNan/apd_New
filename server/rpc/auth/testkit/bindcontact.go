//go:build bindintegration

// Package testkit 仅供跨模块联调测试装配真实 RPC 服务。
package testkit

import (
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/server"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"
	"github.com/JiagnNan/apd_New/server/service/auth"
)

func NewAuthServer(service *auth.AuthSvc) authpb.AuthServer {
	return server.NewAuthServer(&svc.ServiceContext{AuthSvc: service})
}
