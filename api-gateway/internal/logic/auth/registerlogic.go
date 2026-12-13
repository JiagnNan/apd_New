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

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRegisterLogic 为当前请求创建注册逻辑。
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Register 将账号和验证码提交给认证服务，返回新用户的登录凭证。
func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.TokenResp, err error) {
	// todo: add your logic here and delete this line
	t, err := l.svcCtx.Auth.Register(l.ctx, &authpb.RegisterReq{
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
