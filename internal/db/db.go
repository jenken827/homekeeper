package db

import (
	"fmt"
	"path"
	"strconv"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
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
	"restaurant":             0xe532,
	"directions_car":         0xe1d7,
	"shopping_cart":          0xe59c,
	"movie":                  0xe40d,
	"local_hospital":         0xe396,
	"school":                 0xe559,
	"home":                   0xe318,
	"phone":                  0xe4a2,
	"more_horiz":             0xe402,
	"account_balance_wallet": 0xe041,
	"card_giftcard":          0xe13e,
	"trending_up":            0xe67f,
	"work":                   0xe6f2,
	"redeem":                 0xe511,
	"outbox":                 0xe462,
	"inbox":                  0xe33a,
	"send":                   0xe571,
	"call_received":          0xe12c,
}

// defaultCategory 新用户创建时自动生成的常用分类
//
// 分类不再区分收入/支出，这里是原收支两套预设合并去重后的清单。
// 「出借」「借入」是借贷模块创建交易时按名称查找的分类，必须保留。
type defaultCategory struct {
	Name          string
	IconCodePoint int
	Color         string
	SortOrder     int32
}

var defaultCategories = []defaultCategory{
	{"餐饮", 0xe532, "#FF5722", 1},
	{"交通", 0xe1d7, "#2196F3", 2},
	{"购物", 0xe59c, "#E91E63", 3},
	{"娱乐", 0xe40d, "#9C27B0", 4},
	{"医疗", 0xe396, "#F44336", 5},
	{"教育", 0xe559, "#3F51B5", 6},
	{"住房", 0xe318, "#795548", 7},
	{"通讯", 0xe4a2, "#00BCD4", 8},
	{"其他", 0xe402, "#607D8B", 9},
	{"工资", 0xe041, "#4CAF50", 10},
	{"奖金", 0xe13e, "#FF9800", 11},
	{"投资", 0xe67f, "#673AB7", 12},
	{"兼职", 0xe6f2, "#009688", 13},
	{"红包", 0xe511, "#E91E63", 14},
	{"出借", 0xe462, "#FF9800", 15},
	{"借入", 0xe33a, "#8BC34A", 16},
}

// ensureDefaultCategories 确保该用户拥有全部常用分类（按名称查重，可重复调用）
//
// 返回「名称 -> 分类 ID」，供历史数据改挂引用使用。
func ensureDefaultCategories(userId string) (map[string]uint32, error) {
	return ensureDefaultCategoriesTx(db, userId)
}

// ensureDefaultCategoriesTx 同上，但使用调用方指定的事务
//
// 先一次性取出该用户已有的分类，再补齐缺失的，避免逐个 First() 触发
// GORM 的 ErrRecordNotFound 错误日志。
func ensureDefaultCategoriesTx(tx *gorm.DB, userId string) (map[string]uint32, error) {
	var existing []entity.CategoryORM
	if err := tx.Where("user_id = ?", userId).Find(&existing).Error; err != nil {
		return nil, err
	}
	result := make(map[string]uint32, len(defaultCategories))
	for i := range existing {
		if existing[i].Name != nil && existing[i].Id != nil {
			result[*existing[i].Name] = *existing[i].Id
		}
	}

	for _, dc := range defaultCategories {
		if _, ok := result[dc.Name]; ok {
			continue
		}
		orm := &entity.CategoryORM{
			Name:      strPtr(dc.Name),
			Icon:      iconJSON(dc.IconCodePoint),
			Color:     strPtr(dc.Color),
			SortOrder: int32Ptr(dc.SortOrder),
			UserId:    &userId,
		}
		if err := tx.Create(orm).Error; err != nil {
			return nil, err
		}
		if orm.Id != nil {
			result[dc.Name] = *orm.Id
		}
	}
	return result, nil
}

// initData 初始化基础数据
func initData() error {
	// 分类改为按用户创建（见 UserCreate），此处不再播种全局数据；
	// 仅保留一次性的图标格式迁移与内置日记本补齐。
	migrateCategoryIcons()
	return EnsureBuiltinNoteNotebooks()
}

