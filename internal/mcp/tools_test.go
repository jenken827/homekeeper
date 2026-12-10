package mcp

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// newTestCall 建一个独立的 in-memory 库 + 一个用户（默认分类）+ 一个账户
func newTestCall(t *testing.T, args map[string]any) *Call {
	t.Helper()

	if _, err := db.NewTestDB(fmt.Sprintf("mcp_%d", time.Now().UnixNano())); err != nil {
		t.Fatalf("init test db: %v", err)
	}

	username, passwordHash := "alice", "x"
	user := &entity.UserORM{Username: &username, PasswordHash: &passwordHash}
	if err := db.UserCreate(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.Id == nil {
		t.Fatal("user id is nil")
	}
	userId := fmt.Sprint(*user.Id)

	accountName := "微信"
	zero := int64(0)
	normal := int32(1)
	if err := db.AssetAccountCreate(&entity.AssetAccountORM{
		Name: &accountName, UserId: &userId, CurrentBalance: &zero, AccountType: &normal,
	}); err != nil {
		t.Fatalf("create account: %v", err)
	}

	return &Call{
		Args:      args,
		Principal: &Principal{TokenID: 1, UserID: *user.Id, AllowRead: true, AllowWrite: true},
		Settings:  Settings{AllowWrite: true},
	}
}

func TestLogExpenseCreatesTransaction(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount":      35.5,
		"category":    "交通",
		"account":     "微信",
		"occurred_at": "昨天",
		"note":        "打车",
	})

	result, err := toolLogExpense().Handler(context.Background(), call)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool error: %v", result.Content)
	}

	payload, ok := result.Structured.(map[string]any)
	if !ok {
		t.Fatalf("unexpected payload: %#v", result.Structured)
	}
	if payload["ok"] != true {
		t.Fatalf("ok missing: %#v", payload)
	}
	if payload["amount"] != 35.5 {
		t.Fatalf("amount = %v, want 35.5", payload["amount"])
	}
	if payload["category"] != "交通" {
		t.Fatalf("category = %v", payload["category"])
	}
	if payload["transaction_id"] == nil {
		t.Fatal("transaction_id missing")
	}
}

func TestLogExpenseUnknownCategoryReturnsCandidates(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount":   10.0,
		"category": "不存在的分类",
	})

	result, err := toolLogExpense().Handler(context.Background(), call)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected error result, got %#v", result.Structured)
	}
	if text := result.Content[0].Text; !strings.Contains(text, "现有分类") {
		t.Fatalf("error should list categories, got %q", text)
	}
}

func TestQuerySpendingAggregates(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"start_date": "今天",
		"end_date":   "今天",
	})

	// 先记两笔
	for _, amount := range []float64{20, 30} {
		writeCall := &Call{
			Args:      map[string]any{"amount": amount, "category": "餐饮", "account": "微信"},
			Principal: call.Principal,
			Settings:  call.Settings,
		}
		res, err := toolLogExpense().Handler(context.Background(), writeCall)
		if err != nil || res.IsError {
			t.Fatalf("seed log_expense failed: %v %v", err, res)
		}
	}

	result, err := toolQuerySpending().Handler(context.Background(), call)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool error: %v", result.Content)
	}

	payload := result.Structured.(map[string]any)
	if payload["total_expense"] != 50.0 {
		t.Fatalf("total_expense = %v, want 50", payload["total_expense"])
	}
	if payload["transaction_count"] != 2 {
		t.Fatalf("transaction_count = %v, want 2", payload["transaction_count"])
	}
	groups, _ := payload["groups"].([]map[string]any)
	if len(groups) != 1 || groups[0]["name"] != "餐饮" {
		t.Fatalf("groups = %#v", groups)
	}
}

func TestListAccounts(t *testing.T) {
	call := newTestCall(t, map[string]any{})

	result, err := toolListAccounts().Handler(context.Background(), call)
	if err != nil || result.IsError {
		t.Fatalf("handler failed: %v %v", err, result)
	}
	payload := result.Structured.(map[string]any)
	accounts, _ := payload["accounts"].([]map[string]any)
	if len(accounts) != 1 {
		t.Fatalf("accounts = %#v", payload["accounts"])
	}
	if accounts[0]["name"] != "微信" {
		t.Fatalf("account name = %v", accounts[0]["name"])
	}
}

