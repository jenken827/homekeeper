package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// DemoCreate 创建demo
func DemoCreate(d *native.DemoORM) error {
	return db.Create(d).Error
}
