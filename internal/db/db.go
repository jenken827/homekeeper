package db

import (
	"fmt"
	"path"

	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var db *gorm.DB

// TransactionTag 交易标签关联表
type TransactionTag struct {
	TransactionId uint32 `gorm:"primaryKey"`
	TagId         uint32 `gorm:"primaryKey"`
}

// TableName 指定表名
func (TransactionTag) TableName() string {
	return "transaction_tags"
}

// RecurringTaskTag 周期性任务标签关联表
type RecurringTaskTag struct {
	RecurringTaskId uint32 `gorm:"primaryKey"`
	TagId           uint32 `gorm:"primaryKey"`
}

// TableName 指定表名
func (RecurringTaskTag) TableName() string {
	return "recurring_task_tags"
}

// iconJSON 将图标名转为 JSON 序列化格式 {"c": codePoint, "f": "MaterialIcons"}
func iconJSON(codePoint int) *string {
	s := fmt.Sprintf(`{"c":%d,"f":"MaterialIcons"}`, codePoint)
	return &s
}

// Material Icons codePoint 映射表
var iconCodePoints = map[string]int{
	"restaurant":              0xe532,
	"directions_car":          0xe1d7,
	"shopping_cart":           0xe59c,
	"movie":                   0xe40d,
	"local_hospital":          0xe396,
	"school":                  0xe559,
	"home":                    0xe318,
	"phone":                   0xe4a2,
	"more_horiz":              0xe402,
	"account_balance_wallet":  0xe041,
	"card_giftcard":           0xe13e,
	"trending_up":             0xe67f,
	"work":                    0xe6f2,
	"redeem":                  0xe511,
	"outbox":                  0xe462,
	"inbox":                   0xe33a,
	"send":                    0xe571,
	"call_received":           0xe12c,
}

// initData 初始化系统预设数据
func initData() error {
	// 初始化支出分类
	expenseCategories := []native.CategoryORM{
		{Name: strPtr("餐饮"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe532), Color: strPtr("#FF5722"), SortOrder: int32Ptr(1), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("交通"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe1d7), Color: strPtr("#2196F3"), SortOrder: int32Ptr(2), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("购物"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe59c), Color: strPtr("#E91E63"), SortOrder: int32Ptr(3), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("娱乐"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe40d), Color: strPtr("#9C27B0"), SortOrder: int32Ptr(4), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("医疗"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe396), Color: strPtr("#F44336"), SortOrder: int32Ptr(5), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("教育"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe559), Color: strPtr("#3F51B5"), SortOrder: int32Ptr(6), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("住房"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe318), Color: strPtr("#795548"), SortOrder: int32Ptr(7), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("通讯"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe4a2), Color: strPtr("#00BCD4"), SortOrder: int32Ptr(8), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("其他"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe402), Color: strPtr("#607D8B"), SortOrder: int32Ptr(9), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("出借"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: iconJSON(0xe462), Color: strPtr("#FF9800"), SortOrder: int32Ptr(10), IsSystem: boolPtr(true), UserId: strPtr("")},
	}
	for _, c := range expenseCategories {
		var count int64
		db.Model(&native.CategoryORM{}).Where("name = ? AND type = ? AND is_system = ?", *c.Name, *c.Type, true).Count(&count)
		if count == 0 {
			if err := db.Create(&c).Error; err != nil {
				return err
			}
		}
	}

	// 初始化收入分类
	incomeCategories := []native.CategoryORM{
		{Name: strPtr("工资"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe041), Color: strPtr("#4CAF50"), SortOrder: int32Ptr(1), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("奖金"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe13e), Color: strPtr("#FF9800"), SortOrder: int32Ptr(2), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("投资"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe67f), Color: strPtr("#673AB7"), SortOrder: int32Ptr(3), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("兼职"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe6f2), Color: strPtr("#009688"), SortOrder: int32Ptr(4), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("红包"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe511), Color: strPtr("#E91E63"), SortOrder: int32Ptr(5), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("其他"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe402), Color: strPtr("#607D8B"), SortOrder: int32Ptr(6), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("借入"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: iconJSON(0xe33a), Color: strPtr("#8BC34A"), SortOrder: int32Ptr(7), IsSystem: boolPtr(true), UserId: strPtr("")},
	}
	for _, c := range incomeCategories {
		var count int64
		db.Model(&native.CategoryORM{}).Where("name = ? AND type = ? AND is_system = ?", *c.Name, *c.Type, true).Count(&count)
		if count == 0 {
			if err := db.Create(&c).Error; err != nil {
				return err
			}
		}
	}

	// 迁移已有分类的图标从字符串名称到 JSON 格式
	migrateCategoryIcons()

	return nil
}

// migrateCategoryIcons 将旧版字符串格式的图标数据迁移为 JSON 格式
func migrateCategoryIcons() {
	var categories []native.CategoryORM
	if err := db.Where("icon IS NOT NULL AND icon != '' AND icon NOT LIKE '{%'").Find(&categories).Error; err != nil {
		return
	}
	for _, c := range categories {
		if c.Icon == nil {
			continue
		}
		iconName := *c.Icon
		if codePoint, ok := iconCodePoints[iconName]; ok {
			newIcon := fmt.Sprintf(`{"c":%d,"f":"MaterialIcons"}`, codePoint)
			db.Model(&native.CategoryORM{}).Where("id = ?", *c.Id).Update("icon", newIcon)
		}
	}
	// 同时迁移资产账户的图标
	var accounts []native.AssetAccountORM
	if err := db.Where("icon IS NOT NULL AND icon != '' AND icon NOT LIKE '{%'").Find(&accounts).Error; err != nil {
		return
	}
	for _, a := range accounts {
		if a.Icon == nil {
			continue
		}
		iconName := *a.Icon
		if codePoint, ok := iconCodePoints[iconName]; ok {
			newIcon := fmt.Sprintf(`{"c":%d,"f":"MaterialIcons"}`, codePoint)
			db.Model(&native.AssetAccountORM{}).Where("id = ?", *a.Id).Update("icon", newIcon)
		}
	}
}

func strPtr(s string) *string { return &s }
func int32Ptr(i int32) *int32 { return &i }
func boolPtr(b bool) *bool    { return &b }

// Init 初始化数据库
func Init() {
	cdb := config.GetConfig().DB

	gormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: config.GetConfig().DB.TablePrefix,
		},
	}
	var err error

	switch cdb.Type {
	// case "mysql":
	// 	{
	// 		// refer https://github.com/go-sql-driver/mysql#dsn-data-source-name
	// 		//[username[:password]@][protocol[(address)]]/dbname[?param1=value1&...&paramN=valueN]
	// 		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
	// 			cdb.User, cdb.Password, cdb.Addr, cdb.Port, cdb.Name)

	// 		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
	// 	}
	case "postgres":
		{
			dsn := ""

			if cdb.Password != "" {
				dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d TimeZone=Asia/Shanghai",
					cdb.Addr, cdb.User, cdb.Password, cdb.Name, cdb.Port)
			} else {
				dsn = fmt.Sprintf("host=%s user=%s dbname=%s port=%d TimeZone=Asia/Shanghai",
					cdb.Addr, cdb.User, cdb.Name, cdb.Port)
			}

			db, err = gorm.Open(postgres.Open(dsn), gormConfig)
		}
	case "sqlite3":
		{
			db, err = gorm.Open(sqlite.Open(fmt.Sprintf("%s?_journal=WAL&_vacuum=incremental",
				path.Join(globals.DataDir, cdb.Name))), gormConfig)
		}
	default:
		panic(fmt.Sprintf("not supported database type: %s", cdb.Type))
	}

	if err != nil {
		panic(fmt.Sprintf("failed to connect database:%s", err.Error()))
	}

	if err := autoMigrate(); err != nil {
		panic(fmt.Sprintf("failed to migrate database:%s", err.Error()))

	}
	if err := initData(); err != nil {
		panic(fmt.Sprintf("failed to init data:%s", err.Error()))
	}
	llog.L().Info("db init success")

}

