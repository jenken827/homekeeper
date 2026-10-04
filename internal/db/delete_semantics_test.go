package db

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func mustDate() time.Time { return time.Date(2026, 10, 2, 0, 0, 0, 0, time.Local) }

func setupVerifyDB(t *testing.T) {
	t.Helper()
	// 每个用例一个独立的内存库，避免相互串数据
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	g, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	db = g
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
		t.Fatal(err)
	}
	if err := createIndexes(); err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }

func countRows(t *testing.T, model any) int64 {
	t.Helper()
	var n int64
	if err := db.Model(model).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// ---------- 标签硬删除 ----------

func TestVerifyTagDelete(t *testing.T) {
	setupVerifyDB(t)
	const uid = "u1"

	tag := &native.TagORM{Name: ptr("旅游"), UserId: ptr(uid), UsageCount: ptr(uint32(2))}
	if err := TagCreate(tag); err != nil {
		t.Fatal(err)
	}
	tx := &native.TransactionORM{Amount: ptr(int64(100)), Type: ptr(int32(1)), UserId: ptr(uid), RecordDate: ptr(mustDate())}
	if err := db.Create(tx).Error; err != nil {
		t.Fatal(err)
	}
	task := &native.RecurringTaskORM{Name: ptr("房租"), UserId: ptr(uid), Amount: ptr(int64(1)), Type: ptr(int32(1))}
	if err := db.Create(task).Error; err != nil {
		t.Fatal(err)
	}
	db.Create(&TransactionTag{TransactionId: *tx.Id, TagId: *tag.Id})
	db.Create(&RecurringTaskTag{RecurringTaskId: *task.Id, TagId: *tag.Id})

	// 塞一个统计缓存，验证删除后会失效
	setCache(cacheKey(uid, "summary", 2026, 10), "stale")

	if err := TagDelete(*tag.Id, uid); err != nil {
		t.Fatal(err)
	}

	if n := countRows(t, &TransactionTag{}); n != 0 {
		t.Errorf("transaction_tags 未清理, 剩 %d 行", n)
	}
	if n := countRows(t, &RecurringTaskTag{}); n != 0 {
		t.Errorf("recurring_task_tags 未清理, 剩 %d 行", n)
	}
	// 硬删除：标签本体不应再存在
	var got native.TagORM
	if err := db.First(&got, *tag.Id).Error; err == nil {
		t.Error("标签未被硬删除")
	}
	if n := countRows(t, &native.TransactionORM{}); n != 1 {
		t.Errorf("流水被误删, 剩 %d 行", n)
	}
	if _, ok := getCache(cacheKey(uid, "summary", 2026, 10)); ok {
		t.Error("统计缓存未失效")
	}
	// 硬删除后可以重新创建同名标签
	if err := TagCreate(&native.TagORM{Name: ptr("旅游"), UserId: ptr(uid), UsageCount: ptr(uint32(0))}); err != nil {
		t.Errorf("重建同名标签失败: %v", err)
	}
	// 同用户下标签名必须唯一
	if err := TagCreate(&native.TagORM{Name: ptr("旅游"), UserId: ptr(uid), UsageCount: ptr(uint32(0))}); err == nil {
		t.Error("(user_id,name) 唯一索引未生效：插入了重复标签")
	}
	// 其他用户不受影响
	if err := TagCreate(&native.TagORM{Name: ptr("旅游"), UserId: ptr("u2"), UsageCount: ptr(uint32(0))}); err != nil {
		t.Errorf("其他用户建同名标签失败: %v", err)
	}
}

// 传错 userId 时不得删除他人的标签或清理其关联数据
func TestVerifyTagDeleteRejectsOtherUser(t *testing.T) {
	setupVerifyDB(t)

	tag := &native.TagORM{Name: ptr("旅游"), UserId: ptr("u1"), UsageCount: ptr(uint32(1))}
	if err := TagCreate(tag); err != nil {
		t.Fatal(err)
	}
	tx := &native.TransactionORM{Amount: ptr(int64(100)), Type: ptr(int32(1)), UserId: ptr("u1"), RecordDate: ptr(mustDate())}
	if err := db.Create(tx).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&TransactionTag{TransactionId: *tx.Id, TagId: *tag.Id}).Error; err != nil {
		t.Fatal(err)
	}

	if err := TagDelete(*tag.Id, "u2"); err == nil {
		t.Error("他人 userId 删除标签应当报错")
	}
	if n := countRows(t, &TransactionTag{}); n != 1 {
		t.Errorf("他人 userId 调用后关联被误删, 剩 %d 行", n)
	}
	var got native.TagORM
	if err := db.First(&got, *tag.Id).Error; err != nil {
		t.Errorf("标签被误删: %v", err)
	}
}

