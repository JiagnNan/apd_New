package dbx

import (
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

var gdb *gorm.DB

// With 返回绑定当前请求上下文的 GORM 对象。
func With(ctx context.Context) *DB {
	return gdb.WithContext(ctx)
}
