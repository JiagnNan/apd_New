package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RefreshImUserSigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRefreshImUserSigLogic 为本次 IM 凭证刷新绑定请求上下文和服务依赖。
func NewRefreshImUserSigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshImUserSigLogic {
	return &RefreshImUserSigLogic{ctx: ctx, svcCtx: svcCtx}
}

// RefreshImUserSig issues credentials for the current business session.
func (s *RefreshImUserSigLogic) RefreshImUserSig(_ *authpb.ImUserSigReq) (*authpb.ImUserSigResp, error) {
	ctx := s.ctx
	claims, err := extractAccessToken(ctx, s.svcCtx)
	if err != nil {
		return nil, err
	}
	if claims == nil {
		return nil, status.Error(codes.Unauthenticated, "invalid session")
	}
	if !s.svcCtx.IM.Enabled() {
		logx.WithContext(ctx).Errorf("refresh IM UserSig: stage=availability user_id=%d reason=IM disabled or initialization failed", claims.UserID)
		return nil, status.Error(codes.Unavailable, "IM is unavailable")
	}
	info, err := s.svcCtx.IM.IssueUserSig(ctx, claims.UserID)
	if err != nil {
		// IssueUserSig returns local signing errors without including credentials.
		logx.WithContext(ctx).Errorf("refresh IM UserSig: stage=sign user_id=%d err=%v", claims.UserID, err)
		return nil, status.Error(codes.Unavailable, "IM credentials unavailable")
	}
	return &authpb.ImUserSigResp{
		SdkAppId:  info.SDKAppID,
		UserId:    info.UserID,
		UserSig:   info.UserSig,
		ExpiresAt: info.ExpiresAt,
	}, nil
}
