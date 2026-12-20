package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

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

func (l *CheckAccessTokenLogic) CheckAccessToken(_ *authpb.CheckAccessTokenReq) (*authpb.CheckAccessTokenResp, error) {
	ctx := l.ctx
	claims, err := extractAccessToken(ctx, l.svcCtx)
	if err != nil {
		return nil, err
	}
	if claims == nil {
		return nil, status.Error(codes.Unauthenticated, "invalid session")
	}
	return &authpb.CheckAccessTokenResp{
		UserId:         claims.UserID,
		Platform:       claims.Platform,
		SessionId:      claims.SessionID,
		Jti:            claims.ID,
		TokenExpiresAt: claims.ExpiresAt.Unix(),
	}, nil
}
