package logic

import (
	"context"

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
	// todo: add your logic here and delete this line

	return &authpb.BindContactResp{}, nil
}