// ---------- 分类硬删除 ----------

func TestVerifyCategoryDelete(t *testing.T) {
	setupVerifyDB(t)
	const uid = "u1"

	cat := &native.CategoryORM{Name: ptr("餐饮"), UserId: ptr(uid)}
	if err := CategoryCreate(cat); err != nil {
		t.Fatal(err)
	}
	tx := &native.TransactionORM{Amount: ptr(int64(50)), Type: ptr(int32(1)), UserId: ptr(uid), CategoryId: cat.Id, RecordDate: ptr(mustDate())}
	if err := db.Create(tx).Error; err != nil {
		t.Fatal(err)
	}
	task := &native.RecurringTaskORM{Name: ptr("午饭"), UserId: ptr(uid), CategoryId: cat.Id, Amount: ptr(int64(1)), Type: ptr(int32(1))}
	if err := db.Create(task).Error; err != nil {
		t.Fatal(err)
	}
	// 其他用户引用同一 category_id（历史遗留的异常数据）不应被牵连
	other := &native.TransactionORM{Amount: ptr(int64(7)), Type: ptr(int32(1)), UserId: ptr("u2"), CategoryId: cat.Id, RecordDate: ptr(mustDate())}
	db.Create(other)

	setCache(cacheKey(uid, "batch", 2026, 10), "stale")

	if err := CategoryDelete(*cat.Id, uid); err != nil {
		t.Fatal(err)
	}

	var got native.TransactionORM
	db.First(&got, *tx.Id)
	if got.CategoryId != nil {
		t.Errorf("流水的 category_id 未置空: %v", *got.CategoryId)
	}
	var gotTask native.RecurringTaskORM
	db.First(&gotTask, *task.Id)
	if gotTask.CategoryId != nil {
		t.Errorf("周期性任务的 category_id 未置空: %v", *gotTask.CategoryId)
	}
	var gotOther native.TransactionORM
	db.First(&gotOther, *other.Id)
	if gotOther.CategoryId == nil || *gotOther.CategoryId != *cat.Id {
		t.Error("其他用户的流水被误改")
	}
	// 硬删除：分类本体不应再存在
	var gotCat native.CategoryORM
	if err := db.First(&gotCat, *cat.Id).Error; err == nil {
		t.Error("分类未被硬删除")
	}
	if _, ok := getCache(cacheKey(uid, "batch", 2026, 10)); ok {
		t.Error("统计缓存未失效")
	}
}

// 他人 userId 删除分类应当报错，且不得清空引用
func TestVerifyCategoryDeleteRejectsOtherUser(t *testing.T) {
	setupVerifyDB(t)

	cat := &native.CategoryORM{Name: ptr("餐饮"), UserId: ptr("u1")}
	if err := CategoryCreate(cat); err != nil {
		t.Fatal(err)
	}
	tx := &native.TransactionORM{Amount: ptr(int64(50)), Type: ptr(int32(1)), UserId: ptr("u1"), CategoryId: cat.Id, RecordDate: ptr(mustDate())}
	if err := db.Create(tx).Error; err != nil {
		t.Fatal(err)
	}

	if err := CategoryDelete(*cat.Id, "u2"); err == nil {
		t.Error("他人 userId 删除分类应当报错")
	}
	var got native.TransactionORM
	db.First(&got, *tx.Id)
	if got.CategoryId == nil || *got.CategoryId != *cat.Id {
		t.Error("删除失败后，流水的 category_id 被误清空")
	}
	var gotCat native.CategoryORM
	if err := db.First(&gotCat, *cat.Id).Error; err != nil {
		t.Errorf("分类被误删: %v", err)
	}
}

// ---------- 按用户生成常用分类 ----------

