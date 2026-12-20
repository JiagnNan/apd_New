package jwt

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v4"
)

type tokenType string

const (
	accessToken  tokenType = "access"
	refreshToken tokenType = "refresh"
)

var ErrSessionExpired = errors.New("JWT session expired")

type Claims struct {
	UserID    int64  `json:"uid"`
	SessionID string `json:"sid"`
	Platform  string `json:"platform"`
	TokenType string `json:"tokenType"`
	jwtlib.RegisteredClaims
}

type TokenPair struct {
	AccessToken     string
	RefreshToken    string
	AccessExpireAt  time.Time
	RefreshExpireAt time.Time
	AccessJTI       string
}

type Config struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type Manager struct {
	accessKey  []byte
	refreshKey []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewManager 校验签名密钥和令牌有效期，创建 JWT 管理器。
func NewManager(cfg Config) (*Manager, error) {
	if len(cfg.AccessSecret) < 32 || len(cfg.RefreshSecret) < 32 {
		return nil, errors.New("JWT HS256 secrets must each contain at least 32 bytes")
	}
	if cfg.AccessSecret == cfg.RefreshSecret {
		return nil, errors.New("JWT access and refresh secrets must differ")
	}
	if cfg.AccessTTL < time.Second || cfg.RefreshTTL/time.Second <= cfg.AccessTTL/time.Second {
		return nil, errors.New("JWT refresh TTL must exceed access TTL at second precision")
	}
	return &Manager{
		accessKey:  []byte(cfg.AccessSecret),
		refreshKey: []byte(cfg.RefreshSecret),
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}, nil
}

// NewSessionID creates the ID for a new login. Refresh reuses the existing ID.
func NewSessionID() (string, error) {
	return randomID()
}

// randomID 生成 16 个随机字节并编码为十六进制 ID。
func randomID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(id[:]), nil
}

func NewVerifyToken() (string, error) {
	return randomTokenId()
}

// randomTokenId 生成 32 个随机字节并编码为十六进制 ID。
func randomTokenId() (string, error) {
	var id [32]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(id[:]), nil
}

// GenerateTokenPair 为新登录的会话签发访问令牌和刷新令牌。
func (m *Manager) GenerateTokenPair(userID int64, sessionID, platform string) (TokenPair, error) {
	identity := Claims{
		UserID:    userID,
		SessionID: sessionID,
		Platform:  platform,
	}
	now := time.Now().UTC().Truncate(time.Second)
	return m.issuePair(identity, now, now.Add(m.refreshTTL))
}

// RotateTokenPair 复用已校验的刷新凭证中的会话身份和截止时间。
func (m *Manager) RotateTokenPair(refresh *Claims) (TokenPair, error) {
	if refresh == nil || refresh.TokenType != string(refreshToken) || refresh.ExpiresAt == nil {
		return TokenPair{}, errors.New("invalid refresh claims")
	}
	now := time.Now().UTC().Truncate(time.Second)
	return m.issuePair(*refresh, now, refresh.ExpiresAt.Time)
}

// issuePair 签发一对令牌，并将有效期限制在会话截止时间内。
func (m *Manager) issuePair(identity Claims, now, deadline time.Time) (TokenPair, error) {
	if !identity.validIdentity() {
		return TokenPair{}, errors.New("invalid JWT session identity")
	}
	if !deadline.After(now) {
		return TokenPair{}, ErrSessionExpired
	}
	accessEnd := now.Add(m.accessTTL)
	if accessEnd.After(deadline) {
		accessEnd = deadline
	}
	access, accessClaims, err := sign(identity, accessToken, m.accessKey, now, accessEnd)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, refreshClaims, err := sign(identity, refreshToken, m.refreshKey, now, deadline)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:     access,
		RefreshToken:    refresh,
		AccessExpireAt:  accessClaims.ExpiresAt.Time,
		RefreshExpireAt: refreshClaims.ExpiresAt.Time,
		AccessJTI:       accessClaims.ID,
	}, nil
}

// sign 为令牌分配唯一 ID，设置签发和过期时间并签名。
func sign(claims Claims, kind tokenType, secret []byte, now, expiresAt time.Time) (string, Claims, error) {
	jti, err := randomID()
	if err != nil {
		return "", Claims{}, err
	}
	claims.TokenType = string(kind)
	claims.RegisteredClaims = jwtlib.RegisteredClaims{
		ID:        jti,
		IssuedAt:  jwtlib.NewNumericDate(now),
		ExpiresAt: jwtlib.NewNumericDate(expiresAt),
	}
	raw, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, &claims).SignedString(secret)
	return raw, claims, err
}

// ParseAccessToken 校验访问令牌并返回其中的用户、平台和会话信息。
func (m *Manager) ParseAccessToken(raw string) (*Claims, error) {
	return parse(raw, accessToken, m.accessKey)
}

// ParseRefreshToken 校验刷新令牌并返回其中的会话信息和过期时间。
func (m *Manager) ParseRefreshToken(raw string) (*Claims, error) {
	return parse(raw, refreshToken, m.refreshKey)
}

// parse 校验 JWT 签名、有效期、令牌类型和会话身份。
func parse(raw string, kind tokenType, secret []byte) (*Claims, error) {
	var claims Claims
	token, err := jwtlib.ParseWithClaims(raw, &claims, func(_ *jwtlib.Token) (any, error) {
		return secret, nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid || !claims.validIdentity() || claims.TokenType != string(kind) ||
		claims.ID == "" || claims.IssuedAt == nil || claims.ExpiresAt == nil ||
		!claims.ExpiresAt.After(claims.IssuedAt.Time) {
		return nil, errors.New("invalid JWT")
	}
	return &claims, nil
}

// validIdentity 检查用户 ID、会话 ID 和登录平台是否合法。
func (c Claims) validIdentity() bool {
	switch c.Platform {
	case "web", "android", "ios":
		return c.UserID > 0 && c.SessionID != ""
	default:
		return false
	}
}

// TokenHash 对完整令牌计算 SHA-256，返回十六进制哈希值。
func TokenHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// 解析并校验 JWT 签名，失败时返回标准 JWT 错误。
func ParseToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwtlib.ParseWithClaims(tokenStr, &Claims{}, func(token *jwtlib.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwtlib.ErrSignatureInvalid
	}

	return claims, nil
}
