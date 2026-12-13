// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"path"

	"github.com/JiagnNan/apd_New/api-gateway/internal/config"
	"github.com/JiagnNan/apd_New/api-gateway/internal/handler"
	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/middleware"
	"github.com/JiagnNan/apd_New/commonlib/response"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	resthandler "github.com/zeromicro/go-zero/rest/handler"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "etc/main-api.yaml", "the config file")

// configureResponses 统一网关的成功响应和错误响应格式。
func configureResponses() {
	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		if rpcErr, ok := errorx.FromError(err); ok {
			return rpcErr.HTTPStatus(), response.Failure(rpcErr.ErrorCode, rpcErr.MessageKey)
		}
		return http.StatusInternalServerError,
			response.Failure(errorx.ERR_SERVER_INTERNAL.ErrorCode, errorx.ERR_SERVER_INTERNAL.MessageKey)
	})
	// 统一处理成功响应
	httpx.SetOkHandler(func(ctx context.Context, data any) any {
		return response.Success(data)
	})
}

// main 加载配置、注册中间件和路由并启动 API 网关。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	configureResponses()

	// go-zero 默认会在 5xx 时记录请求体，详细日志还会记录响应体。
	restConf := c.RestConf
	restConf.Middlewares.Log = false
	server := rest.MustNewServer(restConf)
	if c.Middlewares.Log {
		server.Use(requestLog(c.Verbose))
	}

	server.Use(middleware.Mdata(c.AuthKey.AccessSecret))

	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

// requestLog 记录请求日志，跳过含刷新令牌的接口。
func requestLog(verbose bool) rest.Middleware {
	logger := resthandler.LogHandler
	if verbose {
		logger = resthandler.DetailedLogHandler
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		logged := logger(next)
		return func(w http.ResponseWriter, r *http.Request) {
			if path.Clean(r.URL.Path) == "/api/v1/auth/refreshToken" {
				next(w, r)
				return
			}
			logged.ServeHTTP(w, r)
		}
	}
}
