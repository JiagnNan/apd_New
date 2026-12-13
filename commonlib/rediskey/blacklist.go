package rediskey

const (
	// IPBlacklist 是发码 IP 黑名单 Hash，以客户端 IP 为字段，存在即命中。查询不设置 TTL。
	IPBlacklist = "sms:ip:blacklist"
	// CountryBlacklist 是国家限制 Hash，当前只检查 all 字段，例外规则由业务层判断。查询不设置 TTL。
	CountryBlacklist = "sms:country:blacklist"
)
