package db

import (
	"fmt"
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
		&native.CategoryORM{}, &native.TagORM{}, &native.TransactionORM{},
		&native.RecurringTaskORM{}, &TransactionTag{}, &RecurringTaskTag{},
	); err != nil {
		t.Fatal(err)
	}
	if err := createIndexes(); err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }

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

	var n int64
	db.Model(&TransactionTag{}).Count(&n)
	if n != 0 {
		t.Errorf("transaction_tags 未清理, 剩 %d 行", n)
	}
	db.Model(&RecurringTaskTag{}).Count(&n)
	if n != 0 {
		t.Errorf("recurring_task_tags 未清理, 剩 %d 行", n)
	}
	var got native.TagORM
	db.Unscoped().First(&got, *tag.Id)
	if got.DeletedAt == nil || !got.DeletedAt.Valid {
		t.Error("标签未被软删除")
	}
	var txCount int64
	db.Model(&native.TransactionORM{}).Count(&txCount)
	if txCount != 1 {
		t.Errorf("流水被误删, 剩 %d 行", txCount)
	}
	if _, ok := getCache(cacheKey(uid, "summary", 2026, 10)); ok {
		t.Error("统计缓存未失效")
	}
	// 软删后可以重新创建同名标签（部分唯一索引不挡软删行）
	if err := TagCreate(&native.TagORM{Name: ptr("旅游"), UserId: ptr(uid), UsageCount: ptr(uint32(0))}); err != nil {
		t.Errorf("重构同名标签失败: %v", err)
	}
	// 未删除的同名标签必须唯一
	if err := TagCreate(&native.TagORM{Name: ptr("旅游"), UserId: ptr(uid), UsageCount: ptr(uint32(0))}); err == nil {
		t.Error("(user_id,name) 部分唯一索引未生效：插入了重复的在用标签")
	}
	// 其他用户不受影响
	if err := TagCreate(&native.TagORM{Name: ptr("旅游"), UserId: ptr("u2"), UsageCount: ptr(uint32(0))}); err != nil {
		t.Errorf("其他用户建同名标签失败: %v", err)
	}
}

func TestVerifyCategoryDelete(t *testing.T) {
	setupVerifyDB(t)
	const uid = "u1"

	cat := &native.CategoryORM{Name: ptr("餐饮"), UserId: ptr(uid), IsSystem: ptr(false), Type: ptr(int32(1))}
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
	var gotCat native.CategoryORM
	db.Unscoped().First(&gotCat, *cat.Id)
	if gotCat.DeletedAt == nil || !gotCat.DeletedAt.Valid {
		t.Error("分类未被软删除")
	}
	if _, ok := getCache(cacheKey(uid, "batch", 2026, 10)); ok {
		t.Error("统计缓存未失效")
	}
}

// 传错 userId 时不得清理他人的关联数据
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
	var n int64
	db.Model(&TransactionTag{}).Count(&n)
	if n != 1 {
		t.Errorf("他人 userId 调用后关联被误删, 剩 %d 行", n)
	}
	var got native.TagORM
	if err := db.First(&got, *tag.Id).Error; err != nil {
		t.Errorf("标签被误删: %v", err)
	}
}

// 系统分类不允许删除，且不得清空引用
func TestVerifyCategoryDeleteRejectsSystem(t *testing.T) {
	setupVerifyDB(t)

	sys := &native.CategoryORM{Name: ptr("餐饮"), UserId: ptr(""), IsSystem: ptr(true), Type: ptr(int32(1))}
	if err := CategoryCreate(sys); err != nil {
		t.Fatal(err)
	}
	tx := &native.TransactionORM{Amount: ptr(int64(50)), Type: ptr(int32(1)), UserId: ptr("u1"), CategoryId: sys.Id, RecordDate: ptr(mustDate())}
	if err := db.Create(tx).Error; err != nil {
		t.Fatal(err)
	}

	if err := CategoryDelete(*sys.Id, "u1"); err == nil {
		t.Error("删除系统分类应当报错")
	}
	var got native.TransactionORM
	db.First(&got, *tx.Id)
	if got.CategoryId == nil || *got.CategoryId != *sys.Id {
		t.Error("删除系统分类失败后，流水的 category_id 被误清空")
	}
	var gotCat native.CategoryORM
	if err := db.First(&gotCat, *sys.Id).Error; err != nil {
		t.Errorf("系统分类被误删: %v", err)
	}
}