// migrateCategoryIcons 将旧版字符串格式的图标数据迁移为 JSON 格式
func migrateCategoryIcons() {
	var categories []entity.CategoryORM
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
			db.Model(&entity.CategoryORM{}).Where("id = ?", *c.Id).Update("icon", newIcon)
		}
	}
	// 同时迁移资产账户的图标
	var accounts []entity.AssetAccountORM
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
			db.Model(&entity.AssetAccountORM{}).Where("id = ?", *a.Id).Update("icon", newIcon)
		}
	}
}

func strPtr(s string) *string { return &s }
func int32Ptr(i int32) *int32 { return &i }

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

	migrateFamilyToGroup()
	if err := autoMigrate(); err != nil {
		panic(fmt.Sprintf("failed to migrate database:%s", err.Error()))

	}
	// 一次性迁移：清理软删除数据、把共享系统分类改为按用户持有，并 DROP 旧列（幂等）
	if err := migrateLegacyData(); err != nil {
		panic(fmt.Sprintf("failed to migrate legacy data:%s", err.Error()))
	}
	if err := initData(); err != nil {
		panic(fmt.Sprintf("failed to init data:%s", err.Error()))
	}
	migrateAssetAccountBalance()
	if err := createIndexes(); err != nil {
		panic(fmt.Sprintf("failed to create indexes:%s", err.Error()))
	}
	llog.L().Info("db init success")

}

// GetDB 获取数据库
func GetDB() *gorm.DB {
	return db
}

// migrateFamilyToGroup 把早期版本的 family_* 命名迁移为 group_*
//
// 保留旧库数据：表名、列名、索引名一次性改过来；新库上这些判断全部不命中。
func migrateFamilyToGroup() {
	m := db.Migrator()
	for _, r := range []struct{ old, new string }{
		{"families", "groups"},
		{"family_members", "group_members"},
	} {
		if m.HasTable(r.old) && !m.HasTable(r.new) {
			if err := m.RenameTable(r.old, r.new); err != nil {
				llog.L().Error("rename table failed", "from", r.old, "to", r.new, "err", err)
			}
		}
	}
	for _, c := range []struct{ table, old, new string }{
		{"asset_accounts", "family_id", "group_id"},
		{"inventory_items", "family_id", "group_id"},
	} {
		if m.HasTable(c.table) && m.HasColumn(c.table, c.old) && !m.HasColumn(c.table, c.new) {
			if err := m.RenameColumn(c.table, c.old, c.new); err != nil {
				llog.L().Error("rename column failed", "table", c.table, "from", c.old, "to", c.new, "err", err)
			}
		}
	}
	// 旧索引名跟着表走，先删掉；AutoMigrate / createIndexes 会按新名字重建
	for _, idx := range []string{
		"idx_families_owner",
		"idx_family_members_family",
		"idx_family_members_user",
		"idx_asset_accounts_family",
		"idx_inventory_items_family",
	} {
		if err := db.Exec("DROP INDEX IF EXISTS " + idx).Error; err != nil {
			llog.L().Error("drop legacy index failed", "index", idx, "err", err)
		}
	}
}

// 迁移数据库
func autoMigrate() error {
	return db.AutoMigrate(
		&entity.UserORM{},
		&OIDCIdentity{},
		&PfmBinding{},
		&entity.GroupORM{},
		&entity.GroupMemberORM{},
		&entity.AssetAccountORM{},
		&entity.CategoryORM{},
		&entity.TagORM{},
		&entity.TransactionORM{},
		&entity.RecurringTaskORM{},
		&entity.DealEntryORM{},
		&entity.DealSettlementORM{},
		&entity.DealAllocationORM{},
		&TransactionTag{},
		&RecurringTaskTag{},
		&McpToken{},
		&entity.ReceiptORM{},
		&entity.LineItemORM{},
		&entity.InventoryItemORM{},
		&entity.InventoryLotORM{},
		&entity.InventoryLedgerORM{},
		&AppSetting{},
		&entity.AttachmentORM{},
		&entity.NoteNotebookORM{},
		&entity.NoteEntryORM{},
		&entity.LocationPointORM{},
		&NoteEntryAttachment{},
		&entity.AgentConversationORM{},
		&entity.AgentMessageORM{},
		&TransactionAttachment{},
		&ReceiptAttachment{},
		&InventoryItemAttachment{},
		&AgentMessageAttachment{},
	)
}

