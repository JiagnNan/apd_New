package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JiagnNan/apd_New/commonlib/errorx"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"github.com/JiagnNan/apd_New/server/model/user"
	"gorm.io/gorm"
)

type verifyRepo struct {
	AuthCodeRepository
	UserRepository
	info *user.UserInfo
	err  error
}

func (r verifyRepo) GetUserById(context.Context, int64) (*user.UserInfo, error) {
	return r.info, r.err
}

func (r verifyRepo) GetAuthCode(context.Context, string, model.CodeType) (*model.AuthCode, error) {
	return &model.AuthCode{UserID: 2, Code: "01234", ExpiresTime: time.Now().Unix() + 60}, nil
}

// TestVerifyTokenErrors 检查签发前的分支，以及业务码经过 gRPC 后能否还原。
func TestVerifyTokenErrors(t *testing.T) {
	email := "a@example.com"
	other := "b@example.com"
	for _, tc := range []struct {
		name    string
		purpose model.CodeType
		info    *user.UserInfo
		err     error
		want    *errorx.RpcError
	}{
		{"用途不支持", model.CodeTypeLogin, nil, nil, errorx.ERR_VERIFY_PURPOSE_INVALID},
		{"换绑手机传入邮箱", model.CodeTypeChangePhone, nil, nil, errorx.ERR_VERIFY_CONTACT_TYPE},
		{"用户不存在", model.CodeTypeSetPassword, nil, gorm.ErrRecordNotFound, errorx.ERR_USER_NOT_EXISTED},
		{"查询失败", model.CodeTypeSetPassword, nil, errors.New("db unavailable"), errorx.ERR_SERVER_INTERNAL},
		{"已注销", model.CodeTypeChangeEmail, &user.UserInfo{IsLogoff: 1}, nil, errorx.ERR_ACCOUNT_LOGOFF},
		{"已封禁", model.CodeTypeChangeEmail, &user.UserInfo{BlackTime: 1}, nil, errorx.ERR_ACCOUNT_BANNED},
		{"未绑定", model.CodeTypeChangeEmail, &user.UserInfo{}, nil, errorx.ERR_CURRENT_CONTACT_NOT_BOUND},
		{"邮箱不匹配", model.CodeTypeChangeEmail, &user.UserInfo{Email: &other}, nil, errorx.ERR_VERIFY_CONTACT_MISMATCH},
		{"验证码归属错误", model.CodeTypeChangeEmail, &user.UserInfo{Email: &email}, nil, errorx.ERR_VERIFY_CODE_OWNER},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := verifyRepo{info: tc.info, err: tc.err}
			s := NewAuthSvc(repo, repo, nil, nil, nil)
			token, expires, err := s.VerifyToken(context.Background(), 1, email, "01234", tc.purpose)
			if token != "" || expires != 0 || err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			got, ok := errorx.FromError(errorx.ToGRPC(err))
			if !ok || got.ErrorCode != tc.want.ErrorCode || errorx.Msg(got.ErrorCode) != tc.want.MessageKey {
				t.Fatalf("错误码或文案未还原: %v", got)
			}
		})
	}
}
