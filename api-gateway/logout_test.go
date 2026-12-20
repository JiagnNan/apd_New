package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JiagnNan/apd_New/api-gateway/internal/handler/auth"
	"github.com/JiagnNan/apd_New/api-gateway/internal/svc"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// TestLogoutInvalidBody 验证退出参数错误在调用 RPC 前返回统一的 400 响应。
func TestLogoutInvalidBody(t *testing.T) {
	configureResponses()
	t.Cleanup(func() {
		httpx.SetOkHandler(nil)
		httpx.SetErrorHandlerCtx(nil)
	})
	handler := auth.LogoutHandler(&svc.ServiceContext{})
	for _, body := range []string{`{}`, `{"isAll":"true"}`, `{"isAll":`} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler(w, r)
		var resp struct{ Code int32 }
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if w.Code != http.StatusBadRequest || resp.Code != errorx.ERR_PARAM_INVALID.ErrorCode {
			t.Errorf("body %q: got HTTP %d, code %d", body, w.Code, resp.Code)
		}
	}
}