// 曾使用软删除的业务表（按子表 -> 主表顺序，避免留下悬挂引用）
//
// 旧的 borrow_lends / borrow_lend_repayments 不在这里：它们整体迁移到往来三表后会被 DROP，
// 见 migrateBorrowLendToDeal。
var softDeleteModels = []struct {
	table string
	model any
}{
	{"transactions", &entity.TransactionORM{}},
	{"recurring_tasks", &entity.RecurringTaskORM{}},
	{"tags", &entity.TagORM{}},
	{"categories", &entity.CategoryORM{}},
	{"asset_accounts", &entity.AssetAccountORM{}},
}

// 旧版软删除遗留的索引：DROP COLUMN 前必须先删掉
// （SQLite 不允许删除被索引引用的列，PostgreSQL 会级联删除但显式删更清晰）
var legacyIndexes = []string{
	"idx_transactions_user_record_date",
	"idx_transactions_user_type",
	"idx_transactions_category_id",
	"idx_transactions_asset_account_id",
	"idx_tags_user_name_live",
}

// migrateLegacyData 一次性迁移入口（幂等）
//
// 分两段：软删除/系统分类 -> 硬删除/按用户分类；旧「借还」两表 -> 往来三表。
func migrateLegacyData() error {
	if err := migrateSoftDeleteAndCategories(); err != nil {
		return err
	}
	if err := migrateBorrowLendToDeal(); err != nil {
		return err
	}
	if err := MigrateSettlementDealAccount(); err != nil {
		return err
	}
	return migrateAccountTypeDefault()
}

// migrateAccountTypeDefault 把 asset_accounts.account_type 为 NULL 的历史行补成 NORMAL(1)
//
// account_type 是 proto3 optional 字段：NULL 在服务端读出来就是「未设置」，
// proto 默认值会退化成 ACCOUNT_TYPE_UNSPECIFIED(0)，而前端下拉框只列了
// NORMAL/DEAL，拿到 0 会直接触发 DropdownButton 断言崩溃。这里做一次幂等回填，
// 语义与 AssetAccountCreate 的默认值一致（NULL 本来就按 NORMAL 处理）。
func migrateAccountTypeDefault() error {
	if !db.Migrator().HasColumn(&entity.AssetAccountORM{}, "account_type") {
		return nil
	}
	res := db.Exec("UPDATE asset_accounts SET account_type = ? WHERE account_type IS NULL",
		int32(native.AccountType_NORMAL))
	if res.Error != nil {
		return fmt.Errorf("backfill asset_accounts.account_type: %w", res.Error)
	}
	if res.RowsAffected > 0 {
		llog.L().Infof("backfilled %d asset_accounts.account_type = NORMAL", res.RowsAffected)
	}
	return nil
}

