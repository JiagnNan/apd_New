// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package auth

import (
	"context"

	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RefreshTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 刷新登录凭证
func NewRefreshTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RefreshToken 检查刷新令牌参数并向认证服务换取新令牌。
func (l *RefreshTokenLogic) RefreshToken(req *types.RefreshTokenReq) (*types.TokenResp, error) {
	if req == nil || req.RefreshToken == "" {
		return nil, errorx.ERR_PARAM_INVALID
	}
	if l.svcCtx.Auth == nil {
		return nil, errorx.ERR_SERVER_INTERNAL
	}
	pair, err := l.svcCtx.Auth.RefreshToken(l.ctx, &authpb.RefreshTokenReq{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		return nil, err
	}
	return &types.TokenResp{
		AccessToken:          pair.AccessToken,
		RefreshToken:         pair.RefreshToken,
		AccessTokenExpireAt:  pair.AccessTokenExpireAt,
		RefreshTokenExpireAt: pair.RefreshTokenExpireAt,
		Jti:                  pair.Jti,
	}, nil
}
