package services

import (
	"context"
	"strconv"
	"testing"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func sptr(v string) *string   { return &v }
func u32ptr(v uint32) *uint32 { return &v }
func i64ptr(v int64) *int64   { return &v }

func TestGroupSharing(t *testing.T) {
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

	// 创建群组，邀请 Bob（可写）、Carol（只读）
	view, e := GroupCreate(ctx, alice, &native.GroupCreateReq{Name: sptr("我们家")})
	if e != nil {
		t.Fatalf("create group: %v", e)
	}
	groupID := view.Groups[0].GetId()
	if e := GroupAddMember(ctx, alice, &native.GroupAddMemberReq{
		GroupId:    u32ptr(groupID),
		Username:   sptr(bobName),
		Permission: permPtr(native.GroupPermission_GROUP_PERMISSION_WRITE),
	}); e != nil {
		t.Fatalf("add bob: %v", e)
	}
	if e := GroupAddMember(ctx, alice, &native.GroupAddMemberReq{
		GroupId:    u32ptr(groupID),
		Username:   sptr(carolName),
		Permission: permPtr(native.GroupPermission_GROUP_PERMISSION_READ),
	}); e != nil {
		t.Fatalf("add carol: %v", e)
	}

	if bobView, e := GroupGet(ctx, bob); e != nil || len(bobView.GetGroups()) != 1 {
		t.Fatalf("bob group get: %v %v", bobView, e)
	}

	// Alice 建共享账户，Bob 建私有账户
	sharedID, e := AssetAccountCreate(ctx, alice, &native.AssetAccountCreateReq{
		Name:    sptr("群组钱包"),
		Scope:   scopePtr(native.DataScope_DATA_SCOPE_GROUP),
		GroupId: u32ptr(groupID),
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
		Scope:   scopePtr(native.DataScope_DATA_SCOPE_GROUP),
		GroupId: u32ptr(groupID),
	})
	if e != nil || len(fam) != 1 || fam[0].GetId() != sharedID {
		t.Fatalf("bob group list: %v %v", fam, e)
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

	// 群组成员不能改别人建的共享账户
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

	// 群组统计包含所有成员在共享账户上的流水；个人统计不包含
	sum, e := TransactionSummary(ctx, bob, &native.TransactionSummaryReq{
		Year:    i32ptr(2026),
		Month:   i32ptr(3),
		Scope:   scopePtr(native.DataScope_DATA_SCOPE_GROUP),
		GroupId: u32ptr(groupID),
	})
	if e != nil || sum.GetTotalExpense() != 300 {
		t.Fatalf("group summary = %v, %v", sum, e)
	}
	psum, e := TransactionSummary(ctx, bob, &native.TransactionSummaryReq{
		Year:  i32ptr(2026),
		Month: i32ptr(3),
	})
	if e != nil || psum.GetTotalExpense() != 0 {
		t.Fatalf("private summary = %v, %v", psum, e)
	}

	// 解散群组：账户回到创建者私有，流水归属账户创建者，成员关系清空
	if e := GroupDissolve(ctx, alice, &native.GroupDissolveReq{GroupId: u32ptr(groupID)}); e != nil {
		t.Fatalf("dissolve: %v", e)
	}
	if v, _ := GroupGet(ctx, bob); len(v.GetGroups()) != 0 {
		t.Fatalf("bob still in group after dissolve")
	}
	acc, err := db.AssetAccountGetByIdAny(sharedID)
	if err != nil {
		t.Fatal(err)
	}
	if acc.GroupId != nil && *acc.GroupId != 0 {
		t.Fatalf("account group_id = %d after dissolve", *acc.GroupId)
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
	_ = groupID
}

func permPtr(v native.GroupPermission) *native.GroupPermission { return &v }
func scopePtr(v native.DataScope) *native.DataScope            { return &v }
func ttPtr(v native.TransactionType) *native.TransactionType   { return &v }
func i32ptr(v int32) *int32                                    { return &v }

func firstCategory(t *testing.T, uid string) uint32 {
	t.Helper()
	list, _, err := db.CategoryList(uid, 1, 1)
	if err != nil || len(list) == 0 {
		t.Fatalf("category for %s: %v", uid, err)
	}
	return *list[0].Id
}

// TestMultiGroup 一个用户可以创建/加入多个群组，数据按 group_id 隔离
func TestMultiGroup(t *testing.T) {
	if _, err := db.NewTestDB(t.Name()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	mkUser := func(username string) (string, string) {
		u := &entity.UserORM{Username: sptr(username), Nickname: sptr(username), PasswordHash: sptr("x")}
		if err := db.UserCreate(u); err != nil {
			t.Fatal(err)
		}
		return username, strconv.FormatUint(uint64(*u.Id), 10)
	}
	aliceName, alice := mkUser("alice2")
	bobName, bob := mkUser("bob2")

	g1View, e := GroupCreate(ctx, alice, &native.GroupCreateReq{Name: sptr("家庭")})
	if e != nil {
		t.Fatalf("create g1: %v", e)
	}
	g1 := g1View.Groups[0].GetId()
	g2View, e := GroupCreate(ctx, alice, &native.GroupCreateReq{Name: sptr("旅行")})
	if e != nil {
		t.Fatalf("create g2: %v", e)
	}
	g2 := g2View.Groups[len(g2View.Groups)-1].GetId()
	if g1 == g2 {
		t.Fatalf("group ids duplicated")
	}
	if got := len(g2View.GetGroups()); got != 2 {
		t.Fatalf("alice groups = %d, want 2", got)
	}

	for _, gid := range []uint32{g1, g2} {
		if e := GroupAddMember(ctx, alice, &native.GroupAddMemberReq{
			GroupId:    u32ptr(gid),
			Username:   sptr(bobName),
			Permission: permPtr(native.GroupPermission_GROUP_PERMISSION_WRITE),
		}); e != nil {
			t.Fatalf("add bob to %d: %v", gid, e)
		}
	}
	if v, e := GroupGet(ctx, bob); e != nil || len(v.GetGroups()) != 2 {
		t.Fatalf("bob groups = %v, %v", v, e)
	}

	a1, e := AssetAccountCreate(ctx, alice, &native.AssetAccountCreateReq{
		Name: sptr("家庭钱包"), Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g1),
	})
	if e != nil {
		t.Fatalf("account g1: %v", e)
	}
	a2, e := AssetAccountCreate(ctx, alice, &native.AssetAccountCreateReq{
		Name: sptr("旅行钱包"), Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g2),
	})
	if e != nil {
		t.Fatalf("account g2: %v", e)
	}
	list1, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g1),
	})
	if e != nil || len(list1) != 1 || list1[0].GetId() != a1 {
		t.Fatalf("g1 list = %v, %v", list1, e)
	}
	list2, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g2),
	})
	if e != nil || len(list2) != 1 || list2[0].GetId() != a2 {
		t.Fatalf("g2 list = %v, %v", list2, e)
	}
	all, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_ALL),
	})
	if e != nil || len(all) != 2 {
		t.Fatalf("all list = %v, %v", all, e)
	}

	// 流水按账户所属群组隔离
	cat := firstCategory(t, alice)
	for i, acc := range []uint32{a1, a2} {
		if _, e := TransactionCreate(ctx, alice, &native.TransactionCreateReq{
			Amount:         i64ptr(int64(100 * (i + 1))),
			Type:           ttPtr(native.TransactionType_EXPENSE),
			CategoryId:     u32ptr(cat),
			AssetAccountId: u32ptr(acc),
			RecordDate:     sptr("2026-03-15"),
		}); e != nil {
			t.Fatalf("tx on %d: %v", acc, e)
		}
	}
	tx1, _, e := TransactionList(ctx, bob, &native.TransactionListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g1),
	})
	if e != nil || len(tx1) != 1 || tx1[0].GetAssetAccountId() != a1 {
		t.Fatalf("g1 tx = %v, %v", tx1, e)
	}
	tx2, _, e := TransactionList(ctx, bob, &native.TransactionListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g2),
	})
	if e != nil || len(tx2) != 1 || tx2[0].GetAssetAccountId() != a2 {
		t.Fatalf("g2 tx = %v, %v", tx2, e)
	}
	txAll, _, e := TransactionList(ctx, bob, &native.TransactionListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_ALL),
	})
	if e != nil || len(txAll) != 2 {
		t.Fatalf("all tx = %v, %v", txAll, e)
	}

	// GROUP 不传 group_id 且有多个群组时必须要求选择，不能默默取第一个
	if _, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP),
	}); e == nil || e.C != native.RespCode_PARAMS_ERROR {
		t.Fatalf("ambiguous group should fail, got %v", e)
	}

	// 退出 g2 只影响 g2
	if e := GroupLeave(ctx, bob, &native.GroupLeaveReq{GroupId: u32ptr(g2)}); e != nil {
		t.Fatalf("leave g2: %v", e)
	}
	if v, _ := GroupGet(ctx, bob); len(v.GetGroups()) != 1 || v.Groups[0].GetId() != g1 {
		t.Fatalf("bob groups after leave = %v", v)
	}
	if _, _, e := AssetAccountList(ctx, bob, &native.AssetAccountListReq{
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(g2),
	}); e == nil || e.C != native.RespCode_PERMISSION_DENIED {
		t.Fatalf("g2 access after leave should be denied, got %v", e)
	}
	_ = aliceName
}
