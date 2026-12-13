package logic

import (
	"context"
	"errors"
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	"github.com/JiagnNan/apd_New/commonlib/utils/convert"
	utils "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	model "github.com/JiagnNan/apd_New/server/model/auth"
	"github.com/JiagnNan/apd_New/server/service/phone"
	"strconv"
	"strings"
	"time"

	"github.com/JiagnNan/apd_New/server/rpc/auth/authpb"
	"github.com/JiagnNan/apd_New/server/rpc/auth/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSendCodeLogic 为本次发码绑定请求上下文和认证服务依赖。
func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// SendCode 检查发码限制，按账号和用途复用或生成验证码。
func (l *SendCodeLogic) SendCode(in *authpb.SendCodeReq) (*authpb.SendCodeResp, error) {
	var phoneNumber string
	var err error
	var country *utils.Country
	var codeType model.CodeType
	var code *model.AuthCode

	if strings.Contains(in.Number, "@") {
		phoneNumber = in.Number
	} else {
		country, phoneNumber, err = utils.ParsePhone(in.Number)
		if err != nil {
			return nil, errorx.ERR_PHONE_NUMBER_INVALID
		}
	}
	md := mdata.FromContext(l.ctx)

	ok, err := l.svcCtx.SmsSvc.CheckIpBlacklist(l.ctx, md.ClientIp)
	if err != nil {
		return nil, errorx.ERR_BAD_REQUEST
	}
	if ok {
		return nil, errorx.ERR_SENDCODE_OVERRUN
	}
	userInfo, err := l.svcCtx.UserSvc.GetUserIdByPhoneOrEmail(l.ctx, phoneNumber)
	if err != nil && !errors.Is(err, errorx.ERR_USER_NOT_EXISTED) {
		return nil, err
	}

	var userId int64
	if userInfo != nil {
		userId = userInfo.Id
	}
	if userId == 0 && country != nil {
		if l.svcCtx.SmsSvc.CheckCountryBlacklist(l.ctx, country.CountryCode, phoneNumber) {
			return nil, errorx.ERR_SMS_ERROR_TO_EMAIL
		}
	}

	codeType = model.CodeType(convert.ParseUint8(in.CodeType))

	if !codeType.Valid() {
		return nil, errorx.ERR_BAD_REQUEST
	}

	//判断在线状态
	var sentType phone.ActionType
	if phone.CheckHasOnlineSession(l.ctx, userId) {
		sentType = phone.ActionTypeAPP
	} else {
		sentType = phone.ActionTypeSMS
	}

	phoneCode, err := phone.RandPhoneCode(phoneNumber)
	if err != nil {
		return nil, errorx.ERR_RAND_PHONE_CODE_INVALID
	}

	code, err = l.svcCtx.AuthSvc.GetAuthCode(l.ctx, phoneNumber, codeType)

	if err != nil {
		if !dbx.IsNotFound(err) {
			log.Errorx(l.ctx, "GetAuthCode 失败，详细错误: %s", err)
			return nil, errorx.ERR_BAD_REQUEST
		}
		code = &model.AuthCode{
			UserID:      userId,
			Number:      phoneNumber,
			Code:        phoneCode,
			CodeType:    uint8(codeType),
			SendType:    uint8(sentType),
			ExpiresTime: time.Now().Unix() + 60,
			Deleted:     0,
		}
	} else if code != nil {
		if code.ExpiresTime-time.Now().Unix() > 30 && code.Deleted == 0 {
			res := &authpb.SendCodeResp{
				PhoneCode: code.Code,
				SentType:  strconv.Itoa(int(sentType)),
				CodeType:  strconv.Itoa(int(codeType)),
				NextType:  "",
				TimeOut:   60,
			}
			return res, nil
		}
	}

	//创建新的code
	code = &model.AuthCode{
		ID:          code.ID,
		UserID:      userId,
		Number:      code.Number,
		Code:        phoneCode,
		CodeType:    code.CodeType,
		SendType:    code.SendType,
		ExpiresTime: time.Now().Unix() + 60,
		Deleted:     0,
	}
	err = l.svcCtx.AuthSvc.SaveAuthCode(l.ctx, code)
	if err != nil {
		return nil, errorx.ERR_BAD_REQUEST
	}
	if sentType == phone.ActionTypeSMS {
		err := l.svcCtx.SmsSvc.SendSMS(l.ctx, phoneNumber, code.Code)
		if err != nil {
			l.svcCtx.AuthSvc.DeletedAuthCode(l.ctx, phoneNumber, codeType)

			if errors.Is(err, errorx.ERR_SENDCODE_OVERRUN) {
				if userId == 0 {
					if !strings.Contains(in.Number, "@") {
						return nil, errorx.ERR_SMS_ERROR_TO_EMAIL
					}
					return nil, err
				}
			} else {
				log.Errorx(l.ctx, "SendSMS发送失败：%v", err)
				return nil, errorx.ERR_SMS_ERROR_TO_EMAIL
			}
			return nil, err
		}
	} else {
		log.Errorx(l.ctx, "当前发送类型不是：ActionTypeSMS")
		log.Infox(l.ctx, "---当前手机号%d,当前验证码:%d", phoneNumber, code.Code)
		return nil, errorx.ERR_SMS_ERROR_TO_EMAIL
	}

	return &authpb.SendCodeResp{
		PhoneCode: code.Code,
		SentType:  strconv.Itoa(int(sentType)),
		CodeType:  strconv.Itoa(int(codeType)),
		NextType:  "",
		TimeOut:   60,
	}, nil
}
