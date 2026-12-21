package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type HasPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewHasPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HasPasswordLogic {
	return &HasPasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 检查是否设置密码
func (l *HasPasswordLogic) HasPassword(_ *authpb.HasPasswordReq) (*authpb.HasPasswordResp, error) {
	ctx := l.ctx

	md := mdata.FromContext(ctx)

	if md.UserId <= 0 {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}

	hashPassword, err := l.svcCtx.AuthSvc.HashPassword(ctx, md.UserId)
	if err != nil {
		return nil, err
	}

	return &authpb.HasPasswordResp{
		HasPassword: hashPassword,
	}, nil
}
