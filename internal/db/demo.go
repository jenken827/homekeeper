package db

import (
	"jenken827.com/jenken827/project-name/proto/gen/native"
)

// DemoCreate 创建demo
func DemoCreate(d *native.DemoORM) error {
	return db.Create(d).Error
}
