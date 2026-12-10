package services

import (
	"context"
	"strconv"
	"testing"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// 已用完的物品默认不出现在列表里：列表页被空壳占满很难用。
// 需要全量（比如盘点、对账）时显式传 only_available=false。
func TestInventoryListHidesUsedUpByDefault(t *testing.T) {
	if _, err := db.NewTestDB(t.Name()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	username, hash := "listuser", "x"
	user := &entity.UserORM{Username: &username, PasswordHash: &hash}
	if err := db.UserCreate(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	userId := strconv.FormatUint(uint64(*user.Id), 10)

	add := func(name string, qty float64) {
		t.Helper()
		if _, e := InventoryCreateItem(ctx, userId, &native.InventoryCreateReq{
			Name: &name,
			Qty:  &qty,
		}); e != nil {
			t.Fatalf("create %s: %v", name, e)
		}
	}
	add("挂面", 2)
	add("牛奶", 1)

	if _, e := InventoryConsume(ctx, userId, "牛奶", 0, true); e != nil {
		t.Fatalf("consume 牛奶: %v", e)
	}

	names := func(req *native.InventoryListReq) []string {
		t.Helper()
		list, _, e := InventoryListView(ctx, userId, req)
		if e != nil {
			t.Fatalf("list: %v", e)
		}
		out := make([]string, 0, len(list))
		for _, item := range list {
			out = append(out, item.GetName())
		}
		return out
	}

	def := names(&native.InventoryListReq{})
	if len(def) != 1 || def[0] != "挂面" {
		t.Fatalf("默认应只列出有货的「挂面」，实际 %v", def)
	}

	all := names(&native.InventoryListReq{OnlyAvailable: boolPtr(false)})
	if len(all) != 2 {
		t.Fatalf("only_available=false 应返回全部（含已用完），实际 %v", all)
	}

	// 临期视图本来就只看有货，不该因为这个改动漏掉东西
	expiring, e := InventoryExpiring(ctx, userId, 7)
	if e != nil {
		t.Fatalf("expiring: %v", e)
	}
	for _, row := range expiring {
		if row.Name == "牛奶" {
			t.Fatalf("已用完的物品不该出现在临期列表里: %+v", row)
		}
	}
}
