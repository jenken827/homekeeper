package services

import (
	"context"
	"testing"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

const testUser = "1"

func setupDealTest(t *testing.T) context.Context {
	t.Helper()
	if _, err := db.NewTestDB("svc_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	return context.Background()
}

func newAccount(t *testing.T, name string, accountType native.AccountType) uint32 {
	t.Helper()
	uid := testUser
	tp := int32(accountType)
	zero := int64(0)
	acc := &entity.AssetAccountORM{
		Name: &name, UserId: &uid, CurrentBalance: &zero, AccountType: &tp,
	}
	if err := db.AssetAccountCreate(acc); err != nil {
		t.Fatal(err)
	}
	return *acc.Id
}

func newCategory(t *testing.T, name string) uint32 {
	t.Helper()
	uid := testUser
	cat := &entity.CategoryORM{Name: &name, UserId: &uid}
	if err := db.CategoryCreate(cat); err != nil {
		t.Fatal(err)
	}
	return *cat.Id
}

func entryRemaining(t *testing.T, entryId uint32) int64 {
	t.Helper()
	sums, err := db.DealAllocationSumByEntries([]uint32{entryId})
	if err != nil {
		t.Fatal(err)
	}
	entry, err := db.DealEntryGetById(entryId, testUser)
	if err != nil {
		t.Fatal(err)
	}
	return *entry.Amount - sums[entryId].Amount - sums[entryId].WriteOff
}

func transactionById(t *testing.T, id uint32) *entity.TransactionORM {
	t.Helper()
	tx, err := db.TransactionGetById(id, testUser)
	if err != nil {
		t.Fatal(err)
	}
	return tx
}

// 普通账户上的应收事项：发生交易是支出，且不计入收支统计
func TestDealEntryCreateOnNormalAccount(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(10000)
	direction := native.DealDirection_RECEIVABLE
	kind := native.DealKind_LOAN
	id, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &direction, Kind: &kind, Amount: &amount, AssetAccountId: &acc,
		Counterparty: servicesStrPtr("张三"), RecordDate: servicesStrPtr("2026-10-02"),
	})
	if err != nil {
		t.Fatalf("创建往来事项失败: %v", err)
	}

	entry, gerr := db.DealEntryGetById(id, testUser)
	if gerr != nil {
		t.Fatal(gerr)
	}
	if entry.TransactionId == nil {
		t.Fatal("事项没有关联发生交易")
	}
	tx := transactionById(t, *entry.TransactionId)
	if native.TransactionType(*tx.Type) != native.TransactionType_EXPENSE {
		t.Errorf("应收的发生交易应为支出, got %v", *tx.Type)
	}
	if tx.ExcludeFromStats == nil || !*tx.ExcludeFromStats {
		t.Error("普通账户上的往来本金交易应排除收支统计")
	}
}

// 往来型账户（先用后付）上的消费：发生交易是支出，但要计入收支统计
func TestDealEntryCreateOnDealAccount(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "信用卡", native.AccountType_DEAL)
	cat := newCategory(t, "餐饮")

	amount := int64(3200)
	direction := native.DealDirection_PAYABLE
	kind := native.DealKind_PAY_LATER
	id, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &direction, Kind: &kind, Amount: &amount,
		AssetAccountId: &acc, CategoryId: &cat, RecordDate: servicesStrPtr("2026-10-02"),
	})
	if err != nil {
		t.Fatalf("创建往来事项失败: %v", err)
	}
	entry, _ := db.DealEntryGetById(id, testUser)
	tx := transactionById(t, *entry.TransactionId)
	if native.TransactionType(*tx.Type) != native.TransactionType_EXPENSE {
		t.Errorf("先用后付消费应为支出, got %v", *tx.Type)
	}
	if tx.ExcludeFromStats != nil && *tx.ExcludeFromStats {
		t.Error("先用后付消费是真实消费，应计入收支统计")
	}
	if tx.CategoryId == nil || *tx.CategoryId != cat {
		t.Error("发生交易应带上分类")
	}
}

// 流水页在往来型账户上记一笔支出 -> 自动镜像出应付往来事项
func TestTransactionOnDealAccountMirrorsEntry(t *testing.T) {
	ctx := setupDealTest(t)
	dealAcc := newAccount(t, "信用卡", native.AccountType_DEAL)
	cat := newCategory(t, "购物")

	amount := int64(8800)
	expense := native.TransactionType_EXPENSE
	txId, err := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
		Amount: &amount, Type: &expense, CategoryId: &cat, AssetAccountId: &dealAcc,
		RecordDate: servicesStrPtr("2026-10-05"),
	})
	if err != nil {
		t.Fatalf("创建交易失败: %v", err)
	}

	entry, gerr := db.DealEntryGetByTransactionId(txId, testUser)
	if gerr != nil {
		t.Fatalf("未自动生成往来镜像: %v", gerr)
	}
	if native.DealDirection(*entry.Direction) != native.DealDirection_PAYABLE {
		t.Errorf("先用后付消费镜像应为应付, got %v", *entry.Direction)
	}
	if native.DealKind(*entry.Kind) != native.DealKind_PAY_LATER {
		t.Errorf("镜像场景应为先用后付, got %v", *entry.Kind)
	}
	if *entry.Amount != amount {
		t.Errorf("镜像金额 = %d, 期望 %d", *entry.Amount, amount)
	}

	// 删除交易 -> 镜像随之删除
	if err := TransactionDelete(ctx, testUser, &native.TransactionDeleteReq{Id: &txId}); err != nil {
		t.Fatalf("删除交易失败: %v", err)
	}
	if _, err := db.DealEntryGetByTransactionId(txId, testUser); err == nil {
		t.Error("删除交易后镜像事项应被清理")
	}
}

// 转账还款到往来型账户 -> 自动生成结算单并按 FIFO 核销
func TestTransferIntoDealAccountMirrorsSettlement(t *testing.T) {
	ctx := setupDealTest(t)
	cash := newAccount(t, "储蓄卡", native.AccountType_NORMAL)
	card := newAccount(t, "信用卡", native.AccountType_DEAL)
	cat := newCategory(t, "餐饮")

	// 两笔消费：1000（10-01）、2000（10-05）
	mk := func(amount int64, date string) uint32 {
		payable := native.DealDirection_PAYABLE
		kind := native.DealKind_PAY_LATER
		id, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
			Direction: &payable, Kind: &kind, Amount: &amount,
			AssetAccountId: &card, CategoryId: &cat, RecordDate: &date,
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := mk(1000, "2026-10-01")
	second := mk(2000, "2026-10-05")

	// 还 1500 -> 应把 10-01 的 1000 全额核销，再核销 10-05 的 500
	repay := int64(1500)
	transfer := native.TransactionType_TRANSFER
	_, err := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
		Amount: &repay, Type: &transfer, AssetAccountId: &cash, TransferAccountId: &card,
		RecordDate: servicesStrPtr("2026-10-20"),
	})
	if err != nil {
		t.Fatalf("创建还款转账失败: %v", err)
	}

	if r := entryRemaining(t, first); r != 0 {
		t.Errorf("较早的消费应被优先核销, 剩余 %d", r)
	}
	if r := entryRemaining(t, second); r != 1500 {
		t.Errorf("较晚的消费剩余 = %d, 期望 1500", r)
	}

	// 结算单应存在且金额为 1500
	list, _, lerr := db.DealSettlementList(testUser, nil, nil, 1, 50)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if len(list) != 1 {
		t.Fatalf("期望 1 张结算单, 实际 %d", len(list))
	}
	if *list[0].Amount != 1500 {
		t.Errorf("结算单金额 = %d, 期望 1500", *list[0].Amount)
	}
	if list[0].TransferAccountId == nil || *list[0].TransferAccountId != card {
		t.Error("结算单应记录转账目标账户（信用卡）")
	}
}

