package logic

import (
	"context"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckAccessTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckAccessTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckAccessTokenLogic {
	return &CheckAccessTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CheckAccessTokenLogic) CheckAccessToken(in *authpb.CheckAccessTokenReq) (*authpb.CheckAccessTokenResp, error) {
	// todo: add your logic here and delete this line

	return &authpb.CheckAccessTokenResp{}, nil
}
