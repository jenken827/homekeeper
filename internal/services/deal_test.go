package services

import (
	"context"
	"testing"

	"jenken827.com/jenken827/money-tracker/internal/db"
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
	acc := &native.AssetAccountORM{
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
	cat := &native.CategoryORM{Name: &name, UserId: &uid}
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

func transactionById(t *testing.T, id uint32) *native.TransactionORM {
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
func TestDealEntryDeleteBlockedWhenSettled(t *testing.T) {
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
	allocAmount := int64(1000)
	if err := DealSettlementCreate(ctx, testUser, &native.DealSettlementCreateReq{
		Direction: &receivable, Amount: &total, AssetAccountId: &acc,
		Allocations: []*native.DealAllocationInput{{EntryId: &entryId, Amount: &allocAmount}},
	}); err != nil {
		t.Fatal(err)
	}

	if err := DealEntryDelete(ctx, testUser, &native.DealEntryDeleteReq{Id: &entryId}); err == nil {
		t.Error("已核销的往来事项应当禁止直接删除")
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