func TestResolveAccountAmbiguous(t *testing.T) {
	call := newTestCall(t, map[string]any{})
	userId := call.Principal.UserIDString()

	name := "信用卡"
	zero := int64(0)
	deal := int32(2)
	if err := db.AssetAccountCreate(&entity.AssetAccountORM{
		Name: &name, UserId: &userId, CurrentBalance: &zero, AccountType: &deal,
	}); err != nil {
		t.Fatalf("create second account: %v", err)
	}

	if _, _, _, err := resolveAccount(context.Background(), userId, "信"); err == nil ||
		!strings.Contains(err.Error(), "匹配到多个") {
		t.Fatalf("want ambiguity error, got %v", err)
	}

	id, resolved, _, err := resolveAccount(context.Background(), userId, "信用卡")
	if err != nil || resolved != "信用卡" || id == 0 {
		t.Fatalf("exact match failed: id=%v name=%v err=%v", id, resolved, err)
	}
}

func TestLogPurchaseDraftWithItems(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount":   22.3,
		"merchant": "永辉超市",
		"items": []any{
			map[string]any{"phrase": "挂面", "qty": 1.0, "unit": "包", "unit_price": 12.8},
			map[string]any{"phrase": "鸡蛋", "qty": 10.0, "unit": "个", "unit_price": 0.95, "amount": 9.5},
		},
	})

	result, err := toolLogPurchase().Handler(context.Background(), call)
	if err != nil || result.IsError {
		t.Fatalf("handler failed: %v %v", err, result)
	}
	payload := result.Structured.(map[string]any)
	if payload["draft"] != true {
		t.Fatalf("draft = %v, want true", payload["draft"])
	}
	if payload["item_count"] != 2 {
		t.Fatalf("item_count = %v", payload["item_count"])
	}

	receiptId := uint32(payload["receipt_id"].(uint32))
	receipt, items, err := db.ReceiptGetById(receiptId, "")
	if err != nil {
		t.Fatalf("load receipt: %v", err)
	}
	if amountOfReceipt(receipt) != 2230 {
		t.Fatalf("amount = %v, want 2230", amountOfReceipt(receipt))
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if transactionIdOfReceipt(receipt) != 0 {
		t.Fatalf("draft should not create transaction, got %d", transactionIdOfReceipt(receipt))
	}
}

func TestLogPurchaseNonDraftCreatesTransaction(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount":   22.3,
		"category": "餐饮",
		"account":  "微信",
		"draft":    false,
		"items": []any{
			map[string]any{"phrase": "挂面", "unit_price": 12.8},
			map[string]any{"phrase": "鸡蛋", "amount": 9.5},
		},
	})

	result, err := toolLogPurchase().Handler(context.Background(), call)
	if err != nil || result.IsError {
		t.Fatalf("handler failed: %v %v", err, result)
	}
	payload := result.Structured.(map[string]any)
	receiptId := payload["receipt_id"].(uint32)

	receipt, _, err := db.ReceiptGetById(receiptId, "")
	if err != nil {
		t.Fatalf("load receipt: %v", err)
	}
	if transactionIdOfReceipt(receipt) == 0 {
		t.Fatal("non-draft receipt should create a transaction")
	}

	list, total, e := services.TransactionList(context.Background(), call.Principal.UserIDString(),
		&native.TransactionListReq{})
	if e != nil {
		t.Fatalf("list transactions: %v", e.E)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("transactions = %d, want 1", total)
	}
	if list[0].GetAmount() != 2230 {
		t.Fatalf("transaction amount = %v, want 2230", list[0].GetAmount())
	}
}

func TestLogPurchaseAmountMismatch(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount": 100.0,
		"items": []any{
			map[string]any{"phrase": "挂面", "amount": 12.8},
		},
	})

	result, err := toolLogPurchase().Handler(context.Background(), call)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected mismatch error, got %#v", result.Structured)
	}
	if text := result.Content[0].Text; !strings.Contains(text, "对不上") &&
		!strings.Contains(text, "不匹配") {
		t.Fatalf("unexpected error text: %q", text)
	}
}

func amountOfReceipt(r *entity.ReceiptORM) int64 {
	if r == nil || r.Amount == nil {
		return 0
	}
	return *r.Amount
}

func transactionIdOfReceipt(r *entity.ReceiptORM) uint32 {
	if r == nil || r.TransactionId == nil {
		return 0
	}
	return *r.TransactionId
}

