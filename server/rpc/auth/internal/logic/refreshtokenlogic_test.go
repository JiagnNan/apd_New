package logic

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/jwt"
	"github.com/JiagnNan/apd_New/commonlib/rediskey"
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	authdao "github.com/JiagnNan/apd_New/server/dao/auth"
	userdao "github.com/JiagnNan/apd_New/server/dao/user"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"
	"github.com/JiagnNan/apd_New/server/service/auth"
	"github.com/alicebob/miniredis/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type refreshFixture struct {
	logic    *RefreshTokenLogic
	tokens   *jwt.Manager
	sessions *authdao.SessionDao
	cache    *miniredis.Miniredis
	db       sqlmock.Sqlmock
	login    *jwt.TokenPair
	key      string
}

// newRefreshFixture 用模拟数据库和内存 Redis 创建已登录的测试会话。
func newRefreshFixture(t *testing.T) *refreshFixture {
	t.Helper()
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		conn.Close()
	})
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: conn, SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	cache := miniredis.RunT(t)
	client := redisx.NewLazyRedis(redisx.Config{Addr: cache.Addr()})
	t.Cleanup(func() { client.Close() })
	sessions := authdao.NewSessionDao(client)
	tokens, err := jwt.NewManager(jwt.Config{
		AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("r", 32),
		AccessTTL: time.Hour, RefreshTTL: 2 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	service := auth.NewAuthSvc(authdao.NewAuthDao(db), userdao.NewUserDao(db), nil, sessions, tokens)
	login, err := service.CreateSession(t.Context(), 42, "web")
	if err != nil {
		t.Fatal(err)
	}
	return &refreshFixture{
		logic:  NewRefreshTokenLogic(t.Context(), &svc.ServiceContext{AuthSvc: service}),
		tokens: tokens, sessions: sessions, cache: cache, db: mock, login: login,
		key: rediskey.AuthSession(42, "web"),
	}
}

// expectAccount 设置对测试账号状态查询的预期。
func (f *refreshFixture) expectAccount() *sqlmock.ExpectedQuery {
	return f.db.ExpectQuery("SELECT .* FROM .user_info. WHERE id = ").WithArgs(int64(42))
}

// activeAccount 模拟账号正常且可继续刷新会话。
func (f *refreshFixture) activeAccount() {
	f.expectAccount().WillReturnRows(sqlmock.NewRows([]string{"is_logoff", "black_time"}).AddRow(0, 0))
}

// refresh 用给定的刷新令牌调用待测 RPC 逻辑。
func (f *refreshFixture) refresh(raw string) (*authpb.TokenResp, error) {
	return f.logic.RefreshToken(&authpb.RefreshTokenReq{RefreshToken: raw})
}

// TestRefreshTokenConcurrent 验证并发使用同一刷新令牌时只有一次成功。
func TestRefreshTokenConcurrent(t *testing.T) {
	f := newRefreshFixture(t)
	old, err := f.sessions.GetSession(t.Context(), 42, "web")
	if err != nil {
		t.Fatal(err)
	}
	old.DeviceId = "preserve-device"
	if err := f.sessions.SaveSession(t.Context(), 42, "web", *old); err != nil {
		t.Fatal(err)
	}
	f.cache.FastForward(15 * time.Minute)
	ttl := f.cache.TTL(f.key)
	const count = 8
	type result struct {
		pair *authpb.TokenResp
		err  error
	}
	results := make(chan result, count)
	start := make(chan struct{})
	for range count {
		f.activeAccount()
		go func() {
			<-start
			pair, err := f.refresh(f.login.RefreshToken)
			results <- result{pair, err}
		}()
	}
	close(start)
	var winner *authpb.TokenResp
	for range count {
		r := <-results
		if r.err == nil {
			if winner != nil {
				t.Fatal("old refresh token succeeded more than once")
			}
			winner = r.pair
		} else if r.pair != nil || !errors.Is(r.err, errorx.ERR_SESSION_REVOKED) {
			t.Fatalf("unexpected refresh failure: %v", r.err)
		}
	}
	if winner == nil || winner.AccessToken == f.login.AccessToken || winner.RefreshToken == f.login.RefreshToken {
		t.Fatal("expected one new token pair")
	}
	current, err := f.sessions.GetSession(t.Context(), 42, "web")
	if err != nil {
		t.Fatal(err)
	}
	if current.SessionId != old.SessionId || current.DeviceId != old.DeviceId ||
		current.RefreshExpireAt != old.RefreshExpireAt || f.cache.TTL(f.key) != ttl ||
		current.AccessHash != jwt.TokenHash(winner.AccessToken) || current.RefreshHash != jwt.TokenHash(winner.RefreshToken) {
		t.Fatal("wrong Redis hashes, identity or expiration")
	}
	access, err := f.tokens.ParseAccessToken(winner.AccessToken)
	if err != nil || access.ID != winner.Jti || access.ExpiresAt.Unix() != winner.AccessTokenExpireAt ||
		winner.RefreshTokenExpireAt != old.RefreshExpireAt {
		t.Fatal("invalid response metadata")
	}
	f.activeAccount()
	if pair, err := f.refresh(f.login.RefreshToken); pair != nil || !errors.Is(err, errorx.ERR_SESSION_REVOKED) {
		t.Fatal("old refresh token can be reused")
	}
	f.activeAccount()
	if _, err := f.refresh(winner.RefreshToken); err != nil {
		t.Fatalf("new token is not usable: %v", err)
	}
}

// TestRefreshTokenRejected 验证无效令牌、失效会话和异常账号的刷新请求会被拒绝。
func TestRefreshTokenRejected(t *testing.T) {
	f := newRefreshFixture(t)
	check := func(raw string, want error) {
		t.Helper()
		before, _ := f.cache.Get(f.key)
		pair, err := f.refresh(raw)
		after, _ := f.cache.Get(f.key)
		if pair != nil || !errors.Is(err, want) || before != after {
			t.Fatalf("got %v, want %v and unchanged session", err, want)
		}
	}
	raw := f.login.RefreshToken
	check("", errorx.ERR_PARAM_INVALID)
	check("bad-token", errorx.ERR_AUTH_KEY_INVALID)
	check(f.login.AccessToken, errorx.ERR_AUTH_KEY_INVALID)
	check(raw+"x", errorx.ERR_AUTH_KEY_INVALID)
	for _, rows := range []*sqlmock.Rows{
		sqlmock.NewRows([]string{"is_logoff", "black_time"}),
		sqlmock.NewRows([]string{"is_logoff", "black_time"}).AddRow(1, 0),
		sqlmock.NewRows([]string{"is_logoff", "black_time"}).AddRow(0, 123),
	} {
		f.expectAccount().WillReturnRows(rows)
		check(raw, errorx.ERR_SESSION_REVOKED)
	}
	f.expectAccount().WillReturnError(errors.New("database unavailable"))
	check(raw, errorx.ERR_SERVER_INTERNAL)
	f.cache.SetError("ERR cache unavailable")
	f.activeAccount()
	check(raw, errorx.ERR_SERVER_INTERNAL)
	f.cache.SetError("")

	// 哈希匹配时，仍需核对会话身份和原始截止时间。
	saved, err := f.sessions.GetSession(t.Context(), 42, "web")
	if err != nil {
		t.Fatal(err)
	}
	otherSession, otherDeadline := *saved, *saved
	otherSession.SessionId = "different-session"
	otherDeadline.RefreshExpireAt++
	for _, session := range []authdao.Session{otherSession, otherDeadline} {
		if err := f.sessions.SaveSession(t.Context(), 42, "web", session); err != nil {
			t.Fatal(err)
		}
		f.activeAccount()
		check(raw, errorx.ERR_SESSION_REVOKED)
	}

	// 同平台重新登录后，旧会话不能覆盖新会话。退出后也不能重建会话。
	if _, err := f.logic.svcCtx.AuthSvc.CreateSession(t.Context(), 42, "web"); err != nil {
		t.Fatal(err)
	}
	f.activeAccount()
	check(raw, errorx.ERR_SESSION_REVOKED)
	f.cache.Del(f.key)
	f.activeAccount()
	check(raw, errorx.ERR_SESSION_REVOKED)
}
