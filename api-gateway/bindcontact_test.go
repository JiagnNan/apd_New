//go:build bindintegration

package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	handler "github.com/JiagnNan/apd_New/api-gateway/internal/handler/auth"
	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"github.com/JiagnNan/apd_New/server/model/user"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/testkit"
	"github.com/JiagnNan/apd_New/server/service/auth"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"gorm.io/gorm"
)

type contactStore struct {
	auth.UserRepository
	auth.AuthCodeRepository
	auth.SessionRepository
	u                        user.UserInfo
	old, next, country, hash string
	purpose, target          model.CodeType
	info                     *model.VerifyTokenInfo
	occupied                 bool
	writes                   int
}

func (s *contactStore) GetUserById(context.Context, int64) (*user.UserInfo, error) { return &s.u, nil }
func (s *contactStore) GetUserIdByPhoneOrEmail(context.Context, string) (*user.UserInfo, error) {
	if s.occupied {
		return &user.UserInfo{Id: 77}, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (s *contactStore) GetAuthCode(_ context.Context, n string, p model.CodeType) (*model.AuthCode, error) {
	c := &model.AuthCode{Number: n, CodeType: uint8(p), ExpiresTime: time.Now().Unix() + 60}
	switch {
	case p == s.purpose && n == s.old:
		c.Code = "01234"
		c.UserID = 42
	case p == s.target && n == s.next:
		c.Code = "05678"
	default:
		return nil, gorm.ErrRecordNotFound
	}
	return c, nil
}
func (*contactStore) ConsumeAuthCode(context.Context, *model.AuthCode) (bool, error) {
	return true, nil
}
func (s *contactStore) SaveVerifyToken(_ context.Context, h string, v *model.VerifyTokenInfo) error {
	s.info = v
	s.hash = h
	return nil
}
func (s *contactStore) GetVerifyToken(_ context.Context, h string) (*model.VerifyTokenInfo, error) {
	if s.info == nil || h != s.hash {
		return nil, redis.Nil
	}
	v := *s.info
	return &v, nil
}
func (s *contactStore) DeleteVerifyToken(_ context.Context, h string) error {
	if h == s.hash {
		s.info = nil
	}
	return nil
}
func (s *contactStore) SetBindContact(_ context.Context, id int64, v *model.VerifyTokenUsed, c *model.AuthCode, old, country string) error {
	if id != 42 || v.UserID != id || v.TokenHash != s.hash || v.CodeType != s.purpose || old != s.old || country != s.country || c.Number != s.next || model.CodeType(c.CodeType) != s.target {
		return errorx.ERR_BAD_REQUEST
	}
	s.writes++
	return nil
}

func TestBindContactIntegration(t *testing.T) {
	configureResponses()
	t.Cleanup(func() { httpx.SetOkHandler(nil); httpx.SetErrorHandlerCtx(nil) })
	phone, email := "84912113260", "old@example.com"
	for _, tc := range []struct {
		name                      string
		phone, email              *string
		old, input, next, country string
		purpose, target           model.CodeType
	}{
		{"bindPhone", nil, &email, email, "+84 0912-113-261", "84912113261", "84", 8, 10},
		{"changePhone", &phone, &email, phone, "84912113261", "84912113261", "84", 3, 10},
		{"bindEmail", &phone, nil, phone, "new@example.com", "new@example.com", "", 9, 11},
		{"changeEmail", &phone, &email, email, "new@example.com", "new@example.com", "", 4, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &contactStore{u: user.UserInfo{Id: 42, Phone: tc.phone, Email: tc.email}, old: tc.old, next: tc.next, country: tc.country, purpose: tc.purpose, target: tc.target}
			lis := bufconn.Listen(1 << 20)
			srv := grpc.NewServer(grpc.UnaryInterceptor(errorx.UnaryServerInterceptor))
			authpb.RegisterAuthServer(srv, testkit.NewAuthServer(auth.NewAuthSvc(s, s, nil, s, nil)))
			go srv.Serve(lis)
			defer srv.Stop()
			conn, err := grpc.NewClient("passthrough:///bind", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			sc := &svc.ServiceContext{Auth: authpb.NewAuthClient(conn)}
			post := func(path string, h http.HandlerFunc, body map[string]any, want int32) string {
				t.Helper()
				b, _ := json.Marshal(body)
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				r := httptest.NewRequest("POST", "/api/v1/auth/"+path, strings.NewReader(string(b))).WithContext(mdata.ToContext(ctx, &mdata.Mdata{UserId: 42}))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				h(w, r)
				var out struct {
					Code int32
					Data struct{ VerifyToken string }
				}
				if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Code != want {
					t.Fatalf("%s: HTTP %d code=%d want=%d err=%v", path, w.Code, out.Code, want, err)
				}
				return out.Data.VerifyToken
			}
			token := post("verifyToken", handler.VerifyTokenHandler(sc), map[string]any{"number": tc.old, "code": "01234", "codeType": tc.purpose}, 200)
			if token == "" {
				t.Fatal("missing token")
			}
			bind := func(code string, want int32) {
				t.Helper()
				post("bindContact", handler.BindContactHandler(sc), map[string]any{"number": tc.input, "code": code, "verifyToken": token}, want)
			}
			s.info.UserId = 77
			bind("05678", 100018)
			s.info.UserId = 42
			s.info.CodeType = model.CodeTypeSetPassword
			bind("05678", 100018)
			s.info.CodeType = tc.purpose
			bind("00000", 100012)
			s.occupied = true
			bind("05678", 100016)
			s.occupied = false
			if s.writes != 0 || s.info == nil {
				t.Fatal("failed request consumed credentials")
			}
			bind("05678", 200)
			bind("05678", 100018)
			if s.writes != 1 || s.info != nil {
				t.Fatal("commit or token cleanup missing")
			}
		})
	}
}
