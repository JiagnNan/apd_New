package user

import (
	model "github.com/JiagnNan/apd_New/server/model/user"
	"golang.org/x/net/context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

type UserDao struct {
	db *gorm.DB
}

// NewAuthDao 创建认证 DAO。
func NewUserDao(db *gorm.DB) *UserDao {
	return &UserDao{db: db}
}

// DB 将请求上下文绑定到 GORM。
func (d *UserDao) DB(ctx context.Context) *gorm.DB {
	return d.db.WithContext(ctx)
}

// GetUserIdByPhoneOrEmail 按手机号或邮箱查询用户信息。
func (d *UserDao) GetUserIdByPhoneOrEmail(ctx context.Context, phoneNumber string) (*model.UserInfo, error) {
	var v model.UserInfo
	query := d.DB(ctx)
	if strings.Contains(phoneNumber, "@") {
		query = query.Where("email = ?", phoneNumber)
	} else {
		query = query.Where("phone = ?", phoneNumber)
	}
	err := query.First(&v).Error

	return &v, err
}
func (d *UserDao) GetUserById(ctx context.Context, id int64) (*model.UserInfo, error) {
	var v model.UserInfo
	err := d.DB(ctx).Where("id = ?", id).Take(&v).Error
	return &v, err
}
func (d *UserDao) GetUserByIdForUpdate(ctx context.Context, id int64) (*model.UserInfo, error) {
	var v model.UserInfo
	err := d.DB(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&v).Error
	return &v, err
}

// CreateUserInfo 向用户表写入一条新记录。
func (d *UserDao) CreateUserInfo(ctx context.Context, v *model.UserInfo) error {
	return d.DB(ctx).Create(&v).Error
}

// UpdateUserNickName 按用户 ID 修改昵称。
func (d *UserDao) UpdateUserNickName(ctx context.Context, userId int64, nickname string) error {
	return d.DB(ctx).
		Table("user_info").
		Where("id = ?", userId).
		Update("nickname", nickname).Error
}

// InsertRegisterInfo 保存注册时使用的手机号或邮箱。
func (d *UserDao) InsertRegisterInfo(ctx context.Context, v *model.RegisterInfo) error {
	return d.DB(ctx).Create(&v).Error
}

// CreateRegistration 在同一事务中写入用户信息和注册记录。
func (d *UserDao) CreateRegistration(ctx context.Context, userInfo *model.UserInfo, registerInfo *model.RegisterInfo) error {
	return d.DB(ctx).Transaction(func(tx *gorm.DB) error {
		txDao := NewUserDao(tx)

		if err := txDao.CreateUserInfo(ctx, userInfo); err != nil {
			return err
		}

		return txDao.InsertRegisterInfo(ctx, registerInfo)
	})
}

// GetMaxUserCode 查询已分配的最大用户号码，用户表为空时返回 0。
func (d *UserDao) GetMaxUserCode(ctx context.Context) (int64, error) {
	var maxUserCode int64
	err := d.DB(ctx).Table("user_info").Select("COALESCE(MAX(code),0)").Row().Scan(&maxUserCode)
	return maxUserCode, err
}

func (d *UserDao) UpdatePhone(ctx context.Context, userId int64, phone, countryCode string) (bool, error) {
	result := d.DB(ctx).Model(&model.UserInfo{}).Where("id = ? AND is_logoff = 0", userId).
		Updates(map[string]interface{}{"phone": phone, "country_code": countryCode})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}
func (d *UserDao) UpdateEmail(ctx context.Context, userId int64, email string) (bool, error) {
	result := d.DB(ctx).Model(&model.UserInfo{}).Where("id = ? AND is_logoff = 0", userId).Update("email", email)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (d *UserDao) SoftDeleteRegisterInfo(ctx context.Context, number string, isPhone bool) error {
	var err error
	if isPhone {
		err = d.DB(ctx).Model(&model.RegisterInfo{}).Where("phone = ? and status = 0", number).
			Update("status", 2).Error
	} else {
		err = d.DB(ctx).Model(&model.RegisterInfo{}).Where("email = ? and status = 0", number).
			Update("status", 2).Error
	}
	return err
}

// 获取用户注册信息
func (d *UserDao) GetRegisterInfoByPhoneOrEmail(ctx context.Context, phoneNumber string, isPhone bool) (*model.RegisterInfo, error) {
	var v model.RegisterInfo
	b := d.DB(ctx)
	if isPhone {
		b = b.Where("phone = ?", phoneNumber)
	} else {
		b = b.Where("email = ?", phoneNumber)
	}
	err := b.Take(&v).Error

	return &v, err
}
