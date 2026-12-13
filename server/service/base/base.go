package base

import (
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	"github.com/JiagnNan/apd_New/server/dao/user"
)

type BaseSvc struct {
	redisClient *redisx.Client
	userDao     *user.UserDao
}

// NewBaseSvc 创建负责分配用户 ID 和用户号码的基础服务。
func NewBaseSvc(redis *redisx.Client, userDao *user.UserDao) *BaseSvc {
	return &BaseSvc{
		redisClient: redis,
		userDao:     userDao,
	}
}
