package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type fakeAuth struct {
	authpb.AuthClient
	calls  int
	header string
	resp   *authpb.CheckAccessTokenResp
}

func (f *fakeAuth) CheckAccessToken(ctx context.Context, _ *authpb.CheckAccessTokenReq, _ ...grpc.CallOption) (*authpb.CheckAccessTokenResp, error) {
	f.calls++
	out, _ := metadata.FromOutgoingContext(ctx)
	if values := out.Get("authorization"); len(values) == 1 {
		f.header = values[0]
	}
	return f.resp, nil
}

func TestAuthMiddleware(t *testing.T) {
	client := &fakeAuth{resp: &authpb.CheckAccessTokenResp{}}
	passed := false
	handle := NewAuthMiddleware(client).Handle(func(w http.ResponseWriter, r *http.Request) {
		passed = true
		md := mdata.FromContext(r.Context())
		if md.UserId != 42 || md.SessionId != "sid" || md.Platform != "web" || md.DeviceModel != "pc" {
			t.Errorf("下游身份或设备信息错误")
		}
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r = r.WithContext(mdata.ToContext(r.Context(), &mdata.Mdata{DeviceModel: "pc"}))
	for _, headers := range [][]string{nil, {" "}, {"Bearer"}, {"Basic abc"}, {"Bearer a", "Bearer b"}} {
		r.Header["Authorization"] = headers
		w := httptest.NewRecorder()
		handle(w, r)
		if passed || client.calls != 0 || w.Code < 400 {
			t.Fatalf("未拦截非法请求头 %v", headers)
		}
	}
	r.Header.Set("Authorization", "bearer abc")
	w := httptest.NewRecorder()
	handle(w, r)
	if passed || w.Code < 400 || client.calls != 1 {
		t.Fatal("空鉴权结果应被拒绝")
	}
	client.resp = &authpb.CheckAccessTokenResp{UserId: 42, Platform: "web", SessionId: "sid"}
	handle(httptest.NewRecorder(), r)
	if !passed || client.header != "Bearer abc" || mdata.GetUserId(r.Context()) != 0 {
		t.Fatal("凭证转发、放行或原上下文隔离失败")
	}
}
