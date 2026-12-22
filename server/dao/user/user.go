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