// 利息：本金与利息拆两笔，本金不计统计、利息计入统计
func TestSettlementWithInterest(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	loan := int64(50000)
	receivable := native.DealDirection_RECEIVABLE
	kind := native.DealKind_LOAN
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Kind: &kind, Amount: &loan,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	total := int64(50500)
	fee := int64(500)
	allocAmount := int64(50000)
	allocWriteOff := int64(0)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, Fee: &fee, AssetAccountId: &acc,
		RecordDate: servicesStrPtr("2026-12-31"),
		Allocations: []*native.DealAllocationInput{
			{EntryId: &entryId, Amount: &allocAmount, WriteOff: &allocWriteOff},
		},
	}); err != nil {
		t.Fatalf("创建结算失败: %v", err)
	}

	if r := entryRemaining(t, entryId); r != 0 {
		t.Errorf("本金应结清, 剩余 %d", r)
	}

	list, _, lerr := db.DealSettlementList(testUser, nil, nil, 1, 50)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if len(list) != 1 {
		t.Fatalf("期望 1 张结算单, 实际 %d", len(list))
	}
	s := list[0]
	if s.PrincipalTransactionId == nil || s.FeeTransactionId == nil {
		t.Fatal("本金与利息应各有一笔交易")
	}
	principal := transactionById(t, *s.PrincipalTransactionId)
	feeTx := transactionById(t, *s.FeeTransactionId)
	if *principal.Amount != 50000 {
		t.Errorf("本金交易金额 = %d, 期望 50000", *principal.Amount)
	}
	if principal.ExcludeFromStats == nil || !*principal.ExcludeFromStats {
		t.Error("本金交易应排除统计")
	}
	if *feeTx.Amount != 500 {
		t.Errorf("利息交易金额 = %d, 期望 500", *feeTx.Amount)
	}
	if feeTx.ExcludeFromStats != nil && *feeTx.ExcludeFromStats {
		t.Error("利息是真实收支，应计入统计")
	}
	if native.TransactionType(*feeTx.Type) != native.TransactionType_INCOME {
		t.Errorf("应收的利息应为收入, got %v", *feeTx.Type)
	}
}

// 减免结清：少还也结清
func TestSettlementWriteOff(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(1000)
	receivable := native.DealDirection_RECEIVABLE
	kind := native.DealKind_LOAN
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Kind: &kind, Amount: &amount,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	total := int64(800)
	fee := int64(0)
	allocAmount := int64(800)
	writeOff := int64(200)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, Fee: &fee, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{
			{EntryId: &entryId, Amount: &allocAmount, WriteOff: &writeOff},
		},
	}); err != nil {
		t.Fatalf("创建减免结算失败: %v", err)
	}
	if r := entryRemaining(t, entryId); r != 0 {
		t.Errorf("减免后应结清, 剩余 %d", r)
	}
}

// 结算金额必须全部核销
func TestSettlementRequiresFullAllocation(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(1000)
	receivable := native.DealDirection_RECEIVABLE
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &amount, AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	total := int64(1000)
	allocAmount := int64(600) // 少核销 400 且没有利息
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{{EntryId: &entryId, Amount: &allocAmount}},
	}); err == nil {
		t.Error("未全额核销应当报错")
	}
}

// 已核销的事项不允许直接删除
// 已核销的事项可以删：先解绑它的核销明细，删完自动重跑受影响结算单的 FIFO
func TestDealEntryDeleteUnbindsAndReallocates(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)
	receivable := native.DealDirection_RECEIVABLE

	// 两笔应收：先还掉最早那笔，剩第二笔
	early := int64(1000)
	late := int64(2000)
	e1, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &early, AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	e2, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &late, AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-02-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	total := int64(1000)
	allocAmount := int64(1000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{{EntryId: &e1, Amount: &allocAmount}},
	}); err != nil {
		t.Fatal(err)
	}
	if got := entryRemaining(t, e1); got != 0 {
		t.Fatalf("前置条件不成立：e1 应已结清, 实际剩余 %d", got)
	}

	// 删掉 e1（已核销）——不应被拒绝
	if err := DealEntryDelete(ctx, testUser, &native.DealEntryDeleteReq{Id: &e1}); err != nil {
		t.Fatalf("已核销的事项应当可以删除（解绑后重核销）: %v", err)
	}

	if _, err := db.DealEntryGetById(e1, testUser); err == nil {
		t.Error("e1 应已被删除")
	}

	// 结算单金额不变，核销额度应重新落到 e2 上
	sList, _, listErr := db.DealSettlementList(testUser, nil, &receivable, 1, 10)
	if listErr != nil {
		t.Fatal(listErr)
	}
	if len(sList) != 1 {
		t.Fatalf("结算单数 = %d, 期望 1", len(sList))
	}
	if got := settlementAllocated(t, *sList[0].Id); got != 1000 {
		t.Errorf("重新核销后已核销 = %d, 期望 1000（应落到 e2 上）", got)
	}
	if got := entryRemaining(t, e2); got != 1000 {
		t.Errorf("e2 剩余 = %d, 期望 1000（被 1000 冲抵）", got)
	}
}

// 在流水页编辑「借贷发生交易」时，往来事项必须跟着更新，而不是被删掉
func TestEditLoanOccurrenceTransactionKeepsEntry(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(10000)
	receivable := native.DealDirection_RECEIVABLE
	kind := native.DealKind_LOAN
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Kind: &kind, Amount: &amount,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := db.DealEntryGetById(entryId, testUser)
	txId := *entry.TransactionId

	newAmount := int64(8000)
	if err := TransactionUpdate(ctx, testUser, &native.TransactionUpdateReq{
		Id: &txId, Amount: &newAmount,
	}); err != nil {
		t.Fatalf("编辑发生交易失败: %v", err)
	}

	got, gerr := db.DealEntryGetById(entryId, testUser)
	if gerr != nil {
		t.Fatalf("编辑交易后往来事项消失了: %v", gerr)
	}
	if *got.Amount != newAmount {
		t.Errorf("事项金额未跟随交易更新: got %d want %d", *got.Amount, newAmount)
	}
}