// GetDB 获取数据库
func GetDB() *gorm.DB {
	return db
}

// 迁移数据库
func autoMigrate() error {
	if err := db.AutoMigrate(
		&native.UserORM{},
		&native.AssetAccountORM{},
		&native.CategoryORM{},
		&native.TagORM{},
		&native.TransactionORM{},
		&native.RecurringTaskORM{},
		&native.BorrowLendORM{},
		&native.BorrowLendRepaymentORM{},
		&TransactionTag{},
		&RecurringTaskTag{},
	); err != nil {
		return err
	}
	migrateAssetAccountBalance()
	return createIndexes()
}

// migrateAssetAccountBalance 迁移资产账户余额数据
// 从 transactions 聚合计算 income/expense，修正 current_balance
func migrateAssetAccountBalance() {
	// 如果 income 列不存在（旧数据库），说明需要迁移
	if !db.Migrator().HasColumn(&native.AssetAccountORM{}, "income") {
		return
	}
	// 如果 initial_balance 列存在，说明是从旧版本迁移
	if !db.Migrator().HasColumn(&native.AssetAccountORM{}, "initial_balance") {
		return
	}

	llog.L().Info("migrating asset account balance data...")

	// 从 transactions 聚合计算每个账户的 income 和 expense
	// 包括：收入交易(type=2)、支出交易(type=1)、转入交易(作为收入)、转出交易(作为支出)
	db.Exec(`
		UPDATE asset_accounts SET
			income = COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 2 AND t.deleted_at IS NULL
			), 0) + COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.transfer_account_id = asset_accounts.id AND t.type = 3 AND t.deleted_at IS NULL
			), 0),
			expense = COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 1 AND t.deleted_at IS NULL
			), 0) + COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 3 AND t.deleted_at IS NULL
			), 0)
		WHERE deleted_at IS NULL
	`)

	// 修正 current_balance = initial_balance + income - expense
	db.Exec(`
		UPDATE asset_accounts SET
			current_balance = COALESCE(initial_balance, 0) + income - expense
		WHERE deleted_at IS NULL
	`)

	llog.L().Info("asset account balance migration completed")
}

