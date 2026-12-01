package dbx

import (
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

var gdb *gorm.DB

func With(ctx context.Context) *DB {
	return gdb.WithContext(ctx)
}
