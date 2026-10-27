package db

import (
	"testing"
	"time"

	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// ---------- 旧「借还」表 -> 往来三表 ----------

// createLegacyBorrowLendTables 造出旧库的两张表
func createLegacyBorrowLendTables(t *testing.T) {
	t.Helper()
	ddl := []string{
		`CREATE TABLE borrow_lends (
			id integer PRIMARY KEY AUTOINCREMENT,
			created_at datetime, updated_at datetime, deleted_at datetime,
			type integer, amount integer, counterparty text, asset_account_id integer,
			user_id text, note text, is_returned numeric, return_date datetime,
			record_date datetime, transaction_id integer, return_transaction_id integer
		)`,
		`CREATE TABLE borrow_lend_repayments (
			id integer PRIMARY KEY AUTOINCREMENT,
			created_at datetime, updated_at datetime, deleted_at datetime,
			borrow_lend_id integer, amount integer, asset_account_id integer,
			user_id text, note text, record_date datetime, transaction_id integer
		)`,
	}
	for _, sql := range ddl {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatalf("建旧表失败: %v", err)
		}
	}
}

func TestMigrateBorrowLendToDeal(t *testing.T) {
	setupVerifyDB(t)
	createLegacyBorrowLendTables(t)

	// 三条交易：出借(发生)、出借归还、借入(发生)
	insertTx := func(amount int64, txType int32) uint32 {
		res := db.Exec(`INSERT INTO transactions (amount, type, user_id, record_date)
			VALUES (?, ?, '1', '2026-10-02 00:00:00')`, amount, txType)
		if res.Error != nil {
			t.Fatal(res.Error)
		}
		var id uint32
		db.Raw("SELECT last_insert_rowid()").Scan(&id)
		return id
	}
	lendTx := insertTx(10000, 1)
	repayTx := insertTx(10000, 2)
	borrowTx := insertTx(5000, 2)
	borrowReturnTx := insertTx(5000, 1)

	// 一笔出借（有还款行）
	db.Exec(`INSERT INTO borrow_lends (type, amount, counterparty, user_id, record_date, transaction_id, is_returned)
		VALUES (1, 10000, '张三', '1', '2026-10-02 00:00:00', ?, 1)`, lendTx)
	var lendId uint32
	db.Raw("SELECT last_insert_rowid()").Scan(&lendId)
	db.Exec(`INSERT INTO borrow_lend_repayments (borrow_lend_id, amount, user_id, record_date, transaction_id)
		VALUES (?, 10000, '1', '2026-11-02 00:00:00', ?)`, lendId, repayTx)

	// 一笔借入（旧版一次性归还，没有还款行）
	db.Exec(`INSERT INTO borrow_lends (type, amount, counterparty, user_id, record_date, transaction_id, is_returned, return_date, return_transaction_id)
		VALUES (2, 5000, '李四', '1', '2026-10-03 00:00:00', ?, 1, '2026-12-03 00:00:00', ?)`, borrowTx, borrowReturnTx)

	// 一条软删除的旧记录：迁移时应被跳过
	db.Exec(`INSERT INTO borrow_lends (type, amount, user_id, record_date, deleted_at)
		VALUES (1, 999, '1', '2026-10-04 00:00:00', '2026-10-05 00:00:00')`)

	if err := migrateBorrowLendToDeal(); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	// 旧表已 DROP
	for _, table := range []string{"borrow_lends", "borrow_lend_repayments"} {
		if db.Migrator().HasTable(table) {
			t.Errorf("旧表 %s 未被 DROP", table)
		}
	}

	// 事项：出借 -> 应收；借入 -> 应付；软删的被跳过
	var entries []entity.DealEntryORM
	if err := db.Order("id ASC").Find(&entries).Error; err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("期望 2 条往来事项, 实际 %d", len(entries))
	}
	if native.DealDirection(*entries[0].Direction) != native.DealDirection_RECEIVABLE {
		t.Errorf("出借应迁移为应收, got %v", *entries[0].Direction)
	}
	if native.DealKind(*entries[0].Kind) != native.DealKind_LOAN {
		t.Errorf("旧借贷应迁移为 LOAN, got %v", *entries[0].Kind)
	}
	if native.DealDirection(*entries[1].Direction) != native.DealDirection_PAYABLE {
		t.Errorf("借入应迁移为应付, got %v", *entries[1].Direction)
	}

	// 结算单：还款行 1 张 + 一次性归还合成 1 张
	var settlements []entity.DealSettlementORM
	if err := db.Order("id ASC").Find(&settlements).Error; err != nil {
		t.Fatal(err)
	}
	if len(settlements) != 2 {
		t.Fatalf("期望 2 张结算单, 实际 %d", len(settlements))
	}
	if *settlements[0].Amount != 10000 {
		t.Errorf("出借还款结算金额 = %d, 期望 10000", *settlements[0].Amount)
	}
	if *settlements[1].Amount != 5000 {
		t.Errorf("一次性归还合成结算金额 = %d, 期望 5000", *settlements[1].Amount)
	}

	// 核销明细：两条都全额核销，剩余为 0
	var allocations []entity.DealAllocationORM
	if err := db.Order("id ASC").Find(&allocations).Error; err != nil {
		t.Fatal(err)
	}
	if len(allocations) != 2 {
		t.Fatalf("期望 2 条核销明细, 实际 %d", len(allocations))
	}
	for i, a := range allocations {
		if *a.Amount == 0 {
			t.Errorf("第 %d 条核销金额为 0", i)
		}
	}
	sums, err := DealAllocationSumByEntries([]uint32{*entries[0].Id, *entries[1].Id})
	if err != nil {
		t.Fatal(err)
	}
	if sums[*entries[0].Id].Amount != 10000 || sums[*entries[1].Id].Amount != 5000 {
		t.Errorf("核销合计不符: %+v", sums)
	}

	// 迁移过来的交易都应排除收支统计
	var notExcluded int64
	db.Model(&entity.TransactionORM{}).Where("COALESCE(exclude_from_stats, false) = false").Count(&notExcluded)
	if notExcluded != 0 {
		t.Errorf("迁移后仍有 %d 条交易未排除统计", notExcluded)
	}

	// 幂等：旧表已不存在，再跑一次应直接返回
	if err := migrateBorrowLendToDeal(); err != nil {
		t.Errorf("重复执行迁移失败: %v", err)
	}
}

