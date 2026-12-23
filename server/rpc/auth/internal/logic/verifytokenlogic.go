package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	model "github.com/JiagnNan/apd_New/server/model/auth"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type VerifyTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVerifyTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifyTokenLogic {
	return &VerifyTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VerifyTokenLogic) VerifyToken(in *authpb.VerifyTokenReq) (*authpb.VerifyTokenResp, error) {
	ctx := l.ctx
	md := mdata.FromContext(ctx)

	if md.UserId <= 0 {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}
	if in.Number == "" || in.Code == "" {
		return nil, errorx.ERR_PARAM_INVALID
	}

	changePhone := int64(model.CodeTypeChangePhone)
	changeEmail := int64(model.CodeTypeChangeEmail)
	changePassword := int64(model.CodeTypeChangePassword)
	setPassword := int64(model.CodeTypeSetPassword)
	bindPhone := int64(model.CodeTypeBindPhone)
	bindEmail := int64(model.CodeTypeBindEmail)

	switch in.CodeType {
	case changePhone, changeEmail, changePassword, setPassword, bindPhone, bindEmail:
	default:
		return nil, errorx.ERR_VERIFY_PURPOSE_INVALID
	}
	codeType := model.CodeType(in.CodeType)

	token, expiresAt, err := l.svcCtx.AuthSvc.VerifyToken(ctx, md.UserId, in.Number, in.Code, codeType)
	if err != nil {
		log.Errorx(ctx, "Error verifying token %v", err)
		return nil, err
	}

	return &authpb.VerifyTokenResp{
		VerifyToken: token,
		ExpiresAt:   expiresAt,
	}, nil
}