// 编辑「还款转账」时，结算单必须原地重算核销，而不是消失
func TestEditRepaymentTransactionKeepsSettlement(t *testing.T) {
	ctx := setupDealTest(t)
	cash := newAccount(t, "储蓄卡", native.AccountType_NORMAL)
	card := newAccount(t, "信用卡", native.AccountType_DEAL)
	cat := newCategory(t, "餐饮")

	spend := int64(3000)
	payable := native.DealDirection_PAYABLE
	kind := native.DealKind_PAY_LATER
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &payable, Kind: &kind, Amount: &spend,
		AssetAccountId: &card, CategoryId: &cat, RecordDate: servicesStrPtr("2026-10-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	repay := int64(3000)
	transfer := native.TransactionType_TRANSFER
	txId, err := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
		Amount: &repay, Type: &transfer, AssetAccountId: &cash,
		TransferAccountId: &card, RecordDate: servicesStrPtr("2026-10-10"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if r := entryRemaining(t, entryId); r != 0 {
		t.Fatalf("还款后应结清, 剩余 %d", r)
	}

	// 把还款金额改成 2000
	newRepay := int64(2000)
	if err := TransactionUpdate(ctx, testUser, &native.TransactionUpdateReq{
		Id: &txId, Amount: &newRepay,
	}); err != nil {
		t.Fatalf("编辑还款交易失败: %v", err)
	}

	list, _, lerr := db.DealSettlementList(testUser, nil, nil, 1, 50)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if len(list) != 1 {
		t.Fatalf("编辑后结算单消失, 剩 %d 张", len(list))
	}
	if *list[0].Amount != 2000 {
		t.Errorf("结算单金额未跟随更新: got %d want 2000", *list[0].Amount)
	}
	if r := entryRemaining(t, entryId); r != 1000 {
		t.Errorf("事项剩余 = %d, 期望 1000", r)
	}
}

// 删除结算单的本金交易 -> 结算单与核销撤销，事项重新未结清
func TestDeleteSettlementPrincipalReopensEntry(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(1000)
	receivable := native.DealDirection_RECEIVABLE
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &amount,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	total := int64(1000)
	alloc := int64(1000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{{EntryId: &entryId, Amount: &alloc}},
	}); err != nil {
		t.Fatal(err)
	}
	list, _, _ := db.DealSettlementList(testUser, nil, nil, 1, 50)
	principalId := *list[0].PrincipalTransactionId

	if err := TransactionDelete(ctx, testUser, &native.TransactionDeleteReq{Id: &principalId}); err != nil {
		t.Fatalf("删除结算本金交易失败: %v", err)
	}
	left, _, _ := db.DealSettlementList(testUser, nil, nil, 1, 50)
	if len(left) != 0 {
		t.Errorf("删除本金交易后结算单应被撤销, 剩 %d 张", len(left))
	}
	if r := entryRemaining(t, entryId); r != 1000 {
		t.Errorf("事项应重新未结清, 剩余 = %d", r)
	}
}

// 利息交易不能单独删除
func TestDeleteFeeTransactionBlocked(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(5000)
	receivable := native.DealDirection_RECEIVABLE
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &amount,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	total := int64(5500)
	fee := int64(500)
	alloc := int64(5000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, Fee: &fee, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{{EntryId: &entryId, Amount: &alloc}},
	}); err != nil {
		t.Fatal(err)
	}
	list, _, _ := db.DealSettlementList(testUser, nil, nil, 1, 50)
	feeTxId := *list[0].FeeTransactionId

	if err := TransactionDelete(ctx, testUser, &native.TransactionDeleteReq{Id: &feeTxId}); err == nil {
		t.Error("利息交易应当禁止单独删除")
	}
}

// 往来账户上的交易改方向（支出 <-> 收入）应当被拒绝
func TestFlipDirectionOnDealAccountBlocked(t *testing.T) {
	ctx := setupDealTest(t)
	card := newAccount(t, "信用卡", native.AccountType_DEAL)
	cat := newCategory(t, "购物")

	amount := int64(500)
	expense := native.TransactionType_EXPENSE
	txId, err := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
		Amount: &amount, Type: &expense, CategoryId: &cat,
		AssetAccountId: &card, RecordDate: servicesStrPtr("2026-10-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	income := native.TransactionType_INCOME
	if err := TransactionUpdate(ctx, testUser, &native.TransactionUpdateReq{
		Id: &txId, Type: &income,
	}); err == nil {
		t.Error("把往来账户上的消费改成收入应当被拒绝")
	}
}

// 删除已核销事项的发生交易应当被拦截
func TestDeleteSettledEntryTransactionBlocked(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(1000)
	receivable := native.DealDirection_RECEIVABLE
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &amount,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := db.DealEntryGetById(entryId, testUser)
	txId := *entry.TransactionId

	total := int64(1000)
	alloc := int64(1000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{{EntryId: &entryId, Amount: &alloc}},
	}); err != nil {
		t.Fatal(err)
	}

	if err := TransactionDelete(ctx, testUser, &native.TransactionDeleteReq{Id: &txId}); err == nil {
		t.Error("已核销事项的发生交易应当禁止删除")
	}
}

// 删除未核销事项的发生交易 -> 事项一并消失（删除侧是允许的）
func TestDeleteUnsettledEntryTransactionRemovesEntry(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	amount := int64(1000)
	receivable := native.DealDirection_RECEIVABLE
	entryId, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &receivable, Amount: &amount,
		AssetAccountId: &acc, RecordDate: servicesStrPtr("2026-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := db.DealEntryGetById(entryId, testUser)
	txId := *entry.TransactionId

	if err := TransactionDelete(ctx, testUser, &native.TransactionDeleteReq{Id: &txId}); err != nil {
		t.Fatalf("删除发生交易失败: %v", err)
	}
	if _, gerr := db.DealEntryGetById(entryId, testUser); gerr == nil {
		t.Error("删除未核销事项的发生交易后，事项应一并消失")
	}
}

// ---------------- 结算范围与自动核销 ----------------

// newPayableEntry 建一条应付事项，返回 id
func newPayableEntry(t *testing.T, acc uint32, counterparty string, amount int64, date string) uint32 {
	t.Helper()
	d := native.DealDirection_PAYABLE
	k := native.DealKind_OTHER
	id, err := DealEntryCreate(context.Background(), testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &amount, AssetAccountId: &acc,
		Counterparty: servicesStrPtr(counterparty), RecordDate: &date,
	})
	if err != nil {
		t.Fatalf("创建应付事项失败: %v", err)
	}
	return id
}

// TestAutoFifoLimitedToScopeAccount 回归：自动核销必须只冲抵指定往来账户的事项
//
// 曾经的实现只按「方向」取候选集，于是「还信用卡」会把钱冲抵到同一方向上
// 更早的个人借款上（往来页里 ¥50,000 的借入就排在信用卡消费前面）。
func TestAutoFifoLimitedToScopeAccount(t *testing.T) {
	ctx := setupDealTest(t)
	loanAcc := newAccount(t, "支付宝", native.AccountType_NORMAL)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payAcc := newAccount(t, "招商银行", native.AccountType_NORMAL)

	// 更早的个人借款（应付，另一个账户）
	loanId := newPayableEntry(t, loanAcc, "路", 5000000, "2025-10-29")
	// 信用卡消费（应付，更晚）
	cardId := newPayableEntry(t, cardAcc, "招商信用卡", 30000, "2026-08-20")

	d := native.DealDirection_PAYABLE
	amount := int64(30000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &payAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{AssetAccountId: &cardAcc},
	}); err != nil {
		t.Fatalf("自动核销失败: %v", err)
	}

	if got := entryRemaining(t, cardId); got != 0 {
		t.Errorf("信用卡事项剩余 = %d, 期望 0（应被核销）", got)
	}
	if got := entryRemaining(t, loanId); got != 5000000 {
		t.Errorf("个人借款剩余 = %d, 期望 5000000（不能被信用卡还款冲抵）", got)
	}
}

// TestAutoFifoRejectsAmountOverRemaining 金额超过范围内未结清余额时必须报错
func TestAutoFifoRejectsAmountOverRemaining(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payAcc := newAccount(t, "招商银行", native.AccountType_NORMAL)
	newPayableEntry(t, cardAcc, "招商信用卡", 10000, "2026-08-20")

	d := native.DealDirection_PAYABLE
	amount := int64(20000) // 比未结清多 10000
	err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &payAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{AssetAccountId: &cardAcc},
	})
	if err == nil {
		t.Fatal("金额超过未结清余额时应当报错")
	}
}

// TestAutoFifoScopeByDateRange 按账单周期圈定范围
func TestAutoFifoScopeByDateRange(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payAcc := newAccount(t, "招商银行", native.AccountType_NORMAL)

	inCycle := newPayableEntry(t, cardAcc, "招商信用卡", 10000, "2026-09-15")
	before := newPayableEntry(t, cardAcc, "招商信用卡", 20000, "2026-08-15")

	d := native.DealDirection_PAYABLE
	amount := int64(10000)
	from, to := "2026-09-01", "2026-09-30"
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &payAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope: &native.DealSettleScope{
			AssetAccountId: &cardAcc, DateFrom: &from, DateTo: &to,
		},
	}); err != nil {
		t.Fatalf("按周期结算失败: %v", err)
	}

	if got := entryRemaining(t, inCycle); got != 0 {
		t.Errorf("周期内事项剩余 = %d, 期望 0", got)
	}
	if got := entryRemaining(t, before); got != 20000 {
		t.Errorf("周期外事项剩余 = %d, 期望 20000（不该被冲抵）", got)
	}
}