// migrateSoftDeleteAndCategories 从「软删除 + 全局系统分类」的旧结构迁移到新结构
//
// 做三件事（幂等：旧列都不存在时直接返回）：
//  1. 丢弃所有 deleted_at 非空的行 —— 旧版软删除时已同步反向调整过余额，
//     让它们重新出现在查询里会导致账目与余额不一致；
//  2. 把 is_system = true 的全局共享分类改为每个用户各持一份，并把流水/周期性任务
//     的 category_id 改挂到该用户自己的同名分类上，最后删掉旧共享分类；
//  3. DROP 掉 type / is_system / deleted_at 这些已废弃的列。
func migrateSoftDeleteAndCategories() error {
	hasLegacy := db.Migrator().HasColumn(&entity.CategoryORM{}, "deleted_at") ||
		db.Migrator().HasColumn(&entity.CategoryORM{}, "is_system") ||
		db.Migrator().HasColumn(&entity.CategoryORM{}, "type") ||
		db.Migrator().HasColumn(&entity.TransactionORM{}, "deleted_at")
	if !hasLegacy {
		return nil
	}
	llog.L().Info("migrating legacy data: soft delete -> hard delete, system categories -> per-user")

	// 1) 先删索引（必须在 DROP COLUMN 之前）
	for _, name := range legacyIndexes {
		if err := db.Exec("DROP INDEX IF EXISTS " + name).Error; err != nil {
			llog.L().Warnf("drop legacy index %s: %v", name, err)
		}
	}

	// 2) 丢弃软删除的行
	for _, m := range softDeleteModels {
		if !db.Migrator().HasColumn(m.model, "deleted_at") {
			continue
		}
		res := db.Exec("DELETE FROM " + m.table + " WHERE deleted_at IS NOT NULL")
		if res.Error != nil {
			return fmt.Errorf("purge soft-deleted rows of %s: %w", m.table, res.Error)
		}
		llog.L().Infof("purged %d soft-deleted rows from %s", res.RowsAffected, m.table)
	}

	// 3) 清理关联表里的悬挂引用
	orphanCleanup := []string{
		"DELETE FROM transaction_tags WHERE transaction_id NOT IN (SELECT id FROM transactions)",
		"DELETE FROM recurring_task_tags WHERE recurring_task_id NOT IN (SELECT id FROM recurring_tasks)",
	}
	for _, sql := range orphanCleanup {
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("clean orphan rows: %w", err)
		}
	}

	// 4) 系统分类改为按用户持有
	if err := migrateSystemCategories(); err != nil {
		return err
	}

	// 5) DROP 已废弃的列
	//
	// 用裸 SQL 而不是 Migrator().DropColumn：glebarez/sqlite 的 DropColumn 走
	// recreateTable，在纯 Go 驱动上会静默不生效（实测返回 nil 但列还在）。
	// SQLite 3.35+ / PostgreSQL 都支持 ALTER TABLE ... DROP COLUMN。
	dropColumns := []struct {
		table  string
		column string
	}{
		{"categories", "type"},
		{"categories", "is_system"},
		{"categories", "deleted_at"},
		{"transactions", "deleted_at"},
		{"tags", "deleted_at"},
		{"asset_accounts", "deleted_at"},
		{"recurring_tasks", "deleted_at"},
	}
	for _, c := range dropColumns {
		model := modelForTable(c.table)
		if model == nil || !db.Migrator().HasColumn(model, c.column) {
			continue
		}
		if err := db.Exec("ALTER TABLE " + c.table + " DROP COLUMN " + c.column).Error; err != nil {
			// 列留着不影响运行（GORM 已不认识它），不让服务起不来
			llog.L().Warnf("drop legacy column %s.%s: %v", c.table, c.column, err)
			continue
		}
		llog.L().Infof("dropped legacy column %s.%s", c.table, c.column)
	}
	llog.L().Info("legacy data migration completed")
	return nil
}

// modelForTable 返回表名对应的 ORM 模型（用于 HasColumn 判断）
func modelForTable(table string) any {
	for _, m := range softDeleteModels {
		if m.table == table {
			return m.model
		}
	}
	return nil
}

// migrateSystemCategories 把全局共享的系统分类（is_system = true）改为每个用户各持一份
func migrateSystemCategories() error {
	if !db.Migrator().HasColumn(&entity.CategoryORM{}, "is_system") {
		return nil
	}
	var sysCats []entity.CategoryORM
	if err := db.Where("is_system = ?", true).Find(&sysCats).Error; err != nil {
		return err
	}
	if len(sysCats) == 0 {
		return nil
	}

	var users []entity.UserORM
	if err := db.Find(&users).Error; err != nil {
		return err
	}
	for _, u := range users {
		if u.Id == nil {
			continue
		}
		uid := strconv.FormatUint(uint64(*u.Id), 10)
		nameToId, err := ensureDefaultCategories(uid)
		if err != nil {
			return err
		}
		for _, sc := range sysCats {
			if sc.Id == nil || sc.Name == nil {
				continue
			}
			newId, ok := nameToId[*sc.Name]
			if !ok {
				continue
			}
			if err := db.Model(&entity.TransactionORM{}).
				Where("user_id = ? AND category_id = ?", uid, *sc.Id).
				Update("category_id", newId).Error; err != nil {
				return err
			}
			if err := db.Model(&entity.RecurringTaskORM{}).
				Where("user_id = ? AND category_id = ?", uid, *sc.Id).
				Update("category_id", newId).Error; err != nil {
				return err
			}
		}
	}

	// 旧共享分类已无引用，删除
	if err := db.Where("is_system = ?", true).Delete(&entity.CategoryORM{}).Error; err != nil {
		return err
	}
	llog.L().Infof("migrated %d system categories to %d users", len(sysCats), len(users))
	return nil
}

