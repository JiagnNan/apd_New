package auth

import (
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/jwt"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	utils "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"github.com/JiagnNan/apd_New/server/service/phone"
	"golang.org/x/net/context"
	"time"
)

type AuthSvc struct {
	authDao    AuthCodeRepository
	userDao    UserRepository
	userPWDao  UserPasswordRepository
	sessionDao SessionRepository
	phoneSvc   phone.PhoneSvc
	jManager   *jwt.Manager
}

// NewAuthSvc 创建负责验证码、登录记录和会话管理的认证服务。
func NewAuthSvc(authDao AuthCodeRepository, userDao UserRepository, userPWDao UserPasswordRepository, sessionDao SessionRepository, jManager *jwt.Manager) *AuthSvc {
	return &AuthSvc{authDao: authDao, userDao: userDao, userPWDao: userPWDao, sessionDao: sessionDao, jManager: jManager}

}

// CheckPhoneCode 校验手机号或邮箱的验证码，成功后返回待使用的记录。
func (s *AuthSvc) CheckPhoneCode(ctx context.Context, phoneNumber, phoneCode string, codeType model.CodeType) (*model.AuthCode, error) {
	number, _, err := utils.NormalizeAccount(phoneNumber)
	if err != nil {
		return nil, err
	}

	code, err := s.GetAuthCode(ctx, number, codeType)
	if err != nil {
		if dbx.IsNotFound(err) {
			return nil, errorx.ERR_PHONE_CODE_INVALID
		}
		log.Warnx(ctx, "GetAuthCode err:%v", err)
		return nil, errorx.ERR_SERVER_INTERNAL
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
	code, err := s.authDao.GetAuthCode(ctx, phoneNumber, codeType)
	if err != nil {
		return nil, err
	}
	return code, nil
}

// SaveAuthCode 保存账号的验证码及其用途和有效期。
func (s *AuthSvc) SaveAuthCode(ctx context.Context, v *model.AuthCode) error {
	return s.authDao.SaveAuthCode(ctx, v)
}

// DeletedAuthCode 使指定账号和用途下的验证码失效。
func (s *AuthSvc) DeletedAuthCode(ctx context.Context, phoneNumber string, codeType model.CodeType) error {
	err := s.authDao.DeleteAuthCode(ctx, phoneNumber, codeType)
	if err != nil {
		return errorx.ERR_DELETED_PHONE_CODE_FAILED
	}
	return nil
}

// ConsumeAuthCode 将验证码标为已用，重复使用或已过期时返回错误。
func (s *AuthSvc) ConsumeAuthCode(ctx context.Context, code *model.AuthCode) error {
	ok, err := s.authDao.ConsumeAuthCode(ctx, code)
	if err != nil {
		return err
	}
	if !ok {
		return errorx.ERR_PHONE_CODE_INVALID
	}

	return nil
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
	err := s.authDao.Login(ctx, v)
	if err != nil {
		return errorx.ERR_CREATE_LOGIN_ERROR
	}
	return nil
}

func (s *AuthSvc) VerifyToken(ctx context.Context, userId int64, number, code string, codeType model.CodeType) (string, int64, error) {
	account, isPhone, err := utils.NormalizeAccount(number)
	if err != nil {
		return "", 0, err
	}
	switch codeType {
	case model.CodeTypeChangePhone, model.CodeTypeChangeEmail, model.CodeTypeBindPhone, model.CodeTypeBindEmail:
		needPhone := codeType == model.CodeTypeChangePhone ||
			codeType == model.CodeTypeBindEmail

		if needPhone != isPhone {
			return "", 0, errorx.ERR_VERIFY_CONTACT_TYPE
		}
	case model.CodeTypeSetPassword, model.CodeTypeChangePassword:
		// 密码操作允许通过已绑定的手机号或邮箱验证。
	default:
		return "", 0, errorx.ERR_VERIFY_PURPOSE_INVALID
	}
	uInfo, err := s.userDao.GetUserById(ctx, userId)
	if dbx.IsNotFound(err) {
		return "", 0, errorx.ERR_USER_NOT_EXISTED
	}
	if err != nil || uInfo == nil {
		return "", 0, errorx.ERR_SERVER_INTERNAL
	}

	if uInfo.IsLogoff != 0 {
		return "", 0, errorx.ERR_ACCOUNT_LOGOFF
	}
	if uInfo.BlackTime != 0 {
		return "", 0, errorx.ERR_ACCOUNT_BANNED
	}
	bound := uInfo.Email
	if isPhone {
		bound = uInfo.Phone
	}
	if bound == nil || *bound == "" {
		return "", 0, errorx.ERR_CURRENT_CONTACT_NOT_BOUND
	}
	if *bound != account {
		return "", 0, errorx.ERR_VERIFY_CONTACT_MISMATCH
	}

	authCode, err := s.CheckPhoneCode(ctx, number, code, codeType)
	if err != nil {
		return "", 0, err
	}

	if authCode.UserID != userId {
		return "", 0, errorx.ERR_VERIFY_CODE_OWNER
	}

	verifyToken, err := jwt.NewVerifyToken()
	if err != nil {
		return "", 0, err
	}
	tokenHash := jwt.TokenHash(verifyToken)

	now := time.Now()

	v := &model.VerifyTokenInfo{
		UserId:    userId,
		Number:    account,
		CodeType:  codeType,
		CreatedAt: now.Unix(),
		ExpiresAt: now.Add(5 * time.Minute).Unix(),
	}

	err = s.ConsumeAuthCode(ctx, authCode)
	if err != nil {
		return "", 0, err
	}

	err = s.sessionDao.SaveVerifyToken(ctx, tokenHash, v)
	if err != nil {
		return "", 0, err
	}
	return verifyToken, v.ExpiresAt, nil
}

// ValidateVerifyToken 校验凭证归属、用途和有效期，返回验证信息和凭证哈希，不消费凭证。
func (s *AuthSvc) ValidateVerifyToken(ctx context.Context, userId int64, verifyToken string, codeType model.CodeType) (*model.VerifyTokenInfo, string, error) {
	if verifyToken == "" {
		return nil, "", errorx.ERR_BAD_REQUEST
	}
	tokenHash := jwt.TokenHash(verifyToken)
	info, err := s.sessionDao.GetVerifyToken(ctx, tokenHash)
	if redisx.IsNil(err) {
		return nil, "", errorx.ERR_CONTACT_VERIFY_INVALID
	}
	if err != nil {
		return nil, "", errorx.ERR_SERVER_INTERNAL
	}

	if info.UserId != userId ||
		info.CodeType != codeType ||
		info.ExpiresAt <= time.Now().Unix() {
		return nil, "", errorx.ERR_CONTACT_VERIFY_INVALID
	}
	return info, tokenHash, nil
}

func (s *AuthSvc) Logout(ctx context.Context, userId int64, platform, sessionId, tokenHash, countryCode string, isAll bool) error {
	var err error
	var ok bool
	if isAll {
		ok, err = s.sessionDao.DeleteAllSession(ctx, userId, platform, sessionId, tokenHash)
	} else {
		ok, err = s.sessionDao.DeleteSession(ctx, userId, platform, sessionId, tokenHash)
	}
	if err != nil {
		return errorx.ERR_SERVER_INTERNAL
	}
	if !ok {
		return errorx.ERR_SESSION_REVOKED
	}
	err = s.Login(ctx, userId, phone.ActionTypeLogout, model.LoginTypeUnknown, countryCode)
	if err != nil {
		log.Errorx(ctx,
			"登出记录写入失败，userId=%d, platform=%s, isAll=%t, err=%v",
			userId, platform, isAll, err)
	}
	return nil
}
