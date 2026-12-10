// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package main

import (
	"flag"
	"fmt"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/middleware"
	"github.com/JiagnNan/apd_New/commonlib/response"
	"github.com/zeromicro/go-zero/rest/httpx"
	"golang.org/x/net/context"
	"net/http"

	"github.com/JiagnNan/apd_New/api-gateway/internal/config"
	"github.com/JiagnNan/apd_New/api-gateway/internal/handler"
	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/main-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	//	???
	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		if rpcErr, ok := errorx.FromError(err); ok {
			return rpcErr.HTTPStatus(), response.Failure(rpcErr.ErrorCode, rpcErr.MessageKey)
		}
		return http.StatusInternalServerError,
			response.Failure(errorx.ERR_SERVER_INTERNAL.ErrorCode, errorx.ERR_SERVER_INTERNAL.MessageKey)
	})

	server := rest.MustNewServer(c.RestConf)

	server.Use(middleware.Mdata(c.AuthKey.AccessSecret))

	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