// TestAutoFifoSingleEntry 单笔结算只动这一条
func TestAutoFifoSingleEntry(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payAcc := newAccount(t, "招商银行", native.AccountType_NORMAL)

	older := newPayableEntry(t, cardAcc, "招商信用卡", 5000, "2026-08-01")
	target := newPayableEntry(t, cardAcc, "招商信用卡", 8000, "2026-08-20")

	d := native.DealDirection_PAYABLE
	amount := int64(8000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &payAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{EntryId: &target},
	}); err != nil {
		t.Fatalf("单笔结算失败: %v", err)
	}

	if got := entryRemaining(t, target); got != 0 {
		t.Errorf("目标事项剩余 = %d, 期望 0", got)
	}
	if got := entryRemaining(t, older); got != 5000 {
		t.Errorf("更早的事项剩余 = %d, 期望 5000（单笔结算不该动它）", got)
	}
}

// ---------------- 分组视图 ----------------

func TestDealEntryGroupList(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	loanAcc := newAccount(t, "支付宝", native.AccountType_NORMAL)

	newPayableEntry(t, cardAcc, "招商信用卡", 1000, "2026-08-01")
	newPayableEntry(t, cardAcc, "招商信用卡", 2000, "2026-08-02")
	newPayableEntry(t, cardAcc, "招商信用卡", 3000, "2026-08-03")
	loanId := newPayableEntry(t, loanAcc, "路", 5000000, "2025-10-29")

	_ = ctx
	data, e := DealEntryGroupList(context.Background(), testUser, &native.DealEntryGroupListReq{})
	if e != nil {
		t.Fatalf("分组失败: %v", e)
	}
	if len(data.List) != 2 {
		t.Fatalf("分组数 = %d, 期望 2", len(data.List))
	}

	byAcc := map[uint32]*native.DealEntryGroup{}
	for _, g := range data.List {
		byAcc[g.GetAssetAccountId()] = g
	}

	card := byAcc[cardAcc]
	if card == nil {
		t.Fatal("缺少信用卡分组")
	}
	if card.GetCount() != 3 || card.GetTotalAmount() != 6000 {
		t.Errorf("信用卡分组: count=%d total=%d, 期望 3 / 6000", card.GetCount(), card.GetTotalAmount())
	}
	if card.Single != nil {
		t.Error("3 条的分组不该带单条明细")
	}

	loan := byAcc[loanAcc]
	if loan == nil {
		t.Fatal("缺少借款分组")
	}
	if loan.Single == nil || loan.Single.GetId() != loanId {
		t.Error("只有一条的分组应直接带上明细")
	}
	if loan.Single.GetCounterparty() != "路" {
		t.Errorf("单条明细对象 = %q, 期望 路", loan.Single.GetCounterparty())
	}
}

