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

type VerifyTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// verify_token
func NewVerifyTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifyTokenLogic {
	return &VerifyTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VerifyTokenLogic) VerifyToken(req *types.VerifyTokenReq) (resp *types.VerifyTokenResp, err error) {

	rpcResp, err := l.svcCtx.Auth.VerifyToken(l.ctx, &authpb.VerifyTokenReq{
		Number:   req.Number,
		Code:     req.Code,
		CodeType: req.Code_type,
	})
	if err != nil {
		return nil, err
	}
	resp = &types.VerifyTokenResp{
		Verify_token: rpcResp.VerifyToken,
		Expires_at:   rpcResp.ExpiresAt,
	}
	return
}
