package base

import (
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	"github.com/JiagnNan/apd_New/server/service/base"
	"golang.org/x/net/context"
)

func (b *base.BaseSvc)CheckIpBlacklist (ctx context.Context,ip string) bool {
	key := "sms:ip:blacklist"
	redisx.
}
