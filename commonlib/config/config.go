package config

import (
	"encoding/json"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

var baseConfig map[string]*baseConfigValue

type BaseConfigCode string

const (
	ChinaMaxSmsLimit    BaseConfigCode = "ChinaMaxSmsLimit"    //大陆每日最大发送短信数量
	AbroadMaxSmsLimit   BaseConfigCode = "AbroadMaxSmsLimit"   //海外每日最大发送短信数量
	IpMaxSmsLimit       BaseConfigCode = "IpMaxSmsLimit"       //相同ip每日最大发送短信数量
	DeviceMaxSmsLimit   BaseConfigCode = "DeviceMaxSmsLimit"   //相同设备每日发送短信数量
	MaxEmailLimit       BaseConfigCode = "MaxEmailLimit"       //每日最大发送邮件数量
	IpMaxEmailLimit     BaseConfigCode = "IpMaxEmailLimit"     //相同ip每日最大发送邮件数量
	DeviceMaxEmailLimit BaseConfigCode = "DeviceMaxEmailLimit" //相同设备每日发送邮件数量
)

// Init 加载基础配置，成功后在后台再加载一次。
func Init(db *gorm.DB) error {
	err := initBaseConfig(db)
	if err != nil {
		return err
	}
	go func() {
		initBaseConfig(db)
	}()
	return nil
}

// initBaseConfig 从数据库读取基础配置，按配置编码更新内存中的配置表。
func initBaseConfig(db *gorm.DB) error {
	var configs []*ConfigBaseDao
	nodeConfigs := map[string]*baseConfigValue{}
	err := db.WithContext(context.TODO()).Find(&configs).Error
	if err != nil {
		return err
	}
	for _, c := range configs {
		var value baseConfigValue
		err = json.Unmarshal([]byte(c.Value), &value)
		if err != nil {
			return err
		}
		nodeConfigs[c.Code] = &value
	}
	baseConfig = nodeConfigs
	return nil
}

// 获取基础配置信息
func GetBaseConfig(code BaseConfigCode) *baseConfigValue {
	b := baseConfig[string(code)]
	if b == nil {
		return &baseConfigValue{}
	}
	return b
}

type baseConfigValue struct {
	Val  interface{} `json:"val"`
	Kind string      `json:"kind"`
}

// ValToString 读取字符串类型的配置值。
func (c *baseConfigValue) ValToString() string {
	return c.Val.(string)
}

// ValToInt32 将数值配置转成 int32，类型不匹配时返回 0。
func (c *baseConfigValue) ValToInt32() int32 {
	log.Infof("值：%v，类型：%T", c.Val, c.Val)
	n, ok := c.Val.(float64)
	if !ok {
		return 0
	}
	return int32(n)
}

// ValToBool 判断配置的 Kind 是否为 "1"。
func (c *baseConfigValue) ValToBool() bool {
	if c.Kind == "1" {
		return true
	}
	return false
}

// KindValToInt32 按配置指定的时间单位将数值换算成秒。
func (c *baseConfigValue) KindValToInt32() int32 {
	//kind类型 1=秒 2=分 3=时
	n := c.Val.(float64)
	switch c.Kind {
	case "1":
	case "2":
		n = n * 60
	case "3":
		n = n * 60 * 60
	}
	return int32(n)
}

type ConfigBaseDao struct {
	ID    int64  `gorm:"column:id;autoIncrement;primaryKey;"`
	Name  string `gorm:"column:name;"`
	Code  string `gorm:"column:code;"`
	Value string `gorm:"column:val;"`
}

// TableName 返回基础配置表名。
func (ConfigBaseDao) TableName() string {
	return "config_base"
}
