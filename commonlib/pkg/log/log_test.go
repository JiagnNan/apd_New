package log

import (
	"context"
	"testing"
)

// TestLog 演示不同日志级别和请求上下文字段的输出。
func TestLog(t *testing.T) {
	SetConfig(Config{Level: DebugLevel, Encoding: "console"})
	ctx := WithString(context.Background(), "userId", "1001")
	Debugx(ctx, "debug %s", "ok")
	Infox(ctx, "info")
	Warnf("warn")
	Errorf("error")
}
