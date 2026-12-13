package convert

import "strconv"

// ParseInt64 将十进制字符串转为 int64，解析失败时返回错误。
func ParseInt64(value string) (int64, error) {
	return strconv.ParseInt(value, 10, 64)
}

// ParseUint8 将十进制字符串转为 uint8，格式错误或超出范围时返回 0。
func ParseUint8(value string) uint8 {
	parseUint, err := strconv.ParseUint(value, 10, 8)
	if err != nil {
		return 0
	}
	return uint8(parseUint)
}