func TestListAndConfirmReceipt(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount": 22.3,
		"items": []any{
			map[string]any{"phrase": "挂面", "unit_price": 12.8},
			map[string]any{"phrase": "鸡蛋", "amount": 9.5},
		},
	})
	ctx := context.Background()

	created, err := toolLogPurchase().Handler(ctx, call)
	if err != nil || created.IsError {
		t.Fatalf("create draft: %v %v", err, created)
	}
	receiptId := created.Structured.(map[string]any)["receipt_id"].(uint32)

	// 草稿列表里应该有它
	listCall := &Call{
		Args:      map[string]any{"draft_only": true},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	listed, err := toolListReceipts().Handler(ctx, listCall)
	if err != nil || listed.IsError {
		t.Fatalf("list: %v %v", err, listed)
	}
	rows := listed.Structured.(map[string]any)["receipts"].([]map[string]any)
	if len(rows) != 1 || rows[0]["id"] != receiptId {
		t.Fatalf("receipts = %#v", rows)
	}

	// 确认：补上分类与账户
	confirmCall := &Call{
		Args:      map[string]any{"id": float64(receiptId), "category": "餐饮", "account": "微信"},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	confirmed, err := toolConfirmReceipt().Handler(ctx, confirmCall)
	if err != nil || confirmed.IsError {
		t.Fatalf("confirm: %v %v", err, confirmed)
	}
	payload := confirmed.Structured.(map[string]any)
	txId := payload["transaction_id"].(uint32)
	if txId == 0 {
		t.Fatal("confirm should create a transaction")
	}

	// 幂等：再确认一次仍是同一笔
	again, err := toolConfirmReceipt().Handler(ctx, confirmCall)
	if err != nil || again.IsError {
		t.Fatalf("confirm again: %v %v", err, again)
	}
	if again.Structured.(map[string]any)["transaction_id"] != txId {
		t.Fatalf("confirm is not idempotent: %#v", again.Structured)
	}

	// 确认后不再是草稿
	listed, err = toolListReceipts().Handler(ctx, listCall)
	if err != nil || listed.IsError {
		t.Fatalf("list after confirm: %v %v", err, listed)
	}
	if rows := listed.Structured.(map[string]any)["receipts"].([]map[string]any); len(rows) != 0 {
		t.Fatalf("draft should be gone, got %#v", rows)
	}
}

func TestConfirmReceiptWithoutCategoryFails(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount": 10.0,
		"items":  []any{map[string]any{"phrase": "纸巾", "amount": 10.0}},
	})
	ctx := context.Background()

	created, err := toolLogPurchase().Handler(ctx, call)
	if err != nil || created.IsError {
		t.Fatalf("create draft: %v %v", err, created)
	}
	receiptId := created.Structured.(map[string]any)["receipt_id"].(uint32)

	confirmCall := &Call{
		Args:      map[string]any{"id": float64(receiptId)},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	result, err := toolConfirmReceipt().Handler(ctx, confirmCall)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected error, got %#v", result.Structured)
	}
}

func TestLogPurchaseWithStock(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount":   22.3,
		"stock":    true,
		"draft":    false,
		"category": "餐饮",
		"account":  "微信",
		"items": []any{
			map[string]any{"phrase": "挂面", "qty": 1.0, "unit": "包", "unit_price": 12.8},
			map[string]any{"phrase": "鸡蛋", "qty": 10.0, "unit": "个", "unit_price": 0.95, "amount": 9.5},
		},
	})
	ctx := context.Background()

	result, err := toolLogPurchase().Handler(ctx, call)
	if err != nil || result.IsError {
		t.Fatalf("log_purchase: %v %v", err, result)
	}
	payload := result.Structured.(map[string]any)
	if payload["stock_added"] != 2 {
		t.Fatalf("stock_added = %v, want 2", payload["stock_added"])
	}

	searchCall := &Call{Args: map[string]any{}, Principal: call.Principal, Settings: call.Settings}
	searched, err := toolInventorySearch().Handler(ctx, searchCall)
	if err != nil || searched.IsError {
		t.Fatalf("search: %v %v", err, searched)
	}
	items := searched.Structured.(map[string]any)["items"].([]map[string]any)
	if len(items) != 2 {
		t.Fatalf("inventory items = %d, want 2", len(items))
	}

	byName := map[string]map[string]any{}
	for _, item := range items {
		byName[item["name"].(string)] = item
	}
	if byName["鸡蛋"]["qty"] != 10.0 {
		t.Fatalf("鸡蛋 qty = %v", byName["鸡蛋"]["qty"])
	}
}