// migrateAssetAccountBalance 迁移资产账户余额数据
// 从 transactions 聚合计算 income/expense，修正 current_balance
func migrateAssetAccountBalance() {
	// 如果 income 列不存在（旧数据库），说明需要迁移
	if !db.Migrator().HasColumn(&entity.AssetAccountORM{}, "income") {
		return
	}
	// 如果 initial_balance 列存在，说明是从旧版本迁移
	if !db.Migrator().HasColumn(&entity.AssetAccountORM{}, "initial_balance") {
		return
	}

	llog.L().Info("migrating asset account balance data...")

	// 从 transactions 聚合计算每个账户的 income 和 expense
	// 包括：收入交易(type=2)、支出交易(type=1)、转入交易(作为收入)、转出交易(作为支出)
	db.Exec(`
		UPDATE asset_accounts SET
			income = COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 2
			), 0) + COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.transfer_account_id = asset_accounts.id AND t.type = 3
			), 0),
			expense = COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 1
			), 0) + COALESCE((
				SELECT SUM(t.amount) FROM transactions t
				WHERE t.asset_account_id = asset_accounts.id AND t.type = 3
			), 0)
	`)

	// 修正 current_balance = initial_balance + income - expense
	db.Exec(`
		UPDATE asset_accounts SET
			current_balance = COALESCE(initial_balance, 0) + income - expense
	`)

	llog.L().Info("asset account balance migration completed")
}

// RecalculateAssetAccountBalance 重新计算所有账户的 income/expense
// 用于修复数据不一致的情况
func RecalculateAssetAccountBalance(userId string) error {
	return recalcAssetAccountBalance("user_id = ? AND COALESCE(group_id, 0) = 0", userId)
}

// RecalculateAssetAccountBalanceGroup 重算某个群组共享账户的 income/expense
func RecalculateAssetAccountBalanceGroup(groupId uint32) error {
	return recalcAssetAccountBalance("group_id = ?", groupId)
}

func recalcAssetAccountBalance(where string, arg any) error {
	llog.L().Info("recalculating asset account balance, scope: ", where)

	// 先将范围内账户的 income 和 expense 清零
	err := db.Model(&entity.AssetAccountORM{}).
		Where(where, arg).
		Updates(map[string]interface{}{
			"income":  0,
			"expense": 0,
		}).Error
	if err != nil {
		return err
	}

	statements := []string{
		`UPDATE asset_accounts SET income = COALESCE((
			SELECT SUM(t.amount) FROM transactions t
			WHERE t.asset_account_id = asset_accounts.id AND t.type = 2
		), 0) WHERE ` + where,
		`UPDATE asset_accounts SET expense = COALESCE((
			SELECT SUM(t.amount) FROM transactions t
			WHERE t.asset_account_id = asset_accounts.id AND t.type = 1
		), 0) WHERE ` + where,
		`UPDATE asset_accounts SET expense = expense + COALESCE((
			SELECT SUM(t.amount) FROM transactions t
			WHERE t.asset_account_id = asset_accounts.id AND t.type = 3
		), 0) WHERE ` + where,
		`UPDATE asset_accounts SET income = income + COALESCE((
			SELECT SUM(t.amount) FROM transactions t
			WHERE t.transfer_account_id = asset_accounts.id AND t.type = 3
		), 0) WHERE ` + where,
	}
	for _, sql := range statements {
		if err := db.Exec(sql, arg).Error; err != nil {
			return err
		}
	}

	llog.L().Info("asset account balance recalculation completed")
	return nil
}

