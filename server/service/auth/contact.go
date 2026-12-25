package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"golang.org/x/net/context"
	"strings"
)

func (s *AuthSvc) SetBindContact(ctx context.Context, verifyToken, number, code string) error {
	md := mdata.FromContext(ctx)
	if md.UserId <= 0 {
		return errorx.ERR_AUTH_KEY_INVALID
	}
	uInfo, err := s.userDao.GetUserById(ctx, md.UserId)
	if dbx.IsNotFound(err) {
		return errorx.ERR_USER_NOT_EXISTED
	}
	if err != nil {
		return err
	}
	var codeType model.CodeType

	if !strings.Contains(number, "@") {
		if uInfo.Phone == nil || *uInfo.Phone == "" {
			codeType = model.CodeTypeBindPhone
		} else {
			codeType = model.CodeTypeChangePhone
		}
	} else {
		if uInfo.Email == nil || *uInfo.Email == "" {
			codeType = model.CodeTypeBindEmail
		} else {
			codeType = model.CodeTypeChangeEmail
		}
	}

	return nil
}
