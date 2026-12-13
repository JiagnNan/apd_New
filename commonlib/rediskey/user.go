package rediskey

const (
	// UserIDCounter 是通过 INCR 分配用户 ID 的 String 计数器，不设过期时间。
	UserIDCounter = "userIdx"
	// UserCodePool 是可用用户编号 List，RPUSH 补充、LPOP 分配，不设过期时间。
	UserCodePool = "auth:user_code:available"
	// UserCodeCursor 是编号池补充游标 String，通过 Lua 与入队操作一起更新，不设过期时间。
	UserCodeCursor = "auth:user_code:cursor"
)