func TestEnsureDefaultCategories(t *testing.T) {
	setupVerifyDB(t)

	created, err := ensureDefaultCategories("u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != len(defaultCategories) {
		t.Errorf("期望 %d 个常用分类, 实际 %d", len(defaultCategories), len(created))
	}
	want := int64(len(defaultCategories))
	if n := countRows(t, &native.CategoryORM{}); n != want {
		t.Errorf("u1 分类数 = %d, 期望 %d", n, want)
	}

	// 幂等：重复调用不产生重复分类
	if _, err := ensureDefaultCategories("u1"); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, &native.CategoryORM{}); n != want {
		t.Errorf("重复调用后 u1 分类数 = %d, 期望 %d", n, want)
	}

	// 用户之间互相隔离
	if _, err := ensureDefaultCategories("u2"); err != nil {
		t.Fatal(err)
	}
	var u1Count int64
	db.Model(&native.CategoryORM{}).Where("user_id = ?", "u1").Count(&u1Count)
	if u1Count != want {
		t.Errorf("u2 生成分类后 u1 分类数被影响: %d", u1Count)
	}
	// 借贷模块依赖的两个分类必须存在
	for _, name := range []string{"出借", "借入"} {
		if _, ok := created[name]; !ok {
			t.Errorf("常用分类缺少 %q（借贷模块依赖）", name)
		}
	}
}

func TestUserCreateCreatesDefaultCategories(t *testing.T) {
	setupVerifyDB(t)

	u := &native.UserORM{Username: ptr("alice")}
	if err := UserCreate(u); err != nil {
		t.Fatal(err)
	}
	if u.Id == nil {
		t.Fatal("用户创建后没有 id")
	}
	uid := strconv.FormatUint(uint64(*u.Id), 10)
	var n int64
	db.Model(&native.CategoryORM{}).Where("user_id = ?", uid).Count(&n)
	if n != int64(len(defaultCategories)) {
		t.Errorf("新用户分类数 = %d, 期望 %d", n, len(defaultCategories))
	}
}

// ---------- 旧库迁移 ----------

// legacyColumns 给新结构补回已废弃的列，模拟旧库
var legacyColumns = []string{
	"ALTER TABLE categories ADD COLUMN type integer",
	"ALTER TABLE categories ADD COLUMN is_system numeric",
	"ALTER TABLE categories ADD COLUMN deleted_at datetime",
	"ALTER TABLE transactions ADD COLUMN deleted_at datetime",
	"ALTER TABLE tags ADD COLUMN deleted_at datetime",
	"ALTER TABLE asset_accounts ADD COLUMN deleted_at datetime",
	"ALTER TABLE recurring_tasks ADD COLUMN deleted_at datetime",
	"ALTER TABLE borrow_lends ADD COLUMN deleted_at datetime",
	"ALTER TABLE borrow_lend_repayments ADD COLUMN deleted_at datetime",
}

