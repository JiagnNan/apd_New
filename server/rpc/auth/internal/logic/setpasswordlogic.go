package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetPasswordLogic {
	return &SetPasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 设置密码
func (l *SetPasswordLogic) SetPassword(in *authpb.SetPasswordReq) (*authpb.SetPasswordResp, error) {
	ctx := l.ctx
	if in == nil {
		return nil, errorx.ERR_AUTH_KEY_PERM_EMPTY
	}
	md := mdata.FromContext(ctx)

	if md.UserId <= 0 {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}
	if in.VerifyToken == "" {
		return nil, errorx.ERR_PARAM_INVALID
	}
	if in.Password == "" {
		return nil, errorx.ERR_PARAM_INVALID
	}
	if in.ConfirmPassword == "" {
		return nil, errorx.ERR_PARAM_INVALID
	}
	err := l.svcCtx.AuthSvc.SetPassword(ctx, md.UserId, in.VerifyToken, in.Password, in.ConfirmPassword)
	if err != nil {
		return nil, err
	}
	return &authpb.SetPasswordResp{}, nil
}
