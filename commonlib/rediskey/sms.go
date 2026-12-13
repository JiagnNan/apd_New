package rediskey

import "time"

// 保留旧格式，调用方传入服务本地时间。换日后使用新 Key。
const limitDateLayout = "2006.01.02"

// SMSIPLimit 返回每日短信 IP计数 Key。String 通过 INCR 累加，当前未设置 TTL。
func SMSIPLimit(day time.Time, ip string) string {
	return "sms:ip:limit:" + day.Format(limitDateLayout) + ":" + ip
}

// SMSDeviceLimit 返回每日短信设备计数 Key。String 通过 INCR 累加，当前未设置 TTL。
func SMSDeviceLimit(day time.Time, deviceID string) string {
	return "sms:device:limit:" + day.Format(limitDateLayout) + ":" + deviceID
}

// EmailLimit 返回每日邮件总计数 Key。String 通过 INCR 累加，当前未设置 TTL。
func EmailLimit(day time.Time) string {
	return "email:limit:" + day.Format(limitDateLayout)
}

// EmailIPLimit 返回每日邮件 IP计数 Key。String 通过 INCR 累加，当前未设置 TTL。
func EmailIPLimit(day time.Time, ip string) string {
	return "email:ip:limit:" + day.Format(limitDateLayout) + ":" + ip
}

// EmailDeviceLimit 返回每日邮件设备计数 Key。String 通过 INCR 累加，当前未设置 TTL。
func EmailDeviceLimit(day time.Time, deviceID string) string {
	return "email:device:limit:" + day.Format(limitDateLayout) + ":" + deviceID
}