func TestLogConsumeClearsStock(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount": 12.8,
		"stock":  true,
		"draft":  true,
		"items":  []any{map[string]any{"phrase": "挂面", "qty": 2.0, "unit": "包", "amount": 12.8}},
	})
	ctx := context.Background()

	if res, err := toolLogPurchase().Handler(ctx, call); err != nil || res.IsError {
		t.Fatalf("seed: %v %v", err, res)
	}

	consumeCall := &Call{
		Args:      map[string]any{"name": "挂面", "all": true},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	result, err := toolLogConsume().Handler(ctx, consumeCall)
	if err != nil || result.IsError {
		t.Fatalf("consume: %v %v", err, result)
	}
	payload := result.Structured.(map[string]any)
	if payload["consumed"] != 2.0 {
		t.Fatalf("consumed = %v, want 2", payload["consumed"])
	}
	if payload["remaining"] != 0.0 {
		t.Fatalf("remaining = %v, want 0", payload["remaining"])
	}
	if payload["now_zero"] != true {
		t.Fatalf("now_zero = %v", payload["now_zero"])
	}

	// 再消耗一次应该提示没库存
	again, err := toolLogConsume().Handler(ctx, consumeCall)
	if err != nil || again.IsError {
		t.Fatalf("consume again: %v %v", err, again)
	}
	if again.Structured.(map[string]any)["ok"] != false {
		t.Fatalf("expected empty stock, got %#v", again.Structured)
	}
}

