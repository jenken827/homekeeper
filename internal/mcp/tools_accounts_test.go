package mcp

import (
	"context"
	"testing"

	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// addAccount 在测试库里补一个账户
func addAccount(t *testing.T, call *Call, name string) uint32 {
	t.Helper()
	id, e := services.AssetAccountCreate(context.Background(), call.Principal.UserIDString(),
		&native.AssetAccountCreateReq{Name: &name})
	if e != nil {
		t.Fatalf("create account %s: %v", name, e.E)
	}
	return id
}

func TestResolveAccountSmartUsesHint(t *testing.T) {
	call := newTestCall(t, nil)
	addAccount(t, call, "现金")

	id, name, guessed, _, err := resolveAccountSmart(context.Background(),
		call.Principal.UserIDString(), "", "用微信支付")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if name != "微信" || guessed {
		t.Fatalf("id=%d name=%q guessed=%v", id, name, guessed)
	}
}

func TestResolveAccountSmartGuessesRecent(t *testing.T) {
	call := newTestCall(t, nil)
	addAccount(t, call, "现金")

	// 记一笔在微信上，最近使用次数领先
	write := &Call{
		Args:      map[string]any{"amount": 12.0, "category": "餐饮", "account": "微信"},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	if result, err := toolLogExpense().Handler(context.Background(), write); err != nil || result.IsError {
		t.Fatalf("seed: %v %#v", err, result)
	}

	_, name, guessed, _, err := resolveAccountSmart(context.Background(),
		call.Principal.UserIDString(), "", "")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if name != "微信" || !guessed {
		t.Fatalf("name=%q guessed=%v", name, guessed)
	}
}

func TestResolveAccountSmartExplicitMismatchReturnsCandidates(t *testing.T) {
	call := newTestCall(t, nil)
	addAccount(t, call, "现金")

	_, _, _, candidates, err := resolveAccountSmart(context.Background(),
		call.Principal.UserIDString(), "不存在的卡", "")
	if err == nil {
		t.Fatal("expected error")
	}
	if len(candidates) == 0 {
		t.Fatalf("candidates empty, err=%v", err)
	}
}

func TestTransferMoneyCreatesTransfer(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"amount":       500.0,
		"from_account": "微信",
		"to_account":   "现金",
	})
	cashId := addAccount(t, call, "现金")
	_ = cashId

	result, err := toolTransferMoney().Handler(context.Background(), call)
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool error: %v", result.Content)
	}

	list, _, e := services.TransactionList(context.Background(), call.Principal.UserIDString(),
		&native.TransactionListReq{
			Page: ptrInt32(1), PageSize: ptrInt32(20),
			Type: native.TransactionType_TRANSFER.Enum(),
		})
	if e != nil {
		t.Fatalf("list: %v", e.E)
	}
	if len(list) != 1 {
		t.Fatalf("transfers = %d, want 1", len(list))
	}
	if list[0].GetTransferAccountName() != "现金" {
		t.Fatalf("to = %q", list[0].GetTransferAccountName())
	}
}

func TestCreateAccountAndUpdate(t *testing.T) {
	call := newTestCall(t, map[string]any{
		"name": "招商银行", "account_type": "normal", "balance": 1200.0,
	})
	result, err := toolCreateAccount().Handler(context.Background(), call)
	if err != nil || result.IsError {
		t.Fatalf("create: %v %#v", err, result)
	}
	payload := result.Structured.(map[string]any)
	if payload["name"] != "招商银行" {
		t.Fatalf("payload = %#v", payload)
	}

	update := &Call{
		Args:      map[string]any{"account": "招商银行", "balance": 800.0},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	result, err = toolUpdateAccount().Handler(context.Background(), update)
	if err != nil || result.IsError {
		t.Fatalf("update: %v %#v", err, result)
	}

	list, err := accounts(context.Background(), call.Principal.UserIDString())
	if err != nil {
		t.Fatalf("accounts: %v", err)
	}
	found := false
	for _, item := range list {
		if item.GetName() == "招商银行" {
			found = true
			if yuan(item.GetCurrentBalance()) != 800 {
				t.Fatalf("balance = %v", yuan(item.GetCurrentBalance()))
			}
		}
	}
	if !found {
		t.Fatal("new account not found")
	}
}
