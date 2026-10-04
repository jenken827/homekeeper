package db

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewTestDB 仅供单元测试使用：打开一个独立的内存 SQLite、建表建索引，
// 并把它设为包的全局实例（services 层的测试需要它）。
//
// 生产代码不要调用。
func NewTestDB(name string) (*gorm.DB, error) {
	g, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", name)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}
	db = g
	if err := autoMigrate(); err != nil {
		return nil, err
	}
	if err := createIndexes(); err != nil {
		return nil, err
	}
	return g, nil
}
