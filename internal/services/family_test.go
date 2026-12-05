package services

import (
	"context"
	"strconv"
	"testing"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func sptr(v string) *string { return &v }
func u32ptr(v uint32) *uint32 { return &v }
func i64ptr(v int64) *int64 { return &v }

func TestFamilySharing(t *testing.T) {
	if _, err := db.NewTestDB(t.Name()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	newUser := func(username, nickname string) (string, string) {
		u := &entity.UserORM{
			Username:     sptr(username),
			Nickname:     sptr(nickname),
			PasswordHash: sptr("x"),
		}
		if err := db.UserCreate(u); err != nil {
			t.Fatal(err)
		}
		return username, strconv.FormatUint(uint64(*u.Id), 10)
	}
	aliceName, alice := newUser("alice", "Alice")
	bobName, bob := newUser("bob", "Bob")
	carolName, carol := newUser("carol", "Carol")
	_ = aliceName
	_ = carolName

	// 创建家庭，邀请 Bob（可写）、Carol（只读）
	view, e := FamilyCreate(ctx, alice, &native.FamilyCreateReq{Name: sptr("我们家")})
	if e != nil {
		t.Fatalf("create family: %v", e)
	}
	familyID := view.Family.GetId()
	if e := FamilyAddMember(ctx, alice, &native.FamilyAddMemberReq{
		Username:   sptr(bobName),
		Permission: permPtr(native.FamilyPermission_FAMILY_PERMISSION_WRITE),
	}); e != nil {
		t.Fatalf("add bob: %v", e)
	}
	if e := FamilyAddMember(ctx, alice, &native.FamilyAddMemberReq{
		Username:   sptr(carolName),
		Permission: permPtr(native.FamilyPermission_FAMILY_PERMISSION_READ),
	}); e != nil {
		t.Fatalf("add carol: %v", e)
	}

	if bobView, e := FamilyGet(ctx, bob); e != nil || bobView.Family == nil {
		t.Fatalf("bob family get: %v %v", bobView, e)
	}

	// Alice 建共享账户，Bob 建私有账户
	sharedID, e := AssetAccountCreate(ctx, alice, &native.AssetAccountCreateReq{
		Name:  sptr("家庭钱包"),
		Scope: scopePtr(native.DataScope_DATA_SCOPE_FAMILY),
	})
	if e != nil {
		t.Fatalf("create shared account: %v", e)
	}
	privateID, e := AssetAccountCreate(ctx, bob, &native.AssetAccountCreateReq{
		Name: sptr("Bob 私房钱"),
	})
	if e != nil {
		t.Fatalf("create private account: %v", e)
	}

	// 列表按范围隔离
	priv, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_PRIVATE),
	})
	if e != nil || len(priv) != 1 || priv[0].GetId() != privateID {
		t.Fatalf("bob private list: %v %v", priv, e)
	}
	fam, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_FAMILY),
	})
	if e != nil || len(fam) != 1 || fam[0].GetId() != sharedID {
		t.Fatalf("bob family list: %v %v", fam, e)
	}
	if fam[0].GetCanWrite() != true || fam[0].GetCanManage() != false {
		t.Fatalf("bob view perms: write=%v manage=%v", fam[0].GetCanWrite(), fam[0].GetCanManage())
	}
	all, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_ALL),
	})
	if e != nil || len(all) != 2 {
		t.Fatalf("bob all list: %v %v", all, e)
	}

	// 家庭成员不能改别人建的共享账户
	if e := AssetAccountUpdate(ctx, bob, &native.AssetAccountUpdateReq{
		Id:   u32ptr(sharedID),
		Name: sptr("改名"),
	}); e == nil || e.C != native.RespCode_PERMISSION_DENIED {
		t.Fatalf("bob rename shared account should be denied, got %v", e)
	}

	// Bob 有写权限可以记账；Carol 只读不行
	catID := firstCategory(t, bob)
	if _, e := TransactionCreate(ctx, bob, &native.TransactionCreateReq{
		Amount:         i64ptr(100),
		Type:           ttPtr(native.TransactionType_EXPENSE),
		CategoryId:     u32ptr(catID),
		AssetAccountId: u32ptr(sharedID),
		RecordDate:     sptr("2026-03-15"),
	}); e != nil {
		t.Fatalf("bob tx on shared: %v", e)
	}
	carolCat := firstCategory(t, carol)
	if _, e := TransactionCreate(ctx, carol, &native.TransactionCreateReq{
		Amount:         i64ptr(50),
		Type:           ttPtr(native.TransactionType_EXPENSE),
		CategoryId:     u32ptr(carolCat),
		AssetAccountId: u32ptr(sharedID),
		RecordDate:     sptr("2026-03-16"),
	}); e == nil || e.C != native.RespCode_PERMISSION_DENIED {
		t.Fatalf("carol tx should be denied, got %v", e)
	}
	aliceCat := firstCategory(t, alice)
	if _, e := TransactionCreate(ctx, alice, &native.TransactionCreateReq{
		Amount:         i64ptr(200),
		Type:           ttPtr(native.TransactionType_EXPENSE),
		CategoryId:     u32ptr(aliceCat),
		AssetAccountId: u32ptr(sharedID),
		RecordDate:     sptr("2026-03-17"),
	}); e != nil {
		t.Fatalf("alice tx on shared: %v", e)
	}

	// 家庭统计包含所有成员在共享账户上的流水；个人统计不包含
	sum, e := TransactionSummary(ctx, bob, &native.TransactionSummaryReq{
		Year:  i32ptr(2026),
		Month: i32ptr(3),
		Scope: scopePtr(native.DataScope_DATA_SCOPE_FAMILY),
	})
	if e != nil || sum.GetTotalExpense() != 300 {
		t.Fatalf("family summary = %v, %v", sum, e)
	}
	psum, e := TransactionSummary(ctx, bob, &native.TransactionSummaryReq{
		Year:  i32ptr(2026),
		Month: i32ptr(3),
	})
	if e != nil || psum.GetTotalExpense() != 0 {
		t.Fatalf("private summary = %v, %v", psum, e)
	}

	// 解散家庭：账户回到创建者私有，流水归属账户创建者，成员关系清空
	if e := FamilyDissolve(ctx, alice); e != nil {
		t.Fatalf("dissolve: %v", e)
	}
	if v, _ := FamilyGet(ctx, bob); v.GetFamily() != nil {
		t.Fatalf("bob still in family after dissolve")
	}
	acc, err := db.AssetAccountGetByIdAny(sharedID)
	if err != nil {
		t.Fatal(err)
	}
	if acc.FamilyId != nil && *acc.FamilyId != 0 {
		t.Fatalf("account family_id = %d after dissolve", *acc.FamilyId)
	}
	list, _, err := db.TransactionListScoped(db.PrivateScope(alice), nil, nil, nil, nil, nil, nil, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("transactions after dissolve = %d", len(list))
	}
	for _, tx := range list {
		if tx.UserId == nil || *tx.UserId != alice {
			t.Fatalf("tx owner = %v, want alice", tx.UserId)
		}
	}
	_ = familyID
}

func permPtr(v native.FamilyPermission) *native.FamilyPermission { return &v }
func scopePtr(v native.DataScope) *native.DataScope              { return &v }
func ttPtr(v native.TransactionType) *native.TransactionType    { return &v }
func i32ptr(v int32) *int32                                     { return &v }

func firstCategory(t *testing.T, uid string) uint32 {
	t.Helper()
	list, _, err := db.CategoryList(uid, 1, 1)
	if err != nil || len(list) == 0 {
		t.Fatalf("category for %s: %v", uid, err)
	}
	return *list[0].Id
}
