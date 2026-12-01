package logic

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/dbx"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	"github.com/JiagnNan/apd_New/commonlib/utils/convert"
	utils "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	model "github.com/JiagnNan/apd_New/server/model/auth"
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

func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendCodeLogic) SendCode(in *authpb.SendCodeReq) (*authpb.SendCodeResp, error) {
	var phoneNumber string
	var err error
	var isPhone bool
	var country *utils.Country
	var codeType model.CodeType

	if strings.Contains(in.Number, "@") {
		phoneNumber = in.Number
	} else {
		country, phoneNumber, err = utils.ParsePhone(in.Number)
		if err != nil {
			return nil, errorx.ERR_PHONE_NUMBER_INVALID
		}
		isPhone = true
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
	if err != nil && !dbx.IsNotFound(err) {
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
	code, err := l.svcCtx.AuthSvc.GetAuthCode(l.ctx, phoneNumber, codeType)
	if err != nil {
		return nil, err
	}
	var sentType model.CodeType
	if code != nil && code.ExpiresTime-time.Now().Unix() < 30 && code.Deleted == 1 {
		res := &authpb.SendCodeResp{
			PhoneCode: code.Code,
			SentType:  string(sentType),
			CodeType:  string(codeType),
			NextType:  string(codeType),
			TimeOut:   60,
		}
		return res, nil
	}
	//判断状态

	//创建新的code
	code = &model.AuthCode{
		ID:          code.ID,
		UserID:      userId,
		Number:      code.Number,
		Code:        code.Code,
		CodeType:    code.CodeType,
		SendType:    code.SendType,
		ExpiresTime: time.Now().Unix() + 60*5,
		Deleted:     0,
	}
	err = l.svcCtx.AuthSvc.SaveAuthCode(l.ctx, code)
	if err != nil {
		return nil, errorx.ERR_BAD_REQUEST
	}

	return &authpb.SendCodeResp{}, nil
}