// TestDealEntryGroupExcludesSettledByDefault 默认不展示已结清
func TestDealEntryGroupExcludesSettledByDefault(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payAcc := newAccount(t, "招商银行", native.AccountType_NORMAL)
	entryId := newPayableEntry(t, cardAcc, "招商信用卡", 10000, "2026-08-01")

	d := native.DealDirection_PAYABLE
	amount := int64(10000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &payAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{EntryId: &entryId},
	}); err != nil {
		t.Fatalf("结算失败: %v", err)
	}

	data, e := DealEntryGroupList(context.Background(), testUser, &native.DealEntryGroupListReq{})
	if e != nil {
		t.Fatal(e)
	}
	if len(data.List) != 0 {
		t.Errorf("默认口径应无分组（唯一一条已结清）, 实际 %d", len(data.List))
	}

	inc := true
	data, e = DealEntryGroupList(context.Background(), testUser, &native.DealEntryGroupListReq{
		IncludeSettled: &inc,
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(data.List) != 1 || data.List[0].GetCount() != 1 {
		t.Errorf("包含已结清时应返回 1 个分组, 实际 %d", len(data.List))
	}
}

// ---------------- 历史交易补建往来镜像 ----------------

// rawTx 直接落库一条交易（不走 services，因此不会触发镜像），模拟「改成往来型之前」的历史数据
func rawTx(t *testing.T, accountId uint32, txType native.TransactionType, amount int64, date string, transferId uint32) uint32 {
	t.Helper()
	uid := testUser
	d, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	tp := int32(txType)
	orm := &entity.TransactionORM{
		UserId: &uid, Type: &tp, Amount: &amount,
		AssetAccountId: &accountId, RecordDate: &d,
	}
	if transferId > 0 {
		orm.TransferAccountId = &transferId
	}
	if err := db.TransactionCreate(orm, nil); err != nil {
		t.Fatal(err)
	}
	return *orm.Id
}

// TestBackfillDealMirrorsReplaysChronologically 历史回放：先建事项，还款再 FIFO 冲抵，
// 且只冲抵同一个往来账户的账（不能碰另一账户更早的借款）
func TestBackfillDealMirrorsReplaysChronologically(t *testing.T) {
	setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	bankAcc := newAccount(t, "招商银行", native.AccountType_NORMAL)
	loanAcc := newAccount(t, "支付宝", native.AccountType_NORMAL)

	// 另一账户上更早的个人借款，走正常路径（会建镜像）
	newPayableEntry(t, loanAcc, "路", 5000000, "2025-10-29")

	// 信用卡历史消费（无镜像）
	rawTx(t, cardAcc, native.TransactionType_EXPENSE, 30000, "2026-08-01", 0)
	rawTx(t, cardAcc, native.TransactionType_EXPENSE, 20000, "2026-08-05", 0)
	// 之后还款 40000（转出账户=招商银行，转入=信用卡）
	rawTx(t, bankAcc, native.TransactionType_TRANSFER, 40000, "2026-08-10", cardAcc)
	// 还款之后又消费 5000
	rawTx(t, cardAcc, native.TransactionType_EXPENSE, 5000, "2026-08-20", 0)

	BackfillDealMirrors()

	// 3 条消费应各建一条事项
	data, e := DealEntryGroupList(context.Background(), testUser, &native.DealEntryGroupListReq{
		AssetAccountId: &cardAcc,
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(data.List) != 1 {
		t.Fatalf("信用卡分组数 = %d, 期望 1", len(data.List))
	}
	g := data.List[0]
	if g.GetCount() != 3 {
		t.Errorf("补建后事项数 = %d, 期望 3", g.GetCount())
	}
	// 40000 还款按 FIFO 冲掉 08-01 的 30000 + 08-05 的 10000，剩 10000 + 08-20 的 5000
	if g.GetTotalRemaining() != 15000 {
		t.Errorf("未结清余额 = %d, 期望 15000", g.GetTotalRemaining())
	}

	// 个人借款不能被这笔还款碰到
	loan, _, err := db.DealEntryList(testUser, db.DealEntryFilter{AssetAccountId: &loanAcc}, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(loan) != 1 {
		t.Fatalf("借款事项数 = %d, 期望 1", len(loan))
	}
	sums, err := db.DealAllocationSumByEntries([]uint32{*loan[0].Id})
	if err != nil {
		t.Fatal(err)
	}
	if sums[*loan[0].Id].Amount != 0 {
		t.Errorf("个人借款被核销了 %d，期望 0（不能跨账户冲抵）", sums[*loan[0].Id].Amount)
	}
}

// TestBackfillDealMirrorsIsIdempotent 重复执行不重复建账
func TestBackfillDealMirrorsIsIdempotent(t *testing.T) {
	setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	rawTx(t, cardAcc, native.TransactionType_EXPENSE, 30000, "2026-08-01", 0)

	BackfillDealMirrors()
	BackfillDealMirrors()

	_, total, err := db.DealEntryList(testUser, db.DealEntryFilter{IncludeSettled: true}, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Errorf("事项数 = %d, 期望 1（补建必须幂等）", total)
	}
}

// ---------------- 往来型账户之间的转账：两侧都要镜像 ----------------

// newTransfer 建一笔转账交易（走 services，会触发镜像）
func newTransfer(t *testing.T, from, to uint32, amount int64, date string) uint32 {
	t.Helper()
	id, err := TransactionCreate(context.Background(), testUser, &native.TransactionCreateReq{
		Type:              native.TransactionType_TRANSFER.Enum(),
		Amount:            servicesInt64Ptr(amount),
		AssetAccountId:    &from,
		TransferAccountId: &to,
		RecordDate:        &date,
	})
	if err != nil {
		t.Fatalf("创建转账失败: %v", err)
	}
	return id
}

func entryByTransaction(t *testing.T, txId uint32) *entity.DealEntryORM {
	t.Helper()
	e, err := db.DealEntryGetByTransactionId(txId, testUser)
	if err != nil {
		return nil
	}
	return e
}

func settlementByTransaction(t *testing.T, txId uint32) *entity.DealSettlementORM {
	t.Helper()
	s, err := db.DealSettlementGetByTransactionIdTx(db.GetDB(), txId)
	if err != nil {
		return nil
	}
	return s
}

// TestTransferBetweenDealAccountsMirrorsBothSides
//
// 用信用卡还先用后付：信用卡欠款要增加（事项），先用后付欠款要减少（结算）。
// 早期实现只镜像转入方，信用卡那侧漏记。
func TestTransferBetweenDealAccountsMirrorsBothSides(t *testing.T) {
	setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payLaterAcc := newAccount(t, "拼多多先用后付", native.AccountType_DEAL)

	// 先用后付先有一笔消费
	d := native.DealDirection_PAYABLE
	k := native.DealKind_PAY_LATER
	amt := int64(8514)
	if _, err := DealEntryCreate(context.Background(), testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &amt, AssetAccountId: &payLaterAcc,
		Counterparty: servicesStrPtr("给建恒衡买玩具"), RecordDate: servicesStrPtr("2026-05-16"),
	}); err != nil {
		t.Fatal(err)
	}

	// 信用卡替先用后付还款
	txId := newTransfer(t, cardAcc, payLaterAcc, 8514, "2026-05-26")

	// 信用卡侧：欠款增加 -> 事项
	entry := entryByTransaction(t, txId)
	if entry == nil {
		t.Fatal("信用卡侧应生成一条往来事项（欠款增加）")
	}
	if entry.AssetAccountId == nil || *entry.AssetAccountId != cardAcc {
		t.Errorf("事项应挂在信用卡上, 实际 %v", entry.AssetAccountId)
	}
	if entry.Amount == nil || *entry.Amount != 8514 {
		t.Errorf("事项金额 = %v, 期望 8514", entry.Amount)
	}

	// 先用后付侧：欠款减少 -> 结算，且 FIFO 冲掉那笔消费
	settlement := settlementByTransaction(t, txId)
	if settlement == nil {
		t.Fatal("先用后付侧应生成一张结算单（欠款减少）")
	}
	if settlement.TransferAccountId == nil || *settlement.TransferAccountId != payLaterAcc {
		t.Errorf("结算单被冲抵账户 = %v, 期望 %d", settlement.TransferAccountId, payLaterAcc)
	}

	// 先用后付的那笔消费应被冲平
	group, e := DealEntryGroupList(context.Background(), testUser, &native.DealEntryGroupListReq{
		AssetAccountId: &payLaterAcc,
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(group.List) != 0 {
		t.Errorf("先用后付应已结清（分组默认不展示已结清）, 实际还有 %d 个分组", len(group.List))
	}
}

// TestTransferBetweenDealAccountsDeleteRemovesBothSides 删除交易要撤掉两侧镜像
func TestTransferBetweenDealAccountsDeleteRemovesBothSides(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payLaterAcc := newAccount(t, "拼多多先用后付", native.AccountType_DEAL)

	d := native.DealDirection_PAYABLE
	k := native.DealKind_PAY_LATER
	amt := int64(8514)
	if _, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &amt, AssetAccountId: &payLaterAcc,
		Counterparty: servicesStrPtr("玩具"), RecordDate: servicesStrPtr("2026-05-16"),
	}); err != nil {
		t.Fatal(err)
	}
	txId := newTransfer(t, cardAcc, payLaterAcc, 8514, "2026-05-26")
	if entryByTransaction(t, txId) == nil || settlementByTransaction(t, txId) == nil {
		t.Fatal("前置条件不成立：两侧镜像都应存在")
	}

	if err := TransactionDelete(ctx, testUser, &native.TransactionDeleteReq{Id: &txId}); err != nil {
		t.Fatalf("删除转账失败: %v", err)
	}
	if entryByTransaction(t, txId) != nil {
		t.Error("删除后信用卡侧的事项应被撤掉")
	}
	if settlementByTransaction(t, txId) != nil {
		t.Error("删除后先用后付侧的结算单应被撤掉")
	}
}

// TestTransferBetweenDealAccountsEditUpdatesBothSides 编辑交易要原地更新两侧
func TestTransferBetweenDealAccountsEditUpdatesBothSides(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payLaterAcc := newAccount(t, "拼多多先用后付", native.AccountType_DEAL)

	d := native.DealDirection_PAYABLE
	k := native.DealKind_PAY_LATER
	amt := int64(8514)
	if _, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &amt, AssetAccountId: &payLaterAcc,
		Counterparty: servicesStrPtr("玩具"), RecordDate: servicesStrPtr("2026-05-16"),
	}); err != nil {
		t.Fatal(err)
	}
	txId := newTransfer(t, cardAcc, payLaterAcc, 8514, "2026-05-26")

	newAmount := int64(9000)
	if err := TransactionUpdate(ctx, testUser, &native.TransactionUpdateReq{
		Id:     &txId,
		Amount: &newAmount,
	}); err != nil {
		t.Fatalf("编辑转账失败: %v", err)
	}

	entry := entryByTransaction(t, txId)
	if entry == nil {
		t.Fatal("编辑后信用卡侧事项不该消失")
	}
	if entry.Amount == nil || *entry.Amount != 9000 {
		t.Errorf("编辑后事项金额 = %v, 期望 9000", entry.Amount)
	}
	settlement := settlementByTransaction(t, txId)
	if settlement == nil {
		t.Fatal("编辑后结算单不该消失")
	}
	if settlement.Amount == nil || *settlement.Amount != 9000 {
		t.Errorf("编辑后结算金额 = %v, 期望 9000", settlement.Amount)
	}
}

// TestBackfillFillsMissingSecondSide 老数据只有一侧时，补建要把缺的一侧补上
func TestBackfillFillsMissingSecondSide(t *testing.T) {
	setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payLaterAcc := newAccount(t, "拼多多先用后付", native.AccountType_DEAL)

	d := native.DealDirection_PAYABLE
	k := native.DealKind_PAY_LATER
	amt := int64(8514)
	if _, err := DealEntryCreate(context.Background(), testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &amt, AssetAccountId: &payLaterAcc,
		Counterparty: servicesStrPtr("玩具"), RecordDate: servicesStrPtr("2026-05-16"),
	}); err != nil {
		t.Fatal(err)
	}
	txId := newTransfer(t, cardAcc, payLaterAcc, 8514, "2026-05-26")

	// 模拟老数据：把信用卡侧的事项删掉，只留结算单
	if e := entryByTransaction(t, txId); e != nil {
		if err := db.DealEntryDeleteTx(db.GetDB(), *e.Id, testUser); err != nil {
			t.Fatal(err)
		}
	}
	if entryByTransaction(t, txId) != nil {
		t.Fatal("前置条件不成立：事项应已删除")
	}
	if settlementByTransaction(t, txId) == nil {
		t.Fatal("前置条件不成立：结算单应还在")
	}

	BackfillDealMirrors()

	if entryByTransaction(t, txId) == nil {
		t.Error("补建后应把缺失的信用卡侧事项补上")
	}
	if settlementByTransaction(t, txId) == nil {
		t.Error("补建不该动已存在的结算单")
	}
}

