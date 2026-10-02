package bootstrap

import (
	"jenken827.com/jenken827/money-tracker/internal/auth"
	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
)

// Init 初始化
func Init() {

	// 初始化配置
	config.Init()

	// 初始化日志
	llog.Init()

	// 初始化本地认证（JWT 签名密钥与有效期）
	authCfg := config.GetConfig().Auth
	auth.Init(authCfg.JWTSecret, authCfg.JWTExpireHours)

	// 初始化数据库
	db.Init()

	// 初始化缓存
	// cache.Init()
}
