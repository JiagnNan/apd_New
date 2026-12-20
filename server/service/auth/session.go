package auth

import (
	"errors"

	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/jwt"
	authDao "github.com/JiagnNan/apd_New/server/dao/auth"
	"golang.org/x/net/context"
)

// CreateSession 为当前平台创建新会话，保存成功后返回一对令牌。
func (s *AuthSvc) CreateSession(ctx context.Context, userId int64, platform string) (*jwt.TokenPair, error) {
	sessionId, err := jwt.NewSessionID()
	if err != nil {
		return nil, errorx.ERR_SERVER_INTERNAL
	}
	pair, err := s.jManager.GenerateTokenPair(userId, sessionId, platform)
	if err != nil {
		return nil, err
	}
	err = s.sessionDao.SaveSession(ctx, userId, platform, sessionForPair(sessionId, pair))
	if err != nil {
		return nil, err
	}
	return &pair, nil
}

// sessionForPair 将会话 ID、令牌哈希和刷新截止时间封装为 Redis 会话记录。
func sessionForPair(sessionID string, pair jwt.TokenPair) authDao.Session {
	return authDao.Session{
		SessionId:       sessionID,
		AccessHash:      jwt.TokenHash(pair.AccessToken),
		RefreshHash:     jwt.TokenHash(pair.RefreshToken),
		RefreshExpireAt: pair.RefreshExpireAt.Unix(),
	}
}

// RefreshToken 以签名中的用户、平台和会话为准，只有 Redis 原子替换成功才返回新凭证。
func (s *AuthSvc) RefreshToken(ctx context.Context, raw string) (*jwt.TokenPair, error) {
	if raw == "" {
		return nil, errorx.ERR_PARAM_INVALID
	}
	claims, err := s.jManager.ParseRefreshToken(raw)
	if err != nil {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}
	active, err := s.authDao.IsAccountActive(ctx, claims.UserID)
	if err != nil {
		return nil, errorx.ERR_SERVER_INTERNAL
	}
	if !active {
		return nil, errorx.ERR_SESSION_REVOKED
	}
	pair, err := s.jManager.RotateTokenPair(claims)
	if errors.Is(err, jwt.ErrSessionExpired) {
		return nil, errorx.ERR_AUTH_KEY_INVALID
	}
	if err != nil {
		return nil, errorx.ERR_SERVER_INTERNAL
	}
	swapped, err := s.sessionDao.RotateSession(ctx, claims.UserID, claims.Platform,
		jwt.TokenHash(raw), sessionForPair(claims.SessionID, pair))
	if err != nil {
		return nil, errorx.ERR_SERVER_INTERNAL
	}
	if !swapped {
		return nil, errorx.ERR_SESSION_REVOKED
	}
	return &pair, nil
}

func (s *AuthSvc) CheckAccessToken(ctx context.Context, raw string) (*jwt.Claims, error) {
	return nil, nil
}