// TestBackfillReallocatesPreviouslyShortSettlement 补建出漏记的事项后，
// 此前核销不完的镜像结算单要能补齐
//
// 复刻线上场景：信用卡替先用后付还款时信用卡侧漏记了欠款，
// 导致信用卡后来的一笔还款有一部分怎么都核销不掉。
func TestBackfillReallocatesPreviouslyShortSettlement(t *testing.T) {
	setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payLaterAcc := newAccount(t, "拼多多先用后付", native.AccountType_DEAL)

	d := native.DealDirection_PAYABLE
	k := native.DealKind_PAY_LATER
	payLaterAmt := int64(8514)
	if _, err := DealEntryCreate(context.Background(), testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &payLaterAmt, AssetAccountId: &payLaterAcc,
		Counterparty: servicesStrPtr("玩具"), RecordDate: servicesStrPtr("2026-05-16"),
	}); err != nil {
		t.Fatal(err)
	}

	// 信用卡替先用后付还款（会在信用卡侧生成 8514 的事项）
	transferTx := newTransfer(t, cardAcc, payLaterAcc, 8514, "2026-05-26")
	cardEntry := entryByTransaction(t, transferTx)
	if cardEntry == nil {
		t.Fatal("前置条件不成立：信用卡侧应有事项")
	}
	// 模拟老数据：删掉信用卡侧漏记的事项
	if err := db.DealEntryDeleteTx(db.GetDB(), *cardEntry.Id, testUser); err != nil {
		t.Fatal(err)
	}

	// 信用卡自己再消费 5000
	cardAmt := int64(5000)
	if _, err := DealEntryCreate(context.Background(), testUser, &native.DealEntryCreateReq{
		Direction: &d, Kind: &k, Amount: &cardAmt, AssetAccountId: &cardAcc,
		Counterparty: servicesStrPtr("加油"), RecordDate: servicesStrPtr("2026-06-01"),
	}); err != nil {
		t.Fatal(err)
	}

	// 还信用卡 10000：此时信用卡只认得 5000 欠款，会有 5000 核销不掉
	repayTx := newTransfer(t, payLaterAcc, cardAcc, 10000, "2026-06-10")
	shortSettlement := settlementByTransaction(t, repayTx)
	if shortSettlement == nil {
		t.Fatal("前置条件不成立：信用卡侧应有结算单")
	}
	var shortAlloc int64
	if err := db.GetDB().Model(&entity.DealAllocationORM{}).
		Where("settlement_id = ?", *shortSettlement.Id).
		Select("COALESCE(SUM(amount),0)").Scan(&shortAlloc).Error; err != nil {
		t.Fatal(err)
	}
	if shortAlloc != 5000 {
		t.Fatalf("前置条件不成立：期望只核销 5000, 实际 %d", shortAlloc)
	}

	BackfillDealMirrors()

	// 补上 8514 的事项后，那笔还款应能核销满 10000
	if entryByTransaction(t, transferTx) == nil {
		t.Fatal("补建后信用卡侧的事项应被补上")
	}
	var fullAlloc int64
	if err := db.GetDB().Model(&entity.DealAllocationORM{}).
		Where("settlement_id = ?", *shortSettlement.Id).
		Select("COALESCE(SUM(amount),0)").Scan(&fullAlloc).Error; err != nil {
		t.Fatal(err)
	}
	if fullAlloc != 10000 {
		t.Errorf("补建后核销合计 = %d, 期望 10000（此前核销不完的部分应被补齐）", fullAlloc)
	}
}

// ---------------- 转账给往来型账户：自动核销的行为契约 ----------------

// TestTransferToDealAccountAutoSettles 转账给往来型账户会自动生成结算单并按 FIFO 核销
func TestTransferToDealAccountAutoSettles(t *testing.T) {
	setupDealTest(t)
	bank := newAccount(t, "招商银行", native.AccountType_NORMAL)
	card := newAccount(t, "招商信用卡", native.AccountType_DEAL)

	e1 := newPayableEntry(t, card, "招商信用卡", 30000, "2026-08-01")
	e2 := newPayableEntry(t, card, "招商信用卡", 20000, "2026-08-05")

	before := countTransactions(t)
	txId := newTransfer(t, bank, card, 40000, "2026-08-10")

	// 不额外造一笔交易：转账本身就充当结算单的本金交易
	if got := countTransactions(t); got != before+1 {
		t.Errorf("交易数 = %d, 期望 %d（不应额外造本金交易）", got, before+1)
	}

	s := settlementByTransaction(t, txId)
	if s == nil {
		t.Fatal("转账给往来型账户应自动生成结算单")
	}
	if s.Amount == nil || *s.Amount != 40000 {
		t.Errorf("结算金额 = %v, 期望 40000", s.Amount)
	}
	if s.TransferAccountId == nil || *s.TransferAccountId != card {
		t.Errorf("被冲抵账户 = %v, 期望信用卡 %d", s.TransferAccountId, card)
	}

	// FIFO：先冲最早的 30000，再冲 08-05 的 10000
	if got := entryRemaining(t, e1); got != 0 {
		t.Errorf("最早事项剩余 = %d, 期望 0", got)
	}
	if got := entryRemaining(t, e2); got != 10000 {
		t.Errorf("第二笔剩余 = %d, 期望 10000", got)
	}

	// 转账交易被复用为本金交易，且不计入收支统计
	tr := transactionById(t, txId)
	if tr.Amount == nil || *tr.Amount != 40000 {
		t.Errorf("转账金额被改成了 %v", tr.Amount)
	}
	if tr.ExcludeFromStats == nil || !*tr.ExcludeFromStats {
		t.Error("结算交易应标记为不计入收支统计")
	}
}

// TestTransferToDealAccountKeepsUnmatched 转账金额超过未结清余额时不报错，多出的部分留作未匹配
//
// 与手动「合并结算」不同（那里超额会报错）：流水页的一笔转账不能因为
// 「欠款记少了」就整个记不进去。
func TestTransferToDealAccountKeepsUnmatched(t *testing.T) {
	setupDealTest(t)
	bank := newAccount(t, "招商银行", native.AccountType_NORMAL)
	card := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	newPayableEntry(t, card, "招商信用卡", 10000, "2026-08-01")

	txId := newTransfer(t, bank, card, 99999, "2026-08-10")
	s := settlementByTransaction(t, txId)
	if s == nil {
		t.Fatal("超额转账也应生成结算单（不能记不进去）")
	}
	if got := settlementAllocated(t, *s.Id); got != 10000 {
		t.Errorf("已核销 = %d, 期望 10000", got)
	}
}

// TestTransferToNormalAccountCreatesNoMirror 转给普通账户不产生任何往来镜像
func TestTransferToNormalAccountCreatesNoMirror(t *testing.T) {
	setupDealTest(t)
	bank := newAccount(t, "招商银行", native.AccountType_NORMAL)
	other := newAccount(t, "另一张储蓄卡", native.AccountType_NORMAL)

	txId := newTransfer(t, bank, other, 5000, "2026-08-10")
	if settlementByTransaction(t, txId) != nil {
		t.Error("转给普通账户不该生成结算单")
	}
	if entryByTransaction(t, txId) != nil {
		t.Error("转给普通账户不该生成事项")
	}
}

