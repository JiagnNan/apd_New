package sms

import (
	"context"
	"github.com/JiagnNan/apd_New/commonlib/config"
	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	"github.com/JiagnNan/apd_New/commonlib/rediskey"
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	"github.com/JiagnNan/apd_New/commonlib/utils/convert"
	utils "github.com/JiagnNan/apd_New/commonlib/utils/phone"
	"strings"
	"time"
)

type SmsSvc struct {
	redisClient *redisx.Client
}

// NewSmsSvc 创建使用 Redis 统计发码次数的服务。
func NewSmsSvc(redisClient *redisx.Client) *SmsSvc {
	return &SmsSvc{
		redisClient: redisClient,
	}
}

// GetSmsIpCount 递增并返回该 IP 今天的短信请求次数。
func (s *SmsSvc) GetSmsIpCount(ctx context.Context, ip string) (int64, error) {
	key := rediskey.SMSIPLimit(time.Now(), ip)
	return s.getRedisCount(ctx, key)
}

// GetSmsDeviceCount 递增并返回该设备今天的短信请求次数。
func (s *SmsSvc) GetSmsDeviceCount(ctx context.Context, deviceId string) (int64, error) {
	key := rediskey.SMSDeviceLimit(time.Now(), deviceId)
	return s.getRedisCount(ctx, key)
}

// GetEmailCount 递增并返回今天的邮件请求总数。
func (s *SmsSvc) GetEmailCount(ctx context.Context) (int64, error) {
	key := rediskey.EmailLimit(time.Now())
	return s.getRedisCount(ctx, key)
}

// GetEmailIpCount 递增并返回该 IP 今天的邮件请求次数。
func (s *SmsSvc) GetEmailIpCount(ctx context.Context, ip string) (int64, error) {
	key := rediskey.EmailIPLimit(time.Now(), ip)
	return s.getRedisCount(ctx, key)
}

// GetEmailDeviceCount 递增并返回该设备今天的邮件请求次数。
func (s *SmsSvc) GetEmailDeviceCount(ctx context.Context, deviceId string) (int64, error) {
	key := rediskey.EmailDeviceLimit(time.Now(), deviceId)
	return s.getRedisCount(ctx, key)
}

// getRedisCount 按需初始化 Redis 计数器，加一后返回新值。
func (s *SmsSvc) getRedisCount(ctx context.Context, key string) (int64, error) {
	get, err := s.redisClient.Get(ctx, key)
	count, _ := convert.ParseInt64(get)
	if redisx.IsNil(err) {
		err = s.redisClient.Set(ctx, key, count, 0)
		if err != nil {
			return 0, err
		}
	}
	return s.redisClient.Incr(ctx, key)
}

