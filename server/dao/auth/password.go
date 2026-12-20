package auth

import (
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"golang.org/x/net/context"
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
	result := d.DB(ctx).Model(&model.UserPassword{}).Where("user_id = ?", userId).Where("password_hash = ?", oldHash).
		Where("deleted = 0").Update("password_hash", newHash)
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected == 1 {
		return true, nil
	}
	return false, nil
}