// RecalculateAssetAccountBalance 重新计算所有账户的 income/expense
// 用于修复数据不一致的情况
func RecalculateAssetAccountBalance(userId string) error {
	llog.L().Info("recalculating asset account balance for user: ", userId)

	// 先将所有账户的 income 和 expense 清零
	err := db.Model(&native.AssetAccountORM{}).
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Updates(map[string]interface{}{
			"income":  0,
			"expense": 0,
		}).Error
	if err != nil {
		return err
	}

	// 计算收入交易(type=2)的 income
	err = db.Exec(`
		UPDATE asset_accounts SET
			income = COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 2 AND t.deleted_at IS NULL
			), 0)
		WHERE user_id = ? AND deleted_at IS NULL
	`, userId).Error
	if err != nil {
		return err
	}

	// 计算支出交易(type=1)的 expense
	err = db.Exec(`
		UPDATE asset_accounts SET
			expense = COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 1 AND t.deleted_at IS NULL
			), 0)
		WHERE user_id = ? AND deleted_at IS NULL
	`, userId).Error
	if err != nil {
		return err
	}

	// 计算转账转出(type=3)的 expense
	err = db.Exec(`
		UPDATE asset_accounts SET
			expense = expense + COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 3 AND t.deleted_at IS NULL
			), 0)
		WHERE user_id = ? AND deleted_at IS NULL
	`, userId).Error
	if err != nil {
		return err
	}

	// 计算转账转入(type=3)的 income
	err = db.Exec(`
		UPDATE asset_accounts SET
			income = income + COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.transfer_account_id = asset_accounts.id AND t.type = 3 AND t.deleted_at IS NULL
			), 0)
		WHERE user_id = ? AND deleted_at IS NULL
	`, userId).Error
	if err != nil {
		return err
	}

	llog.L().Info("asset account balance recalculation completed")
	return nil
}

// createIndexes 创建数据库索引
func createIndexes() error {
	indexes := []struct {
		Name  string
		Table string
		SQL   string
	}{
		// transactions 表：统计查询核心索引（user_id + record_date 范围查询）
		{"idx_transactions_user_record_date", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_user_record_date ON transactions(user_id, record_date, deleted_at)"},
		// 按类型筛选统计
		{"idx_transactions_user_type", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_user_type ON transactions(user_id, type, record_date, deleted_at)"},
		// 按分类统计关联
		{"idx_transactions_category_id", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_category_id ON transactions(category_id, user_id, deleted_at)"},
		// 按资产账户统计关联
		{"idx_transactions_asset_account_id", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_asset_account_id ON transactions(asset_account_id, user_id, deleted_at)"},
		// transaction_tags 表：标签统计关联
		{"idx_transaction_tags_tag_id", "transaction_tags",
			"CREATE INDEX IF NOT EXISTS idx_transaction_tags_tag_id ON transaction_tags(tag_id)"},
		{"idx_transaction_tags_transaction_id", "transaction_tags",
			"CREATE INDEX IF NOT EXISTS idx_transaction_tags_transaction_id ON transaction_tags(transaction_id)"},
		// recurring_task_tags 表
		{"idx_recurring_task_tags_tag_id", "recurring_task_tags",
			"CREATE INDEX IF NOT EXISTS idx_recurring_task_tags_tag_id ON recurring_task_tags(tag_id)"},
		{"idx_recurring_task_tags_task_id", "recurring_task_tags",
			"CREATE INDEX IF NOT EXISTS idx_recurring_task_tags_task_id ON recurring_task_tags(recurring_task_id)"},
		// tags 表：同一用户下「未删除」的标签名唯一。
		// 用部分索引（WHERE deleted_at IS NULL）而不是唯一约束，是为了让软删除的
		// 旧标签不挡住同名标签的重新创建；库中若已存在重名未删标签，建索引会失败并
		// 只打 warning，不影响启动。
		{"idx_tags_user_name_live", "tags",
			"CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_user_name_live ON tags(user_id, name) WHERE deleted_at IS NULL"},
	}
	for _, idx := range indexes {
		if err := db.Exec(idx.SQL).Error; err != nil {
			llog.L().Warnf("create index %s: %v", idx.Name, err)
		}
	}
	return nil
}
