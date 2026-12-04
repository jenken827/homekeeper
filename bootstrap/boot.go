package bootstrap

import (
	"jenken827.com/jenken827/homekeeper/internal/auth"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/services"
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

	// 为「已是往来型账户」的历史交易补建往来镜像（幂等）
	//
	// 放在 db.Init 之后：镜像逻辑属于业务层（services 依赖 db），
	// 塞进 db 包的迁移里会形成循环依赖。
	services.BackfillDealMirrors()
	// 自愈：核销对不上的镜像结算单重跑一遍（正常启动是零开销）
	services.ReallocateBrokenMirrorSettlements()

	// 上一轮被重启打断的对话补一条错误消息（量很小，同步做完）
	services.AgentRecoverInterruptedRuns()

	// 补建缺失的图片缩略图：不阻塞启动，补完写一行日志
	go services.BackfillAttachmentThumbs()
	// 规则表补了新词后，把还没分类的物品补上（只填空的，不动手动分类）
	go services.BackfillInventoryCategories()

	// 初始化缓存
	// cache.Init()
}
