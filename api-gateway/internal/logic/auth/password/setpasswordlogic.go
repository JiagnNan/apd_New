// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package password

import (
	"context"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"

	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 设置密码
func NewSetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetPasswordLogic {
	return &SetPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetPasswordLogic) SetPassword(req *types.SetPasswordReq) (resp *types.SetPasswordResp, err error) {
	ctx := l.ctx
	_, err = l.svcCtx.Auth.SetPassword(ctx, &authpb.SetPasswordReq{
		VerifyToken:     req.VerifyToken,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	})
	if err != nil {
		return nil, err
	}
	return &types.SetPasswordResp{}, nil
}
