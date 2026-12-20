package auth

import (
	"encoding/json"
	"errors"
	"github.com/JiagnNan/apd_New/commonlib/rediskey"
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"golang.org/x/net/context"
	"time"
)

type SessionDao struct {
	redisClient *redisx.Client
}

// NewSessionDao 创建使用 Redis 存取登录会话的 DAO。
func NewSessionDao(client *redisx.Client) *SessionDao {
	return &SessionDao{
		redisClient: client,
	}
}

type Session struct {
	SessionId       string `json:"sid"`
	AccessHash      string `json:"accessHash"`
	RefreshHash     string `json:"refreshHash"`
	RefreshExpireAt int64  `json:"refreshExpireAt"`
	DeviceId        string `json:"deviceId,optional"`
}

// GetSession 按用户 ID 和平台读取当前会话。
func (d *SessionDao) GetSession(ctx context.Context, userID int64, platform string) (*Session, error) {
	raw, err := d.redisClient.Get(ctx, rediskey.AuthSession(userID, platform))
	if err != nil {
		return nil, err
	}
	var session Session
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

// SaveSession 覆盖用户在该平台的会话，并设置与刷新令牌相同的过期时间。
func (d *SessionDao) SaveSession(ctx context.Context, userId int64, platform string, session Session) error {
	key := rediskey.AuthSession(userId, platform)
	t := time.Until(time.Unix(session.RefreshExpireAt, 0))
	if t <= 0 {
		return errors.New("session expired")
	}
	b, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return d.redisClient.Set(ctx, key, b, t)
}

func (d *SessionDao) DeleteSession(ctx context.Context, userId int64, platform, sessionId, tokenHash string) (bool, error) {
	key := rediskey.AuthSession(userId, platform)
	ok, err := d.deleteSessions(ctx, []string{key}, sessionId, tokenHash)
	if err != nil {
		return false, err
	}
	return ok, nil
}

func (d *SessionDao) DeleteAllSession(ctx context.Context, userId int64, platform, sessionId, tokenHash string) (bool, error) {
	keys := []string{
		rediskey.AuthSession(userId, platform),
	}

	for _, p := range []string{"web", "android", "ios"} {
		if p != platform {
			keys = append(keys, rediskey.AuthSession(userId, p))
		}
	}
	ok, err := d.deleteSessions(ctx, keys, sessionId, tokenHash)
	if err != nil {
		return false, err
	}
	return ok, nil
}

// RotateSession 只替换当前会话的两个哈希。同一个旧凭证只能成功一次，
// 刷新过程中发生的重新登录或退出也不能被旧会话覆盖。
func (d *SessionDao) RotateSession(ctx context.Context, userID int64, platform, oldRefreshHash string, next Session) (bool, error) {
	const script = `
local raw = redis.call('GET', KEYS[1])
if not raw or redis.call('PTTL', KEYS[1]) <= 0 then
    return 0
end
local current = cjson.decode(raw)
if current.sid ~= ARGV[1] or current.refreshHash ~= ARGV[2]
    or current.refreshExpireAt ~= tonumber(ARGV[3]) then
    return 0
end
current.accessHash = ARGV[4]
current.refreshHash = ARGV[5]
redis.call('SET', KEYS[1], cjson.encode(current), 'KEEPTTL')
return 1
`
	result, err := d.redisClient.Eval(ctx, script, []string{rediskey.AuthSession(userID, platform)},
		next.SessionId, oldRefreshHash, next.RefreshExpireAt, next.AccessHash, next.RefreshHash)
	if err != nil {
		return false, err
	}
	return result == int64(1), nil
}
func (d *SessionDao) SaveVerifyToken(ctx context.Context, tokenHash string, info *model.VerifyTokenInfo) error {
	if info.ExpiresAt <= 0 {
		return errors.New("token expired")
	}

	marshal, err := json.Marshal(info)
	if err != nil {
		return err
	}

	ttl := time.Until(time.Unix(info.ExpiresAt, 0))
	if ttl <= 0 {
		return errors.New("verify token expired")
	}
	return d.redisClient.Set(ctx, rediskey.VerifyToken(tokenHash), marshal, ttl)
}

// GetVerifyToken 根据凭证哈希从 Redis 读取验证信息。
func (d *SessionDao) GetVerifyToken(ctx context.Context, tokenHash string) (*model.VerifyTokenInfo, error) {
	raw, err := d.redisClient.Get(ctx, rediskey.VerifyToken(tokenHash))
	if err != nil {
		return nil, err
	}
	var info model.VerifyTokenInfo
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// DeleteVerifyToken 在业务事务提交后清理 Redis 中的验证凭证。
func (d *SessionDao) DeleteVerifyToken(ctx context.Context, tokenHash string) error {
	return d.redisClient.Del(ctx, rediskey.VerifyToken(tokenHash))
}

// deleteSessions 原子校验当前会话，并删除指定平台的会话。
func (d *SessionDao) deleteSessions(
	ctx context.Context,
	keys []string,
	sessionId, tokenHash string,
) (bool, error) {

	const script = `
-- 1. 获取当前平台的会话
local raw = redis.call('GET', KEYS[1])

-- 2. 判断会话是否存在、是否还有有效期
if not raw or redis.call('PTTL', KEYS[1]) <= 0 then
    return 0
end

-- 3. 将 JSON 字符串转换为 Lua 表
local current = cjson.decode(raw)

-- 4. 比较会话 ID 和 AccessToken 哈希
if current.sid ~= ARGV[1] or current.accessHash ~= ARGV[2] then
    return 0
end

-- 5. 删除传入的所有会话 Key
return redis.call('DEL', unpack(KEYS))
`

	result, err := d.redisClient.Eval(
		ctx,
		script,
		keys,
		sessionId,
		tokenHash,
	)

	if err != nil {
		return false, err
	}

	count, ok := result.(int64)
	if !ok {
		return false, errors.New("unexpected logout script result")
	}

	return count > 0, nil
}
