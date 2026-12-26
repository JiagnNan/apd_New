// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package auth

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"

	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BindContactLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 绑定或换绑手机号、邮箱
func NewBindContactLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindContactLogic {
	return &BindContactLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BindContactLogic) BindContact(req *types.BindContactReq) (resp *types.BindContactResp, err error) {
	if req == nil {
		return nil, errorx.ERR_PARAM_INVALID
	}
	_, err = l.svcCtx.Auth.BindContact(l.ctx, &authpb.BindContactReq{
		Number: req.Number, Code: req.Code, VerifyToken: req.VerifyToken,
	})
	if err != nil {
		return nil, err
	}
	return &types.BindContactResp{}, nil
}
