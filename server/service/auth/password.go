package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	p "github.com/JiagnNan/apd_New/commonlib/utils/password"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"golang.org/x/net/context"
	"time"
)

func (s *AuthSvc) HashPassword(ctx context.Context, userId int64) (bool, error) {
	userPass, err := s.userPWDao.GetPasswordByUserId(ctx, userId)
	if err != nil {
		if dbx.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return userPass.Deleted == 0, nil
}

func (s *AuthSvc) SetPassword(ctx context.Context, userId int64, verifyToken string, password string, confirmPassword string) error {
	if password != confirmPassword {
		return errorx.ERR_PASSWORD_CONFIRM_MISMATCH
	}

	err := p.ValidatePassword(password)
	if err != nil {
		return errorx.ERR_PASSWORD_FORMAT_INVALID
	}
	info, tokenHash, err := s.ValidateVerifyToken(ctx, userId, verifyToken, model.CodeTypeSetPassword)
	if err != nil {
		return err
	}
	uInfo, err := s.userDao.GetUserById(ctx, userId)
	if dbx.IsNotFound(err) {
		return errorx.ERR_USER_NOT_EXISTED
	}
	if err != nil || uInfo == nil {
		return errorx.ERR_SERVER_INTERNAL
	}
	if uInfo.IsLogoff == 1 {
		return errorx.ERR_ACCOUNT_LOGOFF
	}
	if uInfo.BlackTime > 0 {
		return errorx.ERR_ACCOUNT_BANNED
	}

	phoneMatch := uInfo.Phone != nil && *uInfo.Phone == info.Number
	emailMatch := uInfo.Email != nil && *uInfo.Email == info.Number

	if info.Number == "" || (!phoneMatch && !emailMatch) {
		return errorx.ERR_CONTACT_CHANGED
	}

	passwordInfo, err := s.userPWDao.GetPasswordByUserId(ctx, userId)
	if err != nil && !dbx.IsNotFound(err) {
		return errorx.ERR_SERVER_INTERNAL
	}
	if err == nil && passwordInfo.Deleted == 0 {
		return errorx.ERR_PASSWORD_ALREADY_SET
	}

	hashPassword, err := p.HashPassword(password)
	if err != nil {
		return errorx.ERR_SERVER_INTERNAL
	}
	var uPassword *model.UserPassword
	uPassword = &model.UserPassword{
		UserID:       userId,
		PasswordHash: hashPassword,
		Deleted:      0,
	}

	var v *model.VerifyTokenUsed
	v = &model.VerifyTokenUsed{
		UserID:    userId,
		TokenHash: tokenHash,
		CodeType:  model.CodeTypeSetPassword,
		UsedAt:    time.Now().Unix(),
		ExpiresAt: info.ExpiresAt,
	}
	err = s.userPWDao.SetPasswordWithToken(ctx, uPassword, v, info.Number)
	if err != nil {
		return err
	}

	// 密码和凭证消费记录已提交，Redis 清理失败不影响设置结果。
	if err := s.sessionDao.DeleteVerifyToken(ctx, tokenHash); err != nil {
		log.Errorx(ctx, "设置密码成功后清理 Redis 验证凭证失败，userId=%d, err=%v", userId, err)
	}

	return nil
}