func TestMigrateLegacyData(t *testing.T) {
	setupVerifyDB(t)

	for _, sql := range legacyColumns {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatalf("准备旧库结构失败 (%s): %v", sql, err)
		}
	}

	// 一个用户
	u := &native.UserORM{Username: ptr("alice")}
	if err := db.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	uid := strconv.FormatUint(uint64(*u.Id), 10)

	// 旧的全局共享系统分类（user_id 为空、is_system = 1）
	if err := db.Exec(`INSERT INTO categories (name, type, icon, color, sort_order, is_system, user_id)
		VALUES ('餐饮', 1, NULL, NULL, 1, 1, '')`).Error; err != nil {
		t.Fatal(err)
	}
	var sysCatId uint32
	if err := db.Raw("SELECT id FROM categories WHERE is_system = 1 LIMIT 1").Scan(&sysCatId).Error; err != nil {
		t.Fatal(err)
	}

	// 引用该共享分类的流水 + 周期性任务
	if err := db.Exec(`INSERT INTO transactions (amount, type, category_id, user_id, record_date)
		VALUES (100, 1, ?, ?, '2026-10-02 00:00:00')`, sysCatId, uid).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO recurring_tasks (name, amount, type, category_id, user_id)
		VALUES ('午饭', 1, 1, ?, ?)`, sysCatId, uid).Error; err != nil {
		t.Fatal(err)
	}

	// 软删除的行（迁移后应被丢弃）
	if err := db.Exec(`INSERT INTO transactions (amount, type, user_id, record_date, deleted_at)
		VALUES (999, 1, ?, '2026-10-02 00:00:00', '2026-10-03 00:00:00')`, uid).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO tags (name, user_id, usage_count, deleted_at)
		VALUES ('旧标签', ?, 0, '2026-10-03 00:00:00')`, uid).Error; err != nil {
		t.Fatal(err)
	}
	// 指向被软删流水的关联行（迁移后应作为孤儿被清理）
	var deadTxId uint32
	if err := db.Raw("SELECT id FROM transactions WHERE deleted_at IS NOT NULL LIMIT 1").Scan(&deadTxId).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO tags (name, user_id, usage_count) VALUES ('在用标签', ?, 0)`, uid).Error; err != nil {
		t.Fatal(err)
	}
	var liveTagId uint32
	if err := db.Raw("SELECT id FROM tags WHERE deleted_at IS NULL LIMIT 1").Scan(&liveTagId).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO transaction_tags (transaction_id, tag_id) VALUES (?, ?)`, deadTxId, liveTagId).Error; err != nil {
		t.Fatal(err)
	}

	// 执行迁移
	if err := migrateLegacyData(); err != nil {
		t.Fatalf("migrateLegacyData 失败: %v", err)
	}

	// 1) 软删除行被丢弃
	var deadCount int64
	db.Raw("SELECT COUNT(*) FROM transactions WHERE amount = 999").Scan(&deadCount)
	if deadCount != 0 {
		t.Error("软删除的流水未被丢弃")
	}
	var deadTagCount int64
	db.Raw("SELECT COUNT(*) FROM tags WHERE name = '旧标签'").Scan(&deadTagCount)
	if deadTagCount != 0 {
		t.Error("软删除的标签未被丢弃")
	}
	// 孤儿关联被清理
	var orphanCount int64
	db.Raw("SELECT COUNT(*) FROM transaction_tags WHERE transaction_id = ?", deadTxId).Scan(&orphanCount)
	if orphanCount != 0 {
		t.Error("悬挂的 transaction_tags 未被清理")
	}

	// 2) 旧的共享系统分类被删除，且引用改挂到用户自己的同名分类
	var sysCount int64
	db.Raw("SELECT COUNT(*) FROM categories WHERE user_id = ''").Scan(&sysCount)
	if sysCount != 0 {
		t.Errorf("旧共享系统分类未被删除, 剩 %d 行", sysCount)
	}
	var newCatId uint32
	db.Raw("SELECT id FROM categories WHERE user_id = ? AND name = '餐饮'", uid).Scan(&newCatId)
	if newCatId == 0 {
		t.Fatal("用户未获得自己的「餐饮」分类")
	}
	if newCatId == sysCatId {
		t.Error("分类引用仍指向旧的共享分类")
	}
	var txCatId uint32
	db.Raw("SELECT category_id FROM transactions WHERE amount = 100").Scan(&txCatId)
	if txCatId != newCatId {
		t.Errorf("流水未改挂到用户自己的分类: got %d want %d", txCatId, newCatId)
	}
	var taskCatId uint32
	db.Raw("SELECT category_id FROM recurring_tasks WHERE name = '午饭'").Scan(&taskCatId)
	if taskCatId != newCatId {
		t.Errorf("周期性任务未改挂到用户自己的分类: got %d want %d", taskCatId, newCatId)
	}
	// 用户拿到完整的一份常用分类
	var userCatCount int64
	db.Model(&native.CategoryORM{}).Where("user_id = ?", uid).Count(&userCatCount)
	if userCatCount != int64(len(defaultCategories)) {
		t.Errorf("迁移后用户分类数 = %d, 期望 %d", userCatCount, len(defaultCategories))
	}

	// 3) 废弃列已 DROP
	gone := []struct {
		model  any
		column string
	}{
		{&native.CategoryORM{}, "type"},
		{&native.CategoryORM{}, "is_system"},
		{&native.CategoryORM{}, "deleted_at"},
		{&native.TransactionORM{}, "deleted_at"},
		{&native.TagORM{}, "deleted_at"},
		{&native.AssetAccountORM{}, "deleted_at"},
		{&native.RecurringTaskORM{}, "deleted_at"},
		{&native.BorrowLendORM{}, "deleted_at"},
		{&native.BorrowLendRepaymentORM{}, "deleted_at"},
	}
	for _, g := range gone {
		if db.Migrator().HasColumn(g.model, g.column) {
			t.Errorf("废弃列 %s 未被 DROP", g.column)
		}
	}

	// 4) 迁移可重复执行（幂等）
	if err := migrateLegacyData(); err != nil {
		t.Errorf("重复执行迁移失败: %v", err)
	}
}
