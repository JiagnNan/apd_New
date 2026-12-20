package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 退出登录
func (l *LogoutLogic) Logout(in *authpb.LogoutReq) (*authpb.LogoutResp, error) {
	if in == nil {
		return nil, errorx.ERR_PARAM_INVALID
	}

	ctx := l.ctx

	md := mdata.FromContext(ctx)

	if md.UserId <= 0 {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}

	if md.Platform == "" || md.SessionId == "" || md.TokenHash == "" {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}
	uInfo, err2 := l.svcCtx.UserSvc.GetUserById(ctx, md.UserId)
	if err2 != nil {
		return nil, err2
	}
	err := l.svcCtx.AuthSvc.Logout(ctx, md.UserId, md.Platform, md.SessionId, md.TokenHash, uInfo.CountryCode, in.IsAll)

	if err != nil {
		return nil, err
	}

	return &authpb.LogoutResp{}, nil
}
