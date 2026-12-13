package base

import (
	"fmt"
	"github.com/JiagnNan/apd_New/commonlib/utils/convert"
	"strconv"

	"github.com/JiagnNan/apd_New/commonlib/errorx"
	"github.com/JiagnNan/apd_New/commonlib/rediskey"
	"github.com/JiagnNan/apd_New/commonlib/redisx"
	"golang.org/x/net/context"
)

const (
	userCodePublishBatchLimit       = 500
	targetStock               int64 = 10_000
)

// NextUserId 递增 Redis 计数器，分配下一个用户 ID。
func (b *BaseSvc) NextUserId(ctx context.Context) (int64, error) {
	return b.redisClient.Incr(ctx, rediskey.UserIDCounter)
}

// UserCode 从 Redis 号码池取出一个用户号码，池空时返回限流错误。
func (b *BaseSvc) UserCode(ctx context.Context) (int64, error) {
	pop, err := b.redisClient.LPop(ctx, rediskey.UserCodePool)

	if err != nil {
		if redisx.IsNil(err) {
			return 0, errorx.ERR_TOO_MANY_REQUESTS
		}
		return 0, err
	}
	num, err := strconv.ParseInt(pop, 10, 64)
	if err != nil {
		return 0, err
	}
	return num, nil
}

// publishUserCodes 游标匹配时，在一次原子操作中补充号码并推进游标。
func (b *BaseSvc) publishUserCodes(ctx context.Context, expectedCursor string, codes []int64) (bool, error) {
	const script = `
local current = redis.call('GET', KEYS[2]) or ''
if current ~= ARGV[1] then
    return 0
end

redis.call('RPUSH', KEYS[1], unpack(ARGV, 3))
redis.call('SET', KEYS[2], ARGV[2])
return 1
`
	if len(codes) == 0 || len(codes) > userCodePublishBatchLimit {
		return false, fmt.Errorf("user code batch size %d is outside 1–%d", len(codes), userCodePublishBatchLimit)
	}
	keys := []string{rediskey.UserCodePool, rediskey.UserCodeCursor}
	args := make([]any, 0, len(codes)+2)
	args = append(args, expectedCursor, codes[len(codes)-1])
	for _, code := range codes {
		args = append(args, code)
	}

	result, err := b.redisClient.Eval(ctx, script, keys, args...)
	if err != nil {
		return false, err
	}

	status, ok := result.(int64)
	if !ok {
		return false, fmt.Errorf("unexpected user code publish result type %T", result)
	}
	switch status {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("unexpected user code publish status %d", status)
	}
}

// 号码池补库存
func (b *BaseSvc) SupplementUserCodes(ctx context.Context) error {
	var cursor int64
	lLen, err := b.redisClient.LLen(ctx, rediskey.UserCodePool)
	if err != nil {
		return err
	}
	if lLen >= 2000 {
		return nil
	}
	expectedCursor, err := b.redisClient.Get(ctx, rediskey.UserCodeCursor)

	switch {
	case err == nil:
		cursor, err = convert.ParseInt64(expectedCursor)
	case redisx.IsNil(err):
		if lLen > 0 {
			return nil
		}
		expectedCursor = ""
		cursor, err = b.userDao.GetMaxUserCode(ctx)
		if err == nil && cursor == 0 {
			cursor = minUserCode
		}
	}
	if err != nil {
		return err
	}
	for lLen < targetStock {
		limit := int(min(targetStock-lLen, userCodePublishBatchLimit))
		codes := buildUserCodes(cursor, limit)
		if len(codes) == 0 {
			return nil
		}

		published, err := b.publishUserCodes(ctx, expectedCursor, codes)
		if err != nil {
			return err
		}
		if !published {
			break
		}
		lLen += int64(len(codes))
		cursor = codes[len(codes)-1]
		expectedCursor = strconv.FormatInt(cursor, 10)
	}

	return nil
}
