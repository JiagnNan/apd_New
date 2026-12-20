package user

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	model "github.com/JiagnNan/apd_New/server/model/user"
	"github.com/JiagnNan/apd_New/server/service/base"
	"golang.org/x/net/context"
	"time"
)

type UserSvc struct {
	UserDao UserRepository
	BaseSvc *base.BaseSvc
}

// NewUserSvc 创建用户服务，接入用户存储和号码分配功能。
func NewUserSvc(userRepository UserRepository, baseSvc *base.BaseSvc) *UserSvc {
	return &UserSvc{
		UserDao: userRepository,
		BaseSvc: baseSvc,
	}
}

// GetUserIdByPhoneOrEmail 按手机号或邮箱查询用户，区分账号不存在和数据库异常。
func (svc *UserSvc) GetUserIdByPhoneOrEmail(ctx context.Context, phoneNumber string) (*model.UserInfo, error) {
	user, err := svc.UserDao.GetUserIdByPhoneOrEmail(ctx, phoneNumber)
	if err != nil {
		if dbx.IsNotFound(err) {
			return nil, errorx.ERR_USER_NOT_EXISTED
		}
		return nil, errorx.ERR_SERVER_INTERNAL
	}

	return user, nil
}

func (svc *UserSvc) GetUserById(ctx context.Context, userId int64) (*model.UserInfo, error) {
	user, err := svc.UserDao.GetUserById(ctx, userId)
	if err != nil {
		if dbx.IsNotFound(err) {
			return nil, errorx.ERR_USER_NOT_EXISTED
		}
		return nil, errorx.ERR_SERVER_INTERNAL
	}

	return user, nil
}

// CreateUserInfo 分配用户 ID、号码和默认昵称，保存用户及注册信息。
func (svc *UserSvc) CreateUserInfo(ctx context.Context, phoneNumber, countryCode string, isPhone bool) (*model.UserInfo, error) {
	//默认初始化字段
	//随机code,自增id
	id, err := svc.BaseSvc.NextUserId(ctx)
	if err != nil {
		return nil, errorx.ERR_SERVER_INTERNAL
	}
	code, err := svc.BaseSvc.UserCode(ctx)
	if err != nil {
		return nil, err
	}
	user := &model.UserInfo{
		Id:          id,
		Code:        code,
		Birthday:    time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC),
		CountryCode: countryCode,
	}
	registerInfo := &model.RegisterInfo{}
	if isPhone {
		registerInfo.Phone = &phoneNumber
		user.Phone = &phoneNumber
	} else {
		user.Email = &phoneNumber
		registerInfo.Email = &phoneNumber
	}
	user.Nickname = svc.BaseSvc.MakeRandomUsername(user.Id)
	if err := svc.UserDao.CreateRegistration(ctx, user, registerInfo); err != nil {
		return nil, err
	}
	return user, nil
}
