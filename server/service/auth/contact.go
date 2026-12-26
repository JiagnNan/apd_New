package auth

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	phone "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	model "github.com/JiagnNan/apd_New/server/model/auth"
)

// SetBindContact 根据当前绑定状态决定旧凭证用途，由 DAO 在同一事务中消费两份凭据。
func (s *AuthSvc) SetBindContact(ctx context.Context, verifyToken, number, code string) error {
	uid := mdata.FromContext(ctx).UserId
	if uid <= 0 {
		return errorx.ERR_AUTH_KEY_INVALID
	}
	if verifyToken == "" || number == "" || code == "" {
		return errorx.ERR_PARAM_INVALID
	}
	u, err := s.userDao.GetUserById(ctx, uid)
	if dbx.IsNotFound(err) {
		return errorx.ERR_USER_NOT_EXISTED
	}
	if err != nil || u == nil {
		return errorx.ERR_SERVER_INTERNAL
	}
	if u.IsLogoff != 0 {
		return errorx.ERR_ACCOUNT_LOGOFF
	}
	if u.BlackTime != 0 {
		return errorx.ERR_ACCOUNT_BANNED
	}

	purpose, target := model.CodeTypeBindEmail, model.CodeTypeBindNewEmail
	current, verified := u.Email, u.Phone
	countryCode := ""
	if strings.Contains(number, "@") {
		addr, err := mail.ParseAddress(number)
		if err != nil || addr.Address != number {
			return errorx.ERR_PARAM_INVALID
		}
		if current != nil && *current != "" {
			purpose, verified = model.CodeTypeChangeEmail, current
		}
	} else {
		country, normalized, err := phone.ParsePhone(number)
		if err != nil {
			return errorx.ERR_PHONE_NUMBER_INVALID
		}
		number, countryCode = normalized, country.CountryCode
		purpose, target = model.CodeTypeBindPhone, model.CodeTypeBindNewPhone
		current, verified = u.Phone, u.Email
		if current != nil && *current != "" {
			purpose, verified = model.CodeTypeChangePhone, current
		}
	}

	info, hash, err := s.ValidateVerifyToken(ctx, uid, verifyToken, purpose)
	if err != nil {
		return err
	}
	if verified == nil || info.Number == "" || *verified != info.Number {
		return errorx.ERR_CONTACT_CHANGED
	}
	if current != nil && strings.EqualFold(*current, number) {
		return errorx.ERR_CONTACT_UNCHANGED
	}
	newCode, err := s.CheckPhoneCode(ctx, number, code, target)
	if err != nil {
		return err
	}
	// 未注册的目标在发码时 UserID 为 0。占用状态以当前用户表为准。
	owner, err := s.userDao.GetUserIdByPhoneOrEmail(ctx, number)
	if err == nil {
		if owner == nil {
			return errorx.ERR_SERVER_INTERNAL
		}
		if owner.Id == uid {
			return errorx.ERR_CONTACT_UNCHANGED
		}
		return errorx.ERR_CONTACT_ALREADY_BOUND
	}
	if !dbx.IsNotFound(err) {
		return errorx.ERR_SERVER_INTERNAL
	}
	if newCode.UserID != 0 && newCode.UserID != uid {
		return errorx.ERR_VERIFY_CODE_OWNER
	}
	used := &model.VerifyTokenUsed{UserID: uid, TokenHash: hash, CodeType: purpose, UsedAt: time.Now().Unix(), ExpiresAt: info.ExpiresAt}
	if err := s.authDao.SetBindContact(ctx, uid, used, newCode, info.Number, countryCode); err != nil {
		return err
	}
	if err := s.sessionDao.DeleteVerifyToken(ctx, hash); err != nil {
		log.Errorx(ctx, "绑定成功后清理验证凭证失败，userId=%d", uid)
	}
	return nil
}
