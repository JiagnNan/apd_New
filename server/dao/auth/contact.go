package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/server/dao/user"
	auth "github.com/JiagnNan/apd_New/server/model/auth"
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

func (d *AuthDao) SetBindContact(ctx context.Context, userId int64, tokenInfo *auth.VerifyTokenUsed, authCode *auth.AuthCode, verifiedNumber, countryCode string) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		authDao := NewAuthDao(tx)
		userDao := user.NewUserDao(tx)
		if tokenInfo == nil || authCode == nil {
			return errorx.ERR_BAD_REQUEST
		}
		if verifiedNumber == "" {
			return errorx.ERR_BAD_REQUEST
		}

		if tokenInfo.UserID != userId {
			return errorx.ERR_CONTACT_VERIFY_INVALID
		}

		uInfo, err := userDao.GetUserByIdForUpdate(ctx, userId)

		if dbx.IsNotFound(err) {
			return errorx.ERR_USER_NOT_EXISTED
		}
		if err != nil {
			return err
		}

		if uInfo.IsLogoff == 1 {
			return errorx.ERR_ACCOUNT_LOGOFF
		}
		if uInfo.BlackTime > 0 {
			return errorx.ERR_ACCOUNT_BANNED
		}
		switch tokenInfo.CodeType {
		case auth.CodeTypeChangePhone: //换绑手机号
			if uInfo.Phone == nil || *uInfo.Phone != verifiedNumber {
				return errorx.ERR_CONTACT_CHANGED
			}
			if authCode.Number == verifiedNumber {
				return errorx.ERR_CONTACT_UNCHANGED
			}

			// 判断新验证码用途
			if auth.CodeType(authCode.CodeType) != auth.CodeTypeBindNewPhone {
				return errorx.ERR_VERIFY_PURPOSE_INVALID
			}
		case auth.CodeTypeChangeEmail: //换绑邮箱
			if uInfo.Email == nil || *uInfo.Email != verifiedNumber {
				return errorx.ERR_CONTACT_CHANGED
			}
			if authCode.Number == verifiedNumber {
				return errorx.ERR_CONTACT_UNCHANGED
			}

			// 判断新验证码用途
			if auth.CodeType(authCode.CodeType) != auth.CodeTypeBindNewEmail {
				return errorx.ERR_VERIFY_PURPOSE_INVALID
			}
		case auth.CodeTypeBindPhone: //首次绑定手机号
			// 判断是否已经绑定手机号
			if uInfo.Phone != nil && *uInfo.Phone != "" {
				return errorx.ERR_CONTACT_CHANGED
			}

			// 核对之前验证的邮箱
			if uInfo.Email == nil || *uInfo.Email != verifiedNumber {
				return errorx.ERR_CONTACT_CHANGED
			}

			// 判断新验证码用途
			if auth.CodeType(authCode.CodeType) != auth.CodeTypeBindNewPhone {
				return errorx.ERR_VERIFY_PURPOSE_INVALID
			}
		case auth.CodeTypeBindEmail: //首次绑定邮箱
			// 判断是否已经绑定email
			if uInfo.Email != nil && *uInfo.Email != "" {
				return errorx.ERR_CONTACT_CHANGED
			}

			// 核对之前验证的phone
			if uInfo.Phone == nil || *uInfo.Phone != verifiedNumber {
				return errorx.ERR_CONTACT_CHANGED
			}

			// 判断新验证码用途
			if auth.CodeType(authCode.CodeType) != auth.CodeTypeBindNewEmail {
				return errorx.ERR_VERIFY_PURPOSE_INVALID
			}
		default:
			return errorx.ERR_VERIFY_PURPOSE_INVALID
		}

		token, err := authDao.ConsumeVerifyToken(ctx, tokenInfo)
		if err != nil {
			return err
		}
		if !token {
			return errorx.ERR_CONTACT_VERIFY_INVALID
		}
		ok, err := authDao.ConsumeAuthCode(ctx, authCode)
		if err != nil {
			return err
		}
		if !ok {
			return errorx.ERR_PHONE_CODE_INVALID
		}
		if auth.CodeType(authCode.CodeType) == auth.CodeTypeBindNewPhone {
			ok, err := userDao.UpdatePhone(ctx, userId, authCode.Number, countryCode)
			if dbx.IsDuplicate(err) {
				return errorx.ERR_CONTACT_ALREADY_BOUND
			}
			if err != nil {
				return err
			}
			if !ok {
				return errorx.ERR_CONTACT_CHANGED
			}
		} else if auth.CodeType(authCode.CodeType) == auth.CodeTypeBindNewEmail {
			ok, err := userDao.UpdateEmail(ctx, userId, authCode.Number)
			if dbx.IsDuplicate(err) {
				return errorx.ERR_CONTACT_ALREADY_BOUND
			}
			if err != nil {
				return err
			}
			if !ok {
				return errorx.ERR_CONTACT_CHANGED
			}
		}
		switch tokenInfo.CodeType {
		case auth.CodeTypeChangePhone:
			err := userDao.SoftDeleteRegisterInfo(ctx, verifiedNumber, true)
			if err != nil {
				return err
			}
		case auth.CodeTypeChangeEmail:
			err := userDao.SoftDeleteRegisterInfo(ctx, verifiedNumber, false)
			if err != nil {
				return err
			}
		}

		return nil
	})
}
