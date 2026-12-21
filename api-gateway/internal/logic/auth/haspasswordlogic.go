// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package auth

import (
	"context"

	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"

	"github.com/zeromicro/go-zero/core/logx"
)

type HasPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 检查是否设置密码
func NewHasPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HasPasswordLogic {
	return &HasPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// HasPassword 查询当前用户的登录密码设置状态。
func (l *HasPasswordLogic) HasPassword(_ *types.HasPasswordReq) (*types.HasPasswordResp, error) {
	rpcResp, err := l.svcCtx.Auth.HasPassword(l.ctx, &authpb.HasPasswordReq{})
	if err != nil {
		return nil, err
	}

	return &types.HasPasswordResp{
		HasPassword: rpcResp.HasPassword,
	}, nil
}