// CheckIpBlacklist 检查 IP 是否在发码黑名单中。
func (s *SmsSvc) CheckIpBlacklist(ctx context.Context, ip string) (bool, error) {
	_, err := s.redisClient.HGet(ctx, rediskey.IPBlacklist, ip)
	if redisx.IsNil(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, err
}

// CheckCountryBlacklist 根据地区限制和豁免规则判断是否拦截发码。
func (s *SmsSvc) CheckCountryBlacklist(ctx context.Context, country, phone string) bool {
	if country == "299" {
		return false
	}
	_, err := s.redisClient.HGet(ctx, rediskey.CountryBlacklist, "all")
	if err != nil {
		return false
	}
	//审核账号
	if utils.IsAppleOrGoogle(phone) {
		return false
	}
	if strings.HasPrefix(phone, "86999") {
		return false
	}
	return true
}

// SendSMS 检查发码限制后，异步发送验证码邮件或缓存手机验证码。
func (s *SmsSvc) SendSMS(ctx context.Context, phone, code string) (err error) {
	if utils.DoNotSendSMS(phone) {
		return
	}
	err = s.checkSend(ctx, phone)
	if err != nil {
		return
	}
	go func(ctx context.Context) {
		if strings.Contains(phone, "@") { //邮箱
			err := s.SendEmail(ctx, phone, code)
			if err != nil {
				log.Errorx(ctx, "SendEmail err : %s", err)
				return
			}
			err = s.setCode(ctx, phone, code)
			if err != nil {
				log.Errorx(ctx, "setCode err : %s", err)
				return
			}
		} else {
			if strings.HasPrefix(phone, "86") { //大陆
				//err = SendSMSBao(ctx, phone, code)
				err = s.setCode(ctx, phone, code) //海外
			} else {
				err = s.setCode(ctx, phone, code) //海外
			}
		}
		if err != nil {
			log.Errorx(ctx, "SendSMS %s Err:%s", phone, err)
		}
	}(context.WithoutCancel(ctx))
	return nil
}

// checkSend 根据接收账号选择短信或邮件的发送限制。
func (s *SmsSvc) checkSend(ctx context.Context, phone string) (err error) {
	if strings.Contains(phone, "@") {
		err = s.checkSendEmail(ctx, phone)
	} else {
		err = s.checkSendSMS(ctx, phone)
	}
	return err
}

// checkSendSMS 检查 IP 黑名单以及每个 IP 和设备的每日短信限额。
func (s *SmsSvc) checkSendSMS(ctx context.Context, phone string) error {
	md := mdata.FromContext(ctx)
	IpMaxSmsLimit := config.GetBaseConfig(config.IpMaxSmsLimit).ValToInt32()         //相同IP每日最大发送短信数量
	DeviceMaxSmsLimit := config.GetBaseConfig(config.DeviceMaxSmsLimit).ValToInt32() //相同设备每日最大发送短信数量
	blacklist, err := s.CheckIpBlacklist(ctx, md.ClientIp)
	if err != nil || blacklist {
		return errorx.ERR_SENDCODE_OVERRUN
	}
	if IpMaxSmsLimit > 0 {
		count, err := s.GetSmsIpCount(ctx, md.ClientIp)
		if err != nil {
			return errorx.ERR_SENDCODE_OVERRUN
		}
		if int32(count) > IpMaxSmsLimit {
			return errorx.ERR_SENDCODE_OVERRUN
		}
	}
	if DeviceMaxSmsLimit > 0 {
		count, err := s.GetSmsDeviceCount(ctx, md.DeviceId)
		if err != nil {
			return errorx.ERR_SENDCODE_OVERRUN
		}
		if int32(count) > DeviceMaxSmsLimit {
			return errorx.ERR_SENDCODE_OVERRUN
		}
	}
	return nil
}

// checkSendEmail 检查 IP 黑名单及全局、IP 和设备的每日邮件限额。
func (s *SmsSvc) checkSendEmail(ctx context.Context, phone string) (err error) {
	md := mdata.FromContext(ctx)
	MaxEmailLimit := config.GetBaseConfig(config.MaxEmailLimit).ValToInt32()             //每日最大发送邮件数量
	IpMaxEmailLimit := config.GetBaseConfig(config.IpMaxEmailLimit).ValToInt32()         //相同IP每日最大发送邮件数量
	DeviceMaxEmailLimit := config.GetBaseConfig(config.DeviceMaxEmailLimit).ValToInt32() //相同设备每日最大发送邮件数量
	ok, _ := s.CheckIpBlacklist(ctx, md.ClientIp)
	if ok {
		log.Infox(ctx, "ip黑名单发送验证码:%s", md.ClientIp)
		return errorx.ERR_SENDCODE_OVERRUN
	}
	if MaxEmailLimit > 0 {
		count, err := s.GetEmailCount(ctx)
		if err != nil {
			return err
		}
		if int32(count) > MaxEmailLimit {
			return errorx.ERR_SENDCODE_OVERRUN
		}
	}
	if IpMaxEmailLimit > 0 {
		count, err := s.GetEmailIpCount(ctx, md.ClientIp)
		if err != nil {
			return err
		}
		if int32(count) > IpMaxEmailLimit {
			return errorx.ERR_SENDCODE_OVERRUN
		}
	}
	if DeviceMaxEmailLimit > 0 {
		count, err := s.GetEmailDeviceCount(ctx, md.DeviceId)
		if err != nil {
			return err
		}
		if int32(count) > DeviceMaxEmailLimit {
			return errorx.ERR_SENDCODE_OVERRUN
		}
	}
	return nil
}
