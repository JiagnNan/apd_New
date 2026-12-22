package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/server/dao/user"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

func (d *AuthDao) GetPasswordByUserId(ctx context.Context, userId int64) (*model.UserPassword, error) {
	var v model.UserPassword
	err := d.DB(ctx).Where("user_id = ?", userId).First(&v).Error
	return &v, err
}

func (d *AuthDao) CreatePassword(ctx context.Context, password model.UserPassword) error {
	return d.DB(ctx).Create(&password).Error
}

func (d *AuthDao) UpdatePassword(ctx context.Context, userId int64, oldHash, newHash string) (bool, error) {
	result := d.DB(ctx).
		Model(&model.UserPassword{}).
		Where("user_id = ?", userId).
		Where("password_hash = ?", oldHash).
		Where("deleted = 0").
		Update("password_hash", newHash)

	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}
func (d *AuthDao) RestorePassword(ctx context.Context, userId int64, passwordHash string) (bool, error) {
	result := d.DB(ctx).
		Model(&model.UserPassword{}).
		Where("user_id = ?", userId).
		Where("deleted = 1").
		Updates(map[string]any{
			"password_hash": passwordHash,
			"deleted":       0,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (d *AuthDao) SetPasswordWithToken(ctx context.Context, passwordInfo *model.UserPassword, tokenInfo *model.VerifyTokenUsed, number string) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		authDao := NewAuthDao(tx)
		userDao := user.NewUserDao(tx)
		userId := passwordInfo.UserID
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

		phoneMatch := uInfo.Phone != nil && *uInfo.Phone == number
		emailMatch := uInfo.Email != nil && *uInfo.Email == number

		if number == "" || (!phoneMatch && !emailMatch) {
			return errorx.ERR_CONTACT_CHANGED
		}

		password, err := authDao.GetPasswordByUserId(ctx, userId)
		notFound := dbx.IsNotFound(err)
		if err != nil && !notFound {
			return err
		}
		if !notFound {
			switch password.Deleted {
			case 0:
				return errorx.ERR_PASSWORD_ALREADY_SET
			case 1:
				// 已删除，允许恢复密码
			default:
				return errorx.ERR_SERVER_INTERNAL
			}
		}

		ok, err := authDao.ConsumeVerifyToken(ctx, tokenInfo)
		if err != nil {
			return err
		}
		if !ok {
			return errorx.ERR_CONTACT_VERIFY_INVALID
		}
		if notFound {
			err := authDao.CreatePassword(ctx, *passwordInfo)
			if dbx.IsDuplicate(err) {
				return errorx.ERR_PASSWORD_ALREADY_SET
			}
			if err != nil {
				return err
			}
		}
		if password != nil && password.Deleted == 1 {
			ok, err := authDao.RestorePassword(ctx, userId, passwordInfo.PasswordHash)
			if err != nil {
				return err
			}
			if !ok {
				return errorx.ERR_SERVER_INTERNAL
			}

		}
		return nil
	})
}