// ---------- 列表状态筛选与汇总 ----------

func seedDealEntry(t *testing.T, direction native.DealDirection, amount int64, recordDate time.Time, allocated, writeOff int64) uint32 {
	t.Helper()
	uid := "1"
	d := int32(direction)
	k := int32(native.DealKind_LOAN)
	entry := &entity.DealEntryORM{
		Direction: &d, Kind: &k, Amount: &amount, RecordDate: &recordDate, UserId: &uid,
	}
	if err := DealEntryCreateTx(db, entry); err != nil {
		t.Fatal(err)
	}
	if allocated > 0 || writeOff > 0 {
		settlementAmount := allocated
		s := &entity.DealSettlementORM{Direction: &d, Amount: &settlementAmount, UserId: &uid, RecordDate: &recordDate}
		if err := DealSettlementCreateTx(db, s); err != nil {
			t.Fatal(err)
		}
		a := &entity.DealAllocationORM{SettlementId: s.Id, EntryId: entry.Id, Amount: &allocated, WriteOff: &writeOff, UserId: &uid}
		if err := DealAllocationCreateTx(db, a); err != nil {
			t.Fatal(err)
		}
	}
	return *entry.Id
}

func TestDealEntryListStatusFilter(t *testing.T) {
	setupVerifyDB(t)

	// 未结清 / 部分结清 / 已结清 各一条
	seedDealEntry(t, native.DealDirection_RECEIVABLE, 1000, mustDate(), 0, 0)
	seedDealEntry(t, native.DealDirection_RECEIVABLE, 1000, mustDate(), 400, 0)
	seedDealEntry(t, native.DealDirection_RECEIVABLE, 1000, mustDate(), 0, 1000)

	cases := []struct {
		status native.DealStatus
		want   int64
	}{
		{native.DealStatus_OPEN, 1},
		{native.DealStatus_PARTIAL, 1},
		{native.DealStatus_SETTLED, 1},
	}
	for _, c := range cases {
		status := c.status
		_, total, err := DealEntryList("1", DealEntryFilter{Status: &status}, 1, 50)
		if err != nil {
			t.Fatal(err)
		}
		if total != c.want {
			t.Errorf("status=%v 期望 %d 条, 实际 %d", c.status, c.want, total)
		}
	}

	// 默认口径（不含已结清）应为 2 条
	_, total, err := DealEntryList("1", DealEntryFilter{}, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 {
		t.Errorf("默认口径期望 2 条（排除已结清）, 实际 %d", total)
	}

	// 显式包含已结清
	_, total, err = DealEntryList("1", DealEntryFilter{IncludeSettled: true}, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 {
		t.Errorf("期望 3 条, 实际 %d", total)
	}
}

func TestDealSummary(t *testing.T) {
	setupVerifyDB(t)

	seedDealEntry(t, native.DealDirection_RECEIVABLE, 1000, mustDate(), 400, 0) // 应收剩 600
	seedDealEntry(t, native.DealDirection_PAYABLE, 2000, mustDate(), 0, 0)      // 应付剩 2000
	seedDealEntry(t, native.DealDirection_RECEIVABLE, 500, mustDate(), 500, 0)  // 已结清，不计

	receivable, payable, openCount, overdue, err := DealSummary("1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if receivable != 600 {
		t.Errorf("应收合计 = %d, 期望 600", receivable)
	}
	if payable != 2000 {
		t.Errorf("应付合计 = %d, 期望 2000", payable)
	}
	if openCount != 2 {
		t.Errorf("未结清数 = %d, 期望 2", openCount)
	}
	if overdue != 0 {
		t.Errorf("逾期数 = %d, 期望 0", overdue)
	}

	// 约定结清日已过 -> 逾期
	past := mustDate().AddDate(0, 0, -10)
	uid := "1"
	d := int32(native.DealDirection_RECEIVABLE)
	amount := int64(300)
	entry := &entity.DealEntryORM{Direction: &d, Amount: &amount, DueDate: &past, UserId: &uid, RecordDate: &past}
	if err := DealEntryCreateTx(db, entry); err != nil {
		t.Fatal(err)
	}
	_, _, openCount, overdue, err = DealSummary("1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if overdue != 1 {
		t.Errorf("逾期数 = %d, 期望 1", overdue)
	}
	if openCount != 3 {
		t.Errorf("未结清数 = %d, 期望 3", openCount)
	}
}

// TestMigrateAccountTypeDefaultBackfillsNull 回归：account_type 为 NULL 的历史行
// 必须被回填成 NORMAL(1)。
//
// 背景：account_type 是 proto3 optional 字段，NULL 读出来是 UNSPECIFIED(0)，
// 前端资产页下拉框只列了 NORMAL/DEAL，拿到 0 会直接断言崩溃。
func TestMigrateAccountTypeDefaultBackfillsNull(t *testing.T) {
	if _, err := NewTestDB(t.Name()); err != nil {
		t.Fatal(err)
	}

	uid := "u1"
	acc := &entity.AssetAccountORM{Name: ptr("微信"), UserId: &uid}
	if err := AssetAccountCreate(acc); err != nil {
		t.Fatal(err)
	}
	// 模拟历史数据：直接把列置空（ORM 写入时总是会带上值）
	if err := db.Exec("UPDATE asset_accounts SET account_type = NULL").Error; err != nil {
		t.Fatal(err)
	}
	var nullCount int64
	if err := db.Raw("SELECT count(*) FROM asset_accounts WHERE account_type IS NULL").Scan(&nullCount).Error; err != nil {
		t.Fatal(err)
	}
	if nullCount != 1 {
		t.Fatalf("前置条件不成立：NULL 行数 = %d, 期望 1", nullCount)
	}

	if err := migrateAccountTypeDefault(); err != nil {
		t.Fatal(err)
	}

	var got int32
	if err := db.Raw("SELECT account_type FROM asset_accounts WHERE id = ?", *acc.Id).Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got != int32(native.AccountType_NORMAL) {
		t.Errorf("account_type = %d, 期望 NORMAL(%d)", got, int32(native.AccountType_NORMAL))
	}

	// 幂等：再跑一次不应报错、也不应改动数据
	if err := migrateAccountTypeDefault(); err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT account_type FROM asset_accounts WHERE id = ?", *acc.Id).Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got != int32(native.AccountType_NORMAL) {
		t.Errorf("二次迁移后 account_type = %d, 期望 NORMAL(%d)", got, int32(native.AccountType_NORMAL))
	}
}
