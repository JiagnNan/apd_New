package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	usermodel "github.com/JiagnNan/apd_New/server/model/user"
	"golang.org/x/net/context"
	"gorm.io/gorm"
	"time"
)

type AuthDao struct {
	db *gorm.DB
}

// NewAuthDao 创建认证 DAO。
func NewAuthDao(db *gorm.DB) *AuthDao {
	return &AuthDao{db: db}
}

// DB 将请求上下文绑定到 GORM。
func (d *AuthDao) DB(ctx context.Context) *gorm.DB {
	return d.db.WithContext(ctx)
}

// GetAuthCode 按手机号或邮箱及验证码用途查询记录。
func (d *AuthDao) GetAuthCode(ctx context.Context, phoneNumber string, codeType model.CodeType) (*model.AuthCode, error) {
	var v model.AuthCode
	err := d.DB(ctx).
		Where("number = ?", phoneNumber).
		Where("code_type = ?", codeType).
		Take(&v).Error
	return &v, err
}

// SaveAuthCode 新增或更新验证码记录。
func (d *AuthDao) SaveAuthCode(ctx context.Context, authCode *model.AuthCode) error {
	return d.DB(ctx).Save(authCode).Error
}

// DeleteAuthCode 将指定账号和用途下的验证码标记为已删除。
func (d *AuthDao) DeleteAuthCode(ctx context.Context, phoneNumber string, codeType model.CodeType) error {
	err := d.DB(ctx).Table("auth_code").
		Where("number = ? and deleted = 0", phoneNumber).
		Where("code_type = ?", codeType).
		Update("deleted", 1).Error
	return err
}

// ConsumeAuthCode 将仍有效的验证码原子地标为已用，仅首次使用成功。
func (d *AuthDao) ConsumeAuthCode(ctx context.Context, code *model.AuthCode) (bool, error) {
	result := d.DB(ctx).Model(&model.AuthCode{}).
		Where("id = ? AND code = ? AND expires_time = ?",
			code.ID, code.Code, code.ExpiresTime).
		Where("deleted = ? AND expires_time > ?", 0, time.Now().Unix()).
		Update("deleted", 1)

	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

// Login 写入一条登录、注册或退出记录。
func (d *AuthDao) Login(ctx context.Context, authLogin *model.AuthLogin) error {
	return d.DB(ctx).Create(&authLogin).Error
}

// IsAccountActive 刷新时重新检查账号，避免为已注销或封禁的用户签发凭证。
func (d *AuthDao) IsAccountActive(ctx context.Context, userID int64) (bool, error) {
	var user usermodel.UserInfo
	result := d.DB(ctx).Select("is_logoff", "black_time").Where("id = ?", userID).Find(&user)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1 && user.IsLogoff == 0 && user.BlackTime == 0, nil
}

// ConsumeVerifyToken 在调用方的业务事务中写入消费记录，通过唯一索引防止重复消费。
func (d *AuthDao) ConsumeVerifyToken(ctx context.Context, info *model.VerifyTokenUsed) (bool, error) {
	if info == nil {
		return false, nil
	}
	if info.TokenHash == "" {
		return false, nil
	}
	now := time.Now().Unix()

	if info.ExpiresAt <= now {
		return false, nil
	}
	err := d.DB(ctx).Create(info).Error
	if err != nil {
		if dbx.IsDuplicate(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
