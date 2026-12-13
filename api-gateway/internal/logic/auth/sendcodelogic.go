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

type SendCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSendCodeLogic 为当前请求创建验证码发送逻辑。
func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SendCode 将接收账号和验证码用途传给认证服务。
func (l *SendCodeLogic) SendCode(req *types.SendCodeReq) (resp *types.SendCodeResp, err error) {
	v, err := l.svcCtx.Auth.SendCode(l.ctx, &authpb.SendCodeReq{
		Number:   req.Number,
		CodeType: req.CodeType,
	})
	if err != nil {
		return nil, err
	}
	res := &types.SendCodeResp{
		PhoneCode: v.PhoneCode,
		SentType:  v.SentType,
		CodeType:  v.CodeType,
		NextType:  v.NextType,
		TimeOut:   v.TimeOut,
		ExpiresAt: v.ExpiresAt,
	}

	return res, nil
}
