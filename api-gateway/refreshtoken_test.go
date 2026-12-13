package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JiagnNan/apd_New/api-gateway/internal/handler/auth"
	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/api-gateway/internal/types"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc"
)

type refreshClient struct{ authpb.AuthClient }

// RefreshToken 根据测试令牌模拟认证服务的成功或失败响应。
func (refreshClient) RefreshToken(_ context.Context, req *authpb.RefreshTokenReq, _ ...grpc.CallOption) (*authpb.TokenResp, error) {
	switch req.RefreshToken {
	case "bad":
		return nil, errorx.ToGRPC(errorx.ERR_AUTH_KEY_INVALID)
	case "old":
		return nil, errorx.ToGRPC(errorx.ERR_SESSION_REVOKED)
	case "current":
		return &authpb.TokenResp{
			AccessToken: "a", RefreshToken: "r", AccessTokenExpireAt: 150, RefreshTokenExpireAt: 180, Jti: "id",
		}, nil
	default:
		return nil, errorx.ToGRPC(errorx.ERR_SERVER_INTERNAL)
	}
}

// TestRefreshTokenHTTP 验证刷新接口的状态码、响应内容和禁止缓存设置。
func TestRefreshTokenHTTP(t *testing.T) {
	configureResponses()
	t.Cleanup(func() {
		httpx.SetOkHandler(nil)
		httpx.SetErrorHandlerCtx(nil)
	})
	handler := requestLog(true)(auth.RefreshTokenHandler(&svc.ServiceContext{Auth: refreshClient{}}))
	for _, tc := range []struct {
		body   string
		status int
		code   int32
	}{
		{`{"refreshToken":"current"}`, http.StatusOK, errorx.OK},
		{`{"refreshToken":"old"}`, http.StatusUnauthorized, errorx.ERR_SESSION_REVOKED.ErrorCode},
		{`{"refreshToken":"bad"}`, http.StatusUnauthorized, errorx.ERR_AUTH_KEY_INVALID.ErrorCode},
		{`{"refreshToken":"offline"}`, http.StatusInternalServerError, errorx.ERR_SERVER_INTERNAL.ErrorCode},
		{`{"refreshToken":""}`, http.StatusBadRequest, errorx.ERR_PARAM_INVALID.ErrorCode},
		{`{}`, http.StatusBadRequest, errorx.ERR_PARAM_INVALID.ErrorCode},
		{`{"refreshToken":`, http.StatusBadRequest, errorx.ERR_PARAM_INVALID.ErrorCode},
	} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refreshToken", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler(w, r)
		var resp struct {
			Code int32
			Data *types.TokenResp
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || resp.Code != tc.code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("got HTTP %d / code %d, want %d / %d and no-store", w.Code, resp.Code, tc.status, tc.code)
		}
		if tc.status == http.StatusOK {
			want := types.TokenResp{AccessToken: "a", RefreshToken: "r", AccessTokenExpireAt: 150, RefreshTokenExpireAt: 180, Jti: "id"}
			if resp.Data == nil || *resp.Data != want {
				t.Fatal("incomplete token response")
			}
		} else if resp.Data != nil {
			t.Fatal("unexpected token response on error")
		}
	}
}