// TestTransferBeforeConsumptionNotAllocated 还款日期早于消费日期时不该冲抵那笔消费
func TestTransferBeforeConsumptionNotAllocated(t *testing.T) {
	setupDealTest(t)
	bank := newAccount(t, "招商银行", native.AccountType_NORMAL)
	card := newAccount(t, "招商信用卡", native.AccountType_DEAL)

	// 先还 1000（此时还没欠款），之后才消费 5000
	txId := newTransfer(t, bank, card, 1000, "2026-07-01")
	entry := newPayableEntry(t, card, "招商信用卡", 5000, "2026-07-15")

	s := settlementByTransaction(t, txId)
	if s == nil {
		t.Fatal("应生成结算单")
	}
	if got := settlementAllocated(t, *s.Id); got != 0 {
		t.Errorf("已核销 = %d, 期望 0（消费晚于还款，不该被冲抵）", got)
	}
	if got := entryRemaining(t, entry); got != 5000 {
		t.Errorf("事项剩余 = %d, 期望 5000", got)
	}
}

func countTransactions(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := db.GetDB().Model(&entity.TransactionORM{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func settlementAllocated(t *testing.T, settlementId uint32) int64 {
	t.Helper()
	var n int64
	if err := db.GetDB().Model(&entity.DealAllocationORM{}).
		Where("settlement_id = ?", settlementId).
		Select("COALESCE(SUM(amount),0)").Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// ---------------- 结算账户与已核销事项的约束 ----------------

// TestSettlementRejectsSelfSettle 资金账户不能就是被冲抵的往来账户
func TestSettlementRejectsSelfSettle(t *testing.T) {
	ctx := setupDealTest(t)
	card := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	newPayableEntry(t, card, "招商信用卡", 10000, "2026-08-01")

	d := native.DealDirection_PAYABLE
	amount := int64(10000)
	err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount,
		AssetAccountId:    &card, // 资金账户 = 信用卡
		TransferAccountId: &card, // 被冲抵账户 = 信用卡
		AutoFifo:          servicesBoolPtr(true),
		Scope:             &native.DealSettleScope{AssetAccountId: &card},
	})
	if err == nil {
		t.Fatal("资金账户与被冲抵账户相同时应当报错（不能自己核销自己）")
	}
}

// TestSettledEntryCannotChangeAccount 已核销的事项不能换往来账户
func TestSettledEntryCannotChangeAccount(t *testing.T) {
	ctx := setupDealTest(t)
	bank := newAccount(t, "招商银行", native.AccountType_NORMAL)
	card := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	other := newAccount(t, "另一张信用卡", native.AccountType_DEAL)

	entryId := newPayableEntry(t, card, "招商信用卡", 10000, "2026-08-01")

	d := native.DealDirection_PAYABLE
	amount := int64(10000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &bank,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{EntryId: &entryId},
	}); err != nil {
		t.Fatalf("结算失败: %v", err)
	}

	// 换往来账户 -> 拒绝
	if err := DealEntryUpdate(ctx, testUser, &native.DealEntryUpdateReq{
		Id: &entryId, AssetAccountId: &other,
	}); err == nil {
		t.Error("已核销的事项不应允许更换往来账户")
	}

	// 改备注仍然可以
	note := "改个备注"
	if err := DealEntryUpdate(ctx, testUser, &native.DealEntryUpdateReq{
		Id: &entryId, Note: &note,
	}); err != nil {
		t.Errorf("已核销的事项应仍可改备注: %v", err)
	}
}

// TestEditSettlementTransactionKeepsAllocation 回归（排错记录 §4.15）
//
// 用 A 账户还 B 账户上的欠款后，编辑那笔自动生成的本金交易（比如补个分类），
// 重跑核销必须仍然圈定 B 账户——早期实现拿资金账户（A）当范围，
// 结果一条都核销不到，已经结清的欠款又"活"了回来。
func TestEditSettlementTransactionKeepsAllocation(t *testing.T) {
	ctx := setupDealTest(t)
	dealAcc := newAccount(t, "支付宝", native.AccountType_NORMAL)      // 欠款挂在这
	fundAcc := newAccount(t, "招商银行7535", native.AccountType_NORMAL) // 钱从这来

	entryId := newPayableEntry(t, dealAcc, "路", 500000, "2026-06-01")

	d := native.DealDirection_PAYABLE
	amount := int64(500000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &fundAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{AssetAccountId: &dealAcc},
	}); err != nil {
		t.Fatalf("结算失败: %v", err)
	}
	if got := entryRemaining(t, entryId); got != 0 {
		t.Fatalf("前置条件不成立：应已结清, 实际剩余 %d", got)
	}

	// 找到自动生成的本金交易
	sList, _, listErr := db.DealSettlementList(testUser, nil, &d, 1, 10)
	if listErr != nil {
		t.Fatal(listErr)
	}
	if len(sList) != 1 || sList[0].PrincipalTransactionId == nil {
		t.Fatal("前置条件不成立：应有一张带本金交易的结算单")
	}
	txId := *sList[0].PrincipalTransactionId

	// 编辑它（补分类 + 改备注），这曾经会把核销记录冲掉
	catId := newCategory(t, "还款")
	note := "补个分类"
	if err := TransactionUpdate(ctx, testUser, &native.TransactionUpdateReq{
		Id: &txId, CategoryId: &catId, Note: &note,
	}); err != nil {
		t.Fatalf("编辑本金交易失败: %v", err)
	}

	if got := entryRemaining(t, entryId); got != 0 {
		t.Errorf("编辑本金交易后事项剩余 = %d, 期望 0（核销不该被冲掉）", got)
	}

	// 结算单应仍然核销满额，且记着被冲抵的是哪个往来账户
	sList, _, listErr = db.DealSettlementList(testUser, nil, &d, 1, 10)
	if listErr != nil {
		t.Fatal(listErr)
	}
	if got := settlementAllocated(t, *sList[0].Id); got != 500000 {
		t.Errorf("结算单已核销 = %d, 期望 500000", got)
	}
	if sList[0].DealAccountId == nil || *sList[0].DealAccountId != dealAcc {
		t.Errorf("结算单的被冲抵账户 = %v, 期望 %d", sList[0].DealAccountId, dealAcc)
	}

	// 分类应写进了本金交易
	tr := transactionById(t, txId)
	if tr.CategoryId == nil || *tr.CategoryId != catId {
		t.Errorf("本金交易分类 = %v, 期望 %d", tr.CategoryId, catId)
	}
}

// TestSettlementBetweenDealAccountsMirrorsFundingSide 回归（排错记录 §4.17）
//
// 用信用卡还「拼多多先用后付」：结算弹窗走的是 createSettlementTx，它只建了
// 先用后付那侧的结算单，**信用卡侧（资金账户）漏记欠款**——之后结算信用卡时
// 会少扣这笔钱。断言信用卡侧必须补出事项，且后续还款能核销掉它。
func TestSettlementBetweenDealAccountsMirrorsFundingSide(t *testing.T) {
	ctx := setupDealTest(t)
	cardAcc := newAccount(t, "招商信用卡", native.AccountType_DEAL)
	payLaterAcc := newAccount(t, "拼多多先用后付", native.AccountType_DEAL)

	entryId := newPayableEntry(t, payLaterAcc, "拼多多先用后付", 3000, "2026-09-01")

	d := native.DealDirection_PAYABLE
	amount := int64(3000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &cardAcc,
		TransferAccountId: &payLaterAcc,
		AutoFifo:          servicesBoolPtr(true),
		Scope:             &native.DealSettleScope{AssetAccountId: &payLaterAcc},
	}); err != nil {
		t.Fatalf("结算失败: %v", err)
	}
	if got := entryRemaining(t, entryId); got != 0 {
		t.Fatalf("前置条件不成立：先用后付应已结清, 实际剩余 %d", got)
	}

	// 这次结算生成的本金交易就是「信用卡 -> 先用后付」的转账
	sList, _, err := db.DealSettlementList(testUser, nil, &d, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(sList) != 1 || sList[0].PrincipalTransactionId == nil {
		t.Fatal("前置条件不成立：应有一张带本金交易的结算单")
	}
	txId := *sList[0].PrincipalTransactionId
	tr := transactionById(t, txId)
	if tr.Type == nil || native.TransactionType(*tr.Type) != native.TransactionType_TRANSFER {
		t.Fatalf("本金交易应为转账, 实际 %v", tr.Type)
	}

	// 信用卡侧：欠款增加 -> 必须有一条事项
	entry := entryByTransaction(t, txId)
	if entry == nil {
		t.Fatal("信用卡侧漏记了欠款事项（资金账户也是往来型账户）")
	}
	if entry.AssetAccountId == nil || *entry.AssetAccountId != cardAcc {
		t.Errorf("事项应挂在信用卡上, 实际 %v", entry.AssetAccountId)
	}
	if entry.Amount == nil || *entry.Amount != 3000 {
		t.Errorf("事项金额 = %v, 期望 3000", entry.Amount)
	}

	// 之后用储蓄卡结算信用卡时，这 30 元必须能被核销掉
	bank := newAccount(t, "招商银行", native.AccountType_NORMAL)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &bank,
		TransferAccountId: &cardAcc,
		AutoFifo:          servicesBoolPtr(true),
		Scope:             &native.DealSettleScope{AssetAccountId: &cardAcc},
	}); err != nil {
		t.Fatalf("结算信用卡失败: %v", err)
	}
	if got := entryRemaining(t, *entry.Id); got != 0 {
		t.Errorf("信用卡事项剩余 = %d, 期望 0（少记的那笔应能被核销）", got)
	}
}

