package redisx

import "golang.org/x/net/context"

// LPop 取出并移除 Redis 列表的第一个元素。
func (c *Client) LPop(ctx context.Context, key string) (string, error) {
	return c.rdb.LPop(ctx, key).Result()
}

// LLen 返回 Redis 列表的元素个数。
func (c *Client) LLen(ctx context.Context, key string) (int64, error) {
	return c.rdb.LLen(ctx, key).Result()
}
