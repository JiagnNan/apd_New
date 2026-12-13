// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package auth

import (
	"context"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"

	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type NumberLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewNumberLoginLogic 为当前请求创建验证码登录逻辑。
func NewNumberLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NumberLoginLogic {
	return &NumberLoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// NumberLogin 调用认证服务验证账号和验证码，返回登录凭证。
func (l *NumberLoginLogic) NumberLogin(req *types.NumberLoginReq) (resp *types.TokenResp, err error) {
	t, err := l.svcCtx.Auth.NumberLogin(l.ctx, &authpb.NumberLoginReq{
		Number: req.Number,
		Code:   req.Code,
	})
	if err != nil {
		return nil, err
	}
	res := &types.TokenResp{
		AccessToken:          t.AccessToken,
		RefreshToken:         t.RefreshToken,
		AccessTokenExpireAt:  t.AccessTokenExpireAt,
		RefreshTokenExpireAt: t.RefreshTokenExpireAt,
		Jti:                  t.Jti,
	}
	return res, nil
}