func TestExpiringSoon(t *testing.T) {
	call := newTestCall(t, map[string]any{})
	userId := call.Principal.UserIDString()

	name, unit, status := "牛奶", "盒", "active"
	qty := 2.0
	expires := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	item := &entity.InventoryItemORM{UserId: &userId, Name: &name, BaseUnit: &unit}
	if err := db.InventoryItemCreate(item); err != nil {
		t.Fatalf("create item: %v", err)
	}
	if err := db.InventoryLotCreate(&entity.InventoryLotORM{
		UserId: &userId, ItemId: item.Id, Qty: &qty, InitialQty: &qty,
		Unit: &unit, ExpiresAt: &expires, Status: &status,
	}); err != nil {
		t.Fatalf("create lot: %v", err)
	}

	expiringCall := &Call{
		Args:      map[string]any{"days": 3.0},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	result, err := toolExpiringSoon().Handler(context.Background(), expiringCall)
	if err != nil || result.IsError {
		t.Fatalf("expiring: %v %v", err, result)
	}
	items := result.Structured.(map[string]any)["items"].([]map[string]any)
	if len(items) != 1 || items[0]["name"] != "牛奶" {
		t.Fatalf("expiring items = %#v", items)
	}
}

func TestSetExpiryAndMoveItem(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount": 50.0,
		"stock":  true,
		"draft":  true,
		"items":  []any{map[string]any{"phrase": "大米", "qty": 1.0, "unit": "袋", "amount": 50.0}},
	})
	ctx := context.Background()

	if res, err := toolLogPurchase().Handler(ctx, call); err != nil || res.IsError {
		t.Fatalf("seed: %v %v", err, res)
	}

	expires := time.Now().AddDate(0, 6, 0).Format("2006-01-02")
	expiryCall := &Call{
		Args:      map[string]any{"name": "大米", "expires_at": expires},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	if res, err := toolSetExpiry().Handler(ctx, expiryCall); err != nil || res.IsError {
		t.Fatalf("set_expiry: %v %v", err, res)
	}

	moveCall := &Call{
		Args:      map[string]any{"name": "大米", "location": "kitchen/cabinet-b"},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	if res, err := toolMoveItem().Handler(ctx, moveCall); err != nil || res.IsError {
		t.Fatalf("move_item: %v %v", err, res)
	}

	searchCall := &Call{
		Args:      map[string]any{"keyword": "大米"},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	res, err := toolInventorySearch().Handler(ctx, searchCall)
	if err != nil || res.IsError {
		t.Fatalf("search: %v %v", err, res)
	}
	items := res.Structured.(map[string]any)["items"].([]map[string]any)
	if len(items) != 1 {
		t.Fatalf("items = %#v", items)
	}
	if items[0]["expires_at"] != expires {
		t.Fatalf("expires_at = %v, want %s", items[0]["expires_at"], expires)
	}
	if items[0]["location"] != "kitchen/cabinet-b" {
		t.Fatalf("location = %v", items[0]["location"])
	}
	if items[0]["expires_in"].(int) < 170 {
		t.Fatalf("expires_in = %v, want ~180", items[0]["expires_in"])
	}
}

func TestPurchaseWithInlineExpiry(t *testing.T) {
	expires := time.Now().AddDate(0, 0, 3).Format("2006-01-02")
	call := newTestCall(t, map[string]any{
		"amount": 9.9,
		"stock":  true,
		"draft":  true,
		"items": []any{
			map[string]any{"phrase": "酸奶", "qty": 4.0, "unit": "盒", "amount": 9.9,
				"expires_at": expires, "location": "kitchen/fridge"},
		},
	})
	ctx := context.Background()

	res, err := toolLogPurchase().Handler(ctx, call)
	if err != nil || res.IsError {
		t.Fatalf("log_purchase: %v %v", err, res)
	}

	expiringCall := &Call{
		Args:      map[string]any{"days": 7.0},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	soon, err := toolExpiringSoon().Handler(ctx, expiringCall)
	if err != nil || soon.IsError {
		t.Fatalf("expiring: %v %v", err, soon)
	}
	items := soon.Structured.(map[string]any)["items"].([]map[string]any)
	if len(items) != 1 || items[0]["name"] != "酸奶" {
		t.Fatalf("expiring items = %#v", items)
	}
	if items[0]["location"] != "kitchen/fridge" {
		t.Fatalf("location = %v", items[0]["location"])
	}
}

func TestParseWhenMonthDayWithoutYear(t *testing.T) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	// 不带年份的月日按「最近一次」解释：默认当年，今年那天还没到就退回去年
	for _, offset := range []int{-40, -3, -1, 0, 1, 2, 5} {
		target := today.AddDate(0, 0, offset)
		want := target
		if target.After(today.AddDate(0, 0, 1)) {
			want = target.AddDate(-1, 0, 0)
		}
		inputs := []string{
			target.Format("01.02"),
			target.Format("01-02"),
			target.Format("01/02"),
			fmt.Sprintf("%d月%d日", int(target.Month()), target.Day()),
			fmt.Sprintf("%d月%d号", int(target.Month()), target.Day()),
		}
		for _, raw := range inputs {
			got, ok := parseWhen(raw)
			if !ok {
				t.Fatalf("parseWhen(%q) 失败", raw)
			}
			if !got.Equal(want) {
				t.Fatalf("parseWhen(%q) = %s，期望 %s", raw, got.Format("2006-01-02"), want.Format("2006-01-02"))
			}
		}
	}
}

func TestParseWhenExplicitYearWins(t *testing.T) {
	cases := map[string]string{
		"2024-12-08":  "2024-12-08",
		"2025/11/26":  "2025-11-26",
		"2024年12月8日":  "2024-12-08",
		"2025年11月26号": "2025-11-26",
	}
	for raw, want := range cases {
		got, ok := parseWhen(raw)
		if !ok {
			t.Fatalf("parseWhen(%q) 失败", raw)
		}
		if got.Format("2006-01-02") != want {
			t.Fatalf("parseWhen(%q) = %s，期望 %s", raw, got.Format("2006-01-02"), want)
		}
	}
}

func TestParseWhenRejectsImpossibleDates(t *testing.T) {
	// 47.73 / 13.40 是金额不是日期；2 月 30 日不存在；空串交给调用方兜底
	for _, raw := range []string{"47.73", "13.40", "2月30日", "", "上周三"} {
		if got, ok := parseWhen(raw); ok {
			t.Fatalf("parseWhen(%q) 不该解析成功，却得到 %s", raw, got.Format("2006-01-02"))
		}
	}
}

func TestParseWhenAheadMonthDayWithoutYear(t *testing.T) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	// 到期日按「下一次」解释：默认当年，今年那天已经过了就顺延到明年
	for _, offset := range []int{-40, -3, -2, 0, 1, 5, 40} {
		target := today.AddDate(0, 0, offset)
		want := target
		if target.Before(today.AddDate(0, 0, -1)) {
			want = target.AddDate(1, 0, 0)
		}
		raw := target.Format("01-02")
		got, ok := parseWhenAhead(raw)
		if !ok {
			t.Fatalf("parseWhenAhead(%q) 失败", raw)
		}
		if !got.Equal(want) {
			t.Fatalf("parseWhenAhead(%q) = %s，期望 %s", raw, got.Format("2006-01-02"), want.Format("2006-01-02"))
		}
	}
}
