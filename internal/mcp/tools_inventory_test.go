package mcp

import (
	"context"
	"testing"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// seedStock 建一个物品 + 一批货，返回 item_id
func seedStock(t *testing.T, call *Call, name string, qty float64, unit, expiresAt string) uint32 {
	t.Helper()
	userId := call.Principal.UserIDString()
	data, e := services.InventoryCreateItem(context.Background(), userId, &native.InventoryCreateReq{
		Name:     strPtr(name),
		BaseUnit: strPtr(unit),
		Qty:      &qty,
		ExpiresAt: strPtr(expiresAt),
	})
	if e != nil {
		t.Fatalf("create item %s: %v", name, e.E)
	}
	return data.GetItemId()
}

func TestCheckBeforeBuyReportsStock(t *testing.T) {
	call := newTestCall(t, nil)
	seedStock(t, call, "挂面", 500, "g", "")

	result, err := toolCheckBeforeBuy().Handler(context.Background(), &Call{
		Args:      map[string]any{"names": []any{"挂面", "酸奶"}},
		Principal: call.Principal,
		Settings:  call.Settings,
	})
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool error: %v", result.Content)
	}
	payload := result.Structured.(map[string]any)
	items, ok := payload["items"].([]map[string]any)
	if !ok || len(items) != 2 {
		t.Fatalf("items = %#v", payload["items"])
	}
	if items[0]["have"] != true {
		t.Fatalf("挂面 should be in stock: %#v", items[0])
	}
	if items[1]["have"] != false {
		t.Fatalf("酸奶 should be missing: %#v", items[1])
	}
}

func TestLogAdjustSetsActualQty(t *testing.T) {
	call := newTestCall(t, nil)
	seedStock(t, call, "盐", 5, "包", "")

	result, err := toolLogAdjust().Handler(context.Background(), &Call{
		Args:      map[string]any{"name": "盐", "actual_qty": 2.0, "reason": "盘点"},
		Principal: call.Principal,
		Settings:  call.Settings,
	})
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool error: %v", result.Content)
	}

	userId := call.Principal.UserIDString()
	rows, e := services.InventorySearch(context.Background(), userId, "盐", "", false)
	if e != nil {
		t.Fatalf("search: %v", e.E)
	}
	if len(rows) != 1 || rows[0].Qty != 2 {
		t.Fatalf("qty after adjust = %#v, want 2", rows)
	}
}

func TestSetLotStateLendAndReturn(t *testing.T) {
	call := newTestCall(t, nil)
	itemId := seedStock(t, call, "洗衣液", 1, "瓶", "")

	lend, err := toolSetLotState().Handler(context.Background(), &Call{
		Args:      map[string]any{"item_id": float64(itemId), "state": "借出", "note": "对门"},
		Principal: call.Principal,
		Settings:  call.Settings,
	})
	if err != nil || lend.IsError {
		t.Fatalf("lend error: %v %v", err, lend.Content)
	}

	userId := call.Principal.UserIDString()
	rows, _ := services.InventorySearch(context.Background(), userId, "洗衣液", "", false)
	if len(rows) != 1 || rows[0].Qty != 0 {
		t.Fatalf("借出后不应计入库存: %#v", rows)
	}

	back, err := toolSetLotState().Handler(context.Background(), &Call{
		Args:      map[string]any{"item_id": float64(itemId), "state": "归还"},
		Principal: call.Principal,
		Settings:  call.Settings,
	})
	if err != nil || back.IsError {
		t.Fatalf("return error: %v %v", err, back.Content)
	}
	rows, _ = services.InventorySearch(context.Background(), userId, "洗衣液", "", false)
	if len(rows) != 1 || rows[0].Qty != 1 {
		t.Fatalf("归还后应回到库存: %#v", rows)
	}
}

func TestInventoryListAndDetail(t *testing.T) {
	call := newTestCall(t, nil)
	seedStock(t, call, "牛奶", 12, "盒", "2020-01-01")
	userId := call.Principal.UserIDString()

	onlyAvailable := true
	list, _, e := services.InventoryListView(context.Background(), userId, &native.InventoryListReq{
		OnlyAvailable: &onlyAvailable,
	})
	if e != nil {
		t.Fatalf("list: %v", e.E)
	}
	if len(list) != 1 || list[0].GetName() != "牛奶" {
		t.Fatalf("list = %#v", list)
	}
	if list[0].GetExpiresInDays() >= 0 {
		t.Fatalf("过期批次的 expires_in_days 应为负数: %d", list[0].GetExpiresInDays())
	}

	detail, e := services.InventoryGetView(context.Background(), userId, &native.InventoryGetReq{
		Id: list[0].Id,
	})
	if e != nil {
		t.Fatalf("detail: %v", e.E)
	}
	if len(detail.GetLots()) != 1 {
		t.Fatalf("lots = %#v", detail.GetLots())
	}
	if len(detail.GetLedger()) != 1 || detail.GetLedger()[0].GetAction() != "purchase" {
		t.Fatalf("ledger = %#v", detail.GetLedger())
	}
}

func TestInventoryCreateRejectsDuplicate(t *testing.T) {
	call := newTestCall(t, nil)
	seedStock(t, call, "酱油", 1, "瓶", "")

	userId := call.Principal.UserIDString()
	_, e := services.InventoryCreateItem(context.Background(), userId, &native.InventoryCreateReq{
		Name: strPtr("酱油"),
	})
	if e == nil {
		t.Fatal("重复建档应该报错")
	}

	// 库里只有一条物品档案
	items, err := db.InventoryItemList(userId)
	if err != nil {
		t.Fatalf("list items: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
}

func TestExpiringListIncludesExpiredFirst(t *testing.T) {
	call := newTestCall(t, nil)
	seedStock(t, call, "过期牛奶", 2, "盒", "2020-01-01")
	seedStock(t, call, "临期酸奶", 2, "盒", time.Now().AddDate(0, 0, 3).Format("2006-01-02"))
	seedStock(t, call, "远期大米", 1, "袋", "2030-01-01")
	userId := call.Principal.UserIDString()

	days := int32(7)
	list, _, e := services.InventoryListView(context.Background(), userId, &native.InventoryListReq{
		ExpiringDays: &days,
	})
	if e != nil {
		t.Fatalf("list: %v", e.E)
	}
	if len(list) != 2 {
		t.Fatalf("临期列表应含 1 个已过期 + 1 个 3 天后到期，实际 %d 个", len(list))
	}
	if list[0].GetName() != "过期牛奶" {
		t.Fatalf("已过期的应排最前，实际第 0 个是 %s", list[0].GetName())
	}
}
