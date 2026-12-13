package main

import (
	"context"
	"flag"
	"fmt"
	baseConfig "github.com/JiagnNan/apd_New/commonlib/config"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/config"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/server"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"
	"time"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const userCodeRefillTimeout = 5 * time.Second

var configFile = flag.String("f", "etc/auth.yaml", "the config file")

// main 加载配置，启动认证 RPC 服务和号码池补号任务。
func main() {
	flag.Parse()

	//fileData, err := os.ReadFile("./etc/auth.yaml")

	var c config.Config
	conf.MustLoad(*configFile, &c)
	stats := &c.Middlewares.StatConf
	stats.IgnoreContentMethods = append(stats.IgnoreContentMethods, authpb.Auth_RefreshToken_FullMethodName)
	ctx := svc.NewServiceContext(c)

	bootCtx, cancel := context.WithTimeout(context.Background(), userCodeRefillTimeout)
	err := ctx.BaseSvc.SupplementUserCodes(bootCtx)
	cancel()
	if err != nil {
		logx.Errorf("启动补号失败: %v", err)
	}

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		authpb.RegisterAuthServer(grpcServer, server.NewAuthServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	s.AddUnaryInterceptors(errorx.UnaryServerInterceptor)
	defer s.Stop()

	refillCtx, stopRefill := context.WithCancel(context.Background())
	defer stopRefill()
	go runUserCodeRefill(refillCtx, ctx)

	err = baseConfig.Init(ctx.DB)

	if err != nil {
		logx.Errorf("加载基础配置失败: %v", err)
		return
	}

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}

// runUserCodeRefill 每分钟检查并补充用户号码池，收到取消信号后退出。
func runUserCodeRefill(ctx context.Context, svcCtx *svc.ServiceContext) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			roundCtx, cancel := context.WithTimeout(ctx, userCodeRefillTimeout)
			err := svcCtx.BaseSvc.SupplementUserCodes(roundCtx)
			cancel()
			if err != nil {
				logx.Errorf("定时补号失败: %v", err)
			}
		}
	}
}
