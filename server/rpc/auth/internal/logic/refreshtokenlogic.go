package logic

import (
	"context"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefreshTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRefreshTokenLogic 为本次令牌刷新绑定请求上下文和服务依赖。
func NewRefreshTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RefreshToken 刷新会话并返回新令牌及其过期时间。
func (l *RefreshTokenLogic) RefreshToken(in *authpb.RefreshTokenReq) (*authpb.TokenResp, error) {
	pair, err := l.svcCtx.AuthSvc.RefreshToken(l.ctx, in.GetRefreshToken())
	if err != nil {
		return nil, err
	}
	return &authpb.TokenResp{
		AccessToken:          pair.AccessToken,
		RefreshToken:         pair.RefreshToken,
		AccessTokenExpireAt:  pair.AccessExpireAt.Unix(),
		RefreshTokenExpireAt: pair.RefreshExpireAt.Unix(),
		Jti:                  pair.AccessJTI,
	}, nil
}
