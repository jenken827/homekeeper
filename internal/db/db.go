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

// initData 初始化系统预设数据
func initData() error {
	// 初始化资产账户
	assetAccounts := []native.AssetAccountORM{
		{Name: strPtr("微信零钱"), Type: int32Ptr(int32(native.AssetAccountType_DIGITAL_WALLET)), Icon: strPtr("wechat"), Color: strPtr("#07C160"), SortOrder: int32Ptr(1), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("支付宝"), Type: int32Ptr(int32(native.AssetAccountType_DIGITAL_WALLET)), Icon: strPtr("alipay"), Color: strPtr("#1677FF"), SortOrder: int32Ptr(2), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("现金"), Type: int32Ptr(int32(native.AssetAccountType_CASH)), Icon: strPtr("money"), Color: strPtr("#FF9800"), SortOrder: int32Ptr(3), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("其他"), Type: int32Ptr(int32(native.AssetAccountType_OTHER)), Icon: strPtr("more"), Color: strPtr("#9E9E9E"), SortOrder: int32Ptr(4), IsSystem: boolPtr(true), UserId: strPtr("")},
	}
	for _, a := range assetAccounts {
		var count int64
		db.Model(&native.AssetAccountORM{}).Where("name = ? AND is_system = ?", *a.Name, true).Count(&count)
		if count == 0 {
			if err := db.Create(&a).Error; err != nil {
				return err
			}
		}
	}

	// 初始化支出分类
	expenseCategories := []native.CategoryORM{
		{Name: strPtr("餐饮"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("restaurant"), Color: strPtr("#FF5722"), SortOrder: int32Ptr(1), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("交通"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("directions_car"), Color: strPtr("#2196F3"), SortOrder: int32Ptr(2), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("购物"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("shopping_cart"), Color: strPtr("#E91E63"), SortOrder: int32Ptr(3), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("娱乐"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("movie"), Color: strPtr("#9C27B0"), SortOrder: int32Ptr(4), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("医疗"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("local_hospital"), Color: strPtr("#F44336"), SortOrder: int32Ptr(5), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("教育"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("school"), Color: strPtr("#3F51B5"), SortOrder: int32Ptr(6), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("住房"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("home"), Color: strPtr("#795548"), SortOrder: int32Ptr(7), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("通讯"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("phone"), Color: strPtr("#00BCD4"), SortOrder: int32Ptr(8), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("其他"), Type: int32Ptr(int32(native.TransactionType_EXPENSE)), Icon: strPtr("more_horiz"), Color: strPtr("#607D8B"), SortOrder: int32Ptr(9), IsSystem: boolPtr(true), UserId: strPtr("")},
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
		{Name: strPtr("工资"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: strPtr("account_balance_wallet"), Color: strPtr("#4CAF50"), SortOrder: int32Ptr(1), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("奖金"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: strPtr("card_giftcard"), Color: strPtr("#FF9800"), SortOrder: int32Ptr(2), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("投资"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: strPtr("trending_up"), Color: strPtr("#673AB7"), SortOrder: int32Ptr(3), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("兼职"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: strPtr("work"), Color: strPtr("#009688"), SortOrder: int32Ptr(4), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("红包"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: strPtr("redeem"), Color: strPtr("#E91E63"), SortOrder: int32Ptr(5), IsSystem: boolPtr(true), UserId: strPtr("")},
		{Name: strPtr("其他"), Type: int32Ptr(int32(native.TransactionType_INCOME)), Icon: strPtr("more_horiz"), Color: strPtr("#607D8B"), SortOrder: int32Ptr(6), IsSystem: boolPtr(true), UserId: strPtr("")},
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

	return nil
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
		&native.AssetAccountORM{},
		&native.CategoryORM{},
		&native.TagORM{},
		&native.TransactionORM{},
		&native.RecurringTaskORM{},
		&TransactionTag{},
	); err != nil {
		return err
	}
	return createIndexes()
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
	}
	for _, idx := range indexes {
		if err := db.Exec(idx.SQL).Error; err != nil {
			llog.L().Warnf("create index %s: %v", idx.Name, err)
		}
	}
	return nil
}
