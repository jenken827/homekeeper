package db

import (
	"testing"
	"time"

	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// TestTransactionAssetAccountStatsScopedArgs 校验统计 SQL 的占位符顺序：
// JOIN 里的 record_date/type 参数必须排在 WHERE 的账户条件之前，
// 否则 group_id/user_id 会被当成日期、日期被塞进 int4 的 type 列。
func TestTransactionAssetAccountStatsScopedArgs(t *testing.T) {
	if _, err := NewTestDB(t.Name()); err != nil {
		t.Fatal(err)
	}
	mkAccount := func(user string, group uint32) uint32 {
		uid := user
		gid := group
		a := &entity.AssetAccountORM{Name: ptr("acc-" + user), UserId: &uid}
		if group > 0 {
			a.GroupId = &gid
		}
		if err := AssetAccountCreate(a); err != nil {
			t.Fatal(err)
		}
		return *a.Id
	}
	mkTx := func(user string, account uint32, amount int64, date time.Time) {
		uid := user
		typ := int32(native.TransactionType_EXPENSE)
		tx := &entity.TransactionORM{
			Amount:         &amount,
			Type:           &typ,
			UserId:         &uid,
			AssetAccountId: &account,
			RecordDate:     &date,
		}
		if err := db.Create(tx).Error; err != nil {
			t.Fatal(err)
		}
	}

	private := mkAccount("1", 0)
	sharedMine := mkAccount("1", 5)
	sharedOther := mkAccount("2", 5)

	mkTx("1", private, 100, time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local))
	mkTx("1", sharedMine, 200, time.Date(2026, 3, 11, 0, 0, 0, 0, time.Local))
	mkTx("2", sharedOther, 300, time.Date(2026, 3, 12, 0, 0, 0, 0, time.Local))
	mkTx("1", sharedMine, 400, time.Date(2026, 4, 1, 0, 0, 0, 0, time.Local))

	sum := func(stats []*native.AssetAccountStat) int64 {
		var total int64
		for _, s := range stats {
			total += s.GetTotalAmount()
		}
		return total
	}

	priv, err := TransactionAssetAccountStatsScoped(PrivateScope("1"), 2026, 3, nil, nil, nil)
	if err != nil {
		t.Fatalf("private stats: %v", err)
	}
	if got := sum(priv); got != 100 {
		t.Fatalf("private total = %d, want 100", got)
	}

	group, err := TransactionAssetAccountStatsScoped(GroupScope(5), 2026, 3, nil, nil, nil)
	if err != nil {
		t.Fatalf("group stats: %v", err)
	}
	if got := sum(group); got != 500 {
		t.Fatalf("group total = %d, want 500", got)
	}
}