// createIndexes 创建数据库索引
func createIndexes() error {
	if err := ensureOIDCIdentityUserIssuerIndex(); err != nil {
		return err
	}
	indexes := []struct {
		Name  string
		Table string
		SQL   string
	}{
		// transactions 表：统计查询核心索引（user_id + record_date 范围查询）
		{"idx_transactions_user_record_date", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_user_record_date ON transactions(user_id, record_date)"},
		// 按类型筛选统计
		{"idx_transactions_user_type", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_user_type ON transactions(user_id, type, record_date)"},
		// 按分类统计关联
		{"idx_transactions_category_id", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_category_id ON transactions(category_id, user_id)"},
		// 按资产账户统计关联
		{"idx_transactions_asset_account_id", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_asset_account_id ON transactions(asset_account_id, user_id)"},
		// 群组共享：按账户归属筛流水（转入方也要能查）
		{"idx_transactions_transfer_account", "transactions",
			"CREATE INDEX IF NOT EXISTS idx_transactions_transfer_account ON transactions(transfer_account_id)"},
		{"idx_asset_accounts_group", "asset_accounts",
			"CREATE INDEX IF NOT EXISTS idx_asset_accounts_group ON asset_accounts(group_id)"},
		{"idx_inventory_items_group", "inventory_items",
			"CREATE INDEX IF NOT EXISTS idx_inventory_items_group ON inventory_items(group_id)"},
		// categories 表：列表按用户查询并按 sort_order 排序
		{"idx_categories_user_sort", "categories",
			"CREATE INDEX IF NOT EXISTS idx_categories_user_sort ON categories(user_id, sort_order)"},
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
		// tags 表：同一用户下标签名唯一（已无软删除，直接建全量唯一索引）
		{"idx_tags_user_name", "tags",
			"CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_user_name ON tags(user_id, name)"},
		// deal_entries 表：按用户 + 方向 + 发生日期查未结清事项与汇总
		{"idx_deal_entries_user_direction", "deal_entries",
			"CREATE INDEX IF NOT EXISTS idx_deal_entries_user_direction ON deal_entries(user_id, direction, record_date)"},
		// 由交易反查镜像的往来事项 / 结算单
		{"idx_deal_entries_transaction", "deal_entries",
			"CREATE INDEX IF NOT EXISTS idx_deal_entries_transaction ON deal_entries(transaction_id)"},
		{"idx_deal_settlements_principal_transaction", "deal_settlements",
			"CREATE INDEX IF NOT EXISTS idx_deal_settlements_principal_transaction ON deal_settlements(principal_transaction_id)"},
		// deal_settlements 表
		{"idx_deal_settlements_user", "deal_settlements",
			"CREATE INDEX IF NOT EXISTS idx_deal_settlements_user ON deal_settlements(user_id, record_date)"},
		// deal_allocations 表：按结算单 / 按事项统计核销额
		{"idx_deal_allocations_settlement", "deal_allocations",
			"CREATE INDEX IF NOT EXISTS idx_deal_allocations_settlement ON deal_allocations(settlement_id)"},
		{"idx_deal_allocations_entry", "deal_allocations",
			"CREATE INDEX IF NOT EXISTS idx_deal_allocations_entry ON deal_allocations(entry_id)"},
		// location_points：轨迹按用户 + 时间范围查询，以及弱网重传幂等
		{"idx_location_points_user_time", "location_points",
			"CREATE INDEX IF NOT EXISTS idx_location_points_user_time ON location_points(user_id, captured_at)"},
		{"idx_location_points_user_device_time", "location_points",
			"CREATE INDEX IF NOT EXISTS idx_location_points_user_device_time ON location_points(user_id, device_id, captured_at)"},
		{"idx_location_points_user_client", "location_points",
			"CREATE UNIQUE INDEX IF NOT EXISTS idx_location_points_user_client ON location_points(user_id, client_point_id)"},
	}
	for _, idx := range indexes {
		if err := db.Exec(idx.SQL).Error; err != nil {
			llog.L().Warnf("create index %s: %v", idx.Name, err)
		}
	}
	return nil
}
