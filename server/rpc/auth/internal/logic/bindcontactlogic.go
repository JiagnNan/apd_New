package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/errorx"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type BindContactLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBindContactLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindContactLogic {
	return &BindContactLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 换绑phone or email
func (l *BindContactLogic) BindContact(in *authpb.BindContactReq) (*authpb.BindContactResp, error) {
	if in == nil {
		return nil, errorx.ERR_PARAM_INVALID
	}
	if err := l.svcCtx.AuthSvc.SetBindContact(l.ctx, in.VerifyToken, in.Number, in.Code); err != nil {
		return nil, err
	}
	return &authpb.BindContactResp{}, nil
}