// TestSelfHealBrokenSettlement 自愈：核销被清空的镜像结算单，重启后能自动恢复
func TestSelfHealBrokenSettlement(t *testing.T) {
	ctx := setupDealTest(t)
	dealAcc := newAccount(t, "支付宝", native.AccountType_NORMAL)
	fundAcc := newAccount(t, "招商银行7535", native.AccountType_NORMAL)
	entryId := newPayableEntry(t, dealAcc, "路", 500000, "2026-06-01")

	d := native.DealDirection_PAYABLE
	amount := int64(500000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &d, Amount: &amount, AssetAccountId: &fundAcc,
		AutoFifo: servicesBoolPtr(true),
		Scope:    &native.DealSettleScope{AssetAccountId: &dealAcc},
	}); err != nil {
		t.Fatal(err)
	}
	sList, _, listErr := db.DealSettlementList(testUser, nil, &d, 1, 10)
	if listErr != nil {
		t.Fatal(listErr)
	}
	sid := *sList[0].Id

	// 模拟历史损坏：把核销明细清掉（早期范围圈错就会造成这个结果）
	if err := db.DealAllocationDeleteBySettlementTx(db.GetDB(), sid); err != nil {
		t.Fatal(err)
	}
	if got := settlementAllocated(t, sid); got != 0 {
		t.Fatalf("前置条件不成立：已核销 = %d, 期望 0", got)
	}

	ReallocateBrokenMirrorSettlements()

	if got := settlementAllocated(t, sid); got != 500000 {
		t.Errorf("自愈后已核销 = %d, 期望 500000", got)
	}
	if got := entryRemaining(t, entryId); got != 0 {
		t.Errorf("自愈后事项剩余 = %d, 期望 0", got)
	}
}

// ---------------- 收支趋势 ----------------

// TestTransactionTrendGranularity 按天/按月聚合，且排除不计入统计的交易
func TestTransactionTrendGranularity(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)

	// 10-01 支出 100；10-01 收入 500；10-03 支出 200；11-05 支出 300
	cat := newCategory(t, "餐饮")
	mk := func(txType native.TransactionType, amount int64, date string) {
		if _, err := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
			Type: txType.Enum(), Amount: servicesInt64Ptr(amount),
			AssetAccountId: &acc, CategoryId: &cat, RecordDate: &date,
		}); err != nil {
			t.Fatal(err)
		}
	}
	mk(native.TransactionType_EXPENSE, 100, "2026-10-01")
	mk(native.TransactionType_INCOME, 500, "2026-10-01")
	mk(native.TransactionType_EXPENSE, 200, "2026-10-03")
	mk(native.TransactionType_EXPENSE, 300, "2026-11-05")

	// 按天
	from, to := "2026-10-01", "2026-11-30"
	day, e := TransactionTrend(ctx, testUser, &native.TransactionTrendReq{
		StartDate: &from, EndDate: &to,
		Granularity: native.TrendGranularity_TREND_DAY.Enum(),
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(day.Points) != 3 {
		t.Fatalf("按天点数 = %d, 期望 3（只有有流水的日子）", len(day.Points))
	}
	if day.Points[0].GetLabel() != "2026-10-01" || day.Points[0].GetExpense() != 100 ||
		day.Points[0].GetIncome() != 500 {
		t.Errorf("首点 = %s 收 %d 支 %d", day.Points[0].GetLabel(),
			day.Points[0].GetIncome(), day.Points[0].GetExpense())
	}
	if day.GetTotalIncome() != 500 || day.GetTotalExpense() != 600 {
		t.Errorf("合计 收 %d 支 %d, 期望 500 / 600", day.GetTotalIncome(), day.GetTotalExpense())
	}
	if day.GetMaxValue() != 500 {
		t.Errorf("最大值 = %d, 期望 500", day.GetMaxValue())
	}

	// 按月
	month, e := TransactionTrend(ctx, testUser, &native.TransactionTrendReq{
		StartDate: &from, EndDate: &to,
		Granularity: native.TrendGranularity_TREND_MONTH.Enum(),
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(month.Points) != 2 {
		t.Fatalf("按月点数 = %d, 期望 2", len(month.Points))
	}
	if month.Points[0].GetLabel() != "2026-10" || month.Points[0].GetExpense() != 300 {
		t.Errorf("10 月 = %s 支 %d, 期望 2026-10 / 300",
			month.Points[0].GetLabel(), month.Points[0].GetExpense())
	}
}

// TestTransactionTrendExcludesNonStats 不计入统计的交易（往来本金/结算）不该出现在趋势里
func TestTransactionTrendExcludesNonStats(t *testing.T) {
	ctx := setupDealTest(t)
	acc := newAccount(t, "储蓄卡", native.AccountType_NORMAL)
	from, to := "2026-10-01", "2026-10-31"

	// 借出一笔：发生交易会被标记为不计入统计
	amount := int64(10000)
	direction := native.DealDirection_RECEIVABLE
	if _, err := DealEntryCreate(ctx, testUser, &native.DealEntryCreateReq{
		Direction: &direction, Amount: &amount, AssetAccountId: &acc,
		Counterparty: servicesStrPtr("张三"), RecordDate: servicesStrPtr("2026-10-05"),
	}); err != nil {
		t.Fatal(err)
	}
	// 另有一笔正常支出
	date := "2026-10-06"
	cat := newCategory(t, "餐饮")
	if _, err := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
		Type: native.TransactionType_EXPENSE.Enum(), Amount: servicesInt64Ptr(777),
		AssetAccountId: &acc, CategoryId: &cat, RecordDate: &date,
	}); err != nil {
		t.Fatal(err)
	}

	trend, e := TransactionTrend(ctx, testUser, &native.TransactionTrendReq{
		StartDate: &from, EndDate: &to,
		Granularity: native.TrendGranularity_TREND_DAY.Enum(),
	})
	if e != nil {
		t.Fatal(e)
	}
	if trend.GetTotalExpense() != 777 {
		t.Errorf("支出合计 = %d, 期望 777（往来本金不该计入）", trend.GetTotalExpense())
	}
	if len(trend.Points) != 1 || trend.Points[0].GetLabel() != "2026-10-06" {
		t.Errorf("应只有 10-06 一个点, 实际 %d 个", len(trend.Points))
	}
}
