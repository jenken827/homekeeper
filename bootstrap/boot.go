package bootstrap

import (
	"jenken827.com/jenken827/project-name/internal/casdoor"
	"jenken827.com/jenken827/project-name/internal/config"
	"jenken827.com/jenken827/project-name/internal/db"
	"jenken827.com/jenken827/project-name/internal/llog"
)

// Init 初始化
func Init() {

	// 初始化配置
	config.Init()

	// 初始化日志
	llog.Init()

	// casdoor
	casdoor.Init()

	// 初始化数据库
	db.Init()

	// 初始化缓存
	// cache.Init()
}
