package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/jwt"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	utils "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	"github.com/JiagnNan/apd_New/server/dao/auth"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"github.com/JiagnNan/apd_New/server/service/phone"
	"golang.org/x/net/context"
	"time"
)

type AuthSvc struct {
	userDao    AuthCodeRepository
	sessionDao *auth.SessionDao
	phoneSvc   phone.PhoneSvc
	jManager   *jwt.Manager
}

// NewAuthSvc 创建负责验证码、登录记录和会话管理的认证服务。
func NewAuthSvc(userDao AuthCodeRepository, sessionDao *auth.SessionDao, jManager *jwt.Manager) *AuthSvc {
	return &AuthSvc{userDao: userDao, sessionDao: sessionDao, jManager: jManager}

}

// CheckPhoneCode 校验手机号或邮箱的验证码，成功后返回待使用的记录。
func (s *AuthSvc) CheckPhoneCode(ctx context.Context, phoneNumber, phoneCode string, codeType model.CodeType) (*model.AuthCode, error) {
	number, _, err := utils.NormalizeAccount(phoneNumber)
	if err != nil {
		return nil, err
	}

	code, err := s.GetAuthCode(ctx, number, codeType)
	if err != nil {
		log.Warnx(ctx, "GetAuthCode err:%v", err)
		return nil, errorx.ERR_PHONE_CODE_INVALID
	}
	if code.ExpiresTime <= time.Now().Unix() || code.Deleted == 1 {
		return nil, errorx.ERR_PHONE_CODE_INVALID
	}
	if code.Code != phoneCode {
		return nil, errorx.ERR_PHONE_CODE_INVALID
	}

	return code, nil
}

// GetAuthCode 校验验证码用途后查询对应账号的验证码记录。
func (s *AuthSvc) GetAuthCode(ctx context.Context, phoneNumber string, codeType model.CodeType) (*model.AuthCode, error) {
	if !codeType.Valid() {
		return nil, errorx.ERR_PARAM_INVALID
	}
	code, err := s.userDao.GetAuthCode(ctx, phoneNumber, codeType)
	if err != nil {
		return nil, err
	}
	return code, nil
}

// SaveAuthCode 保存账号的验证码及其用途和有效期。
func (s *AuthSvc) SaveAuthCode(ctx context.Context, v *model.AuthCode) error {
	return s.userDao.SaveAuthCode(ctx, v)
}

// DeletedAuthCode 使指定账号和用途下的验证码失效。
func (s *AuthSvc) DeletedAuthCode(ctx context.Context, phoneNumber string, codeType model.CodeType) error {
	err := s.userDao.DeleteAuthCode(ctx, phoneNumber, codeType)
	if err != nil {
		return errorx.ERR_DELETED_PHONE_CODE_FAILED
	}
	return nil
}

// ConsumeAuthCode 将验证码标为已用，重复使用或已过期时返回错误。
func (s *AuthSvc) ConsumeAuthCode(ctx context.Context, code *model.AuthCode) error {
	if ok := s.userDao.ConsumeAuthCode(ctx, code); ok {
		return nil
	}
	return errorx.ERR_PHONE_CODE_INVALID
}

// Login 结合请求中的设备、平台和 IP 信息记录账号操作。
func (s *AuthSvc) Login(ctx context.Context, userId int64, actionType phone.ActionType, loginType model.LoginType, countryCode string) error {
	var v *model.AuthLogin

	md := mdata.FromContext(ctx)
	if countryCode == "" {
		countryCode = "0"
	}

	v = &model.AuthLogin{
		UserId:        userId,
		Ip:            md.ClientIp,
		DeviceId:      md.DeviceId,
		DeviceModel:   md.DeviceModel,
		SystemVersion: md.SystemVersion,
		AppVersion:    md.AppVersion,
		Platform:      md.Platform,
		Language:      "en",
		LoginType:     uint8(loginType),
		ActionType:    actionType,
		ActionTime:    time.Now().Unix(),
		CountryCode:   countryCode,
		Deleted:       0,
	}
	err := s.userDao.Login(ctx, v)
	if err != nil {
		return errorx.ERR_CREATE_LOGIN_ERROR
	}
	return nil
}
