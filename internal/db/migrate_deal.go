package db

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// legacyBorrowLendRow 旧 borrow_lends 的一行（历史版本列不齐，全部用指针接）
type legacyBorrowLendRow struct {
	Id                  uint32
	Type                int32
	Amount              int64
	Counterparty        *string
	AssetAccountId      *uint32
	UserId              *string
	Note                *string
	RecordDate          *time.Time
	TransactionId       *uint32
	ReturnTransactionId *uint32
	IsReturned          *bool
	ReturnDate          *time.Time
}

// legacyRepaymentRow 旧 borrow_lend_repayments 的一行
type legacyRepaymentRow struct {
	Id             uint32
	BorrowLendId   uint32
	Amount         int64
	AssetAccountId *uint32
	UserId         *string
	Note           *string
	RecordDate     *time.Time
	TransactionId  *uint32
}

// migrateBorrowLendToDeal 把旧「借还」两张表迁移到往来三表，然后 DROP 旧表
//
// 映射关系：
//
//	borrow_lends(LEND)   -> deal_entries(direction=RECEIVABLE, kind=LOAN)
//	borrow_lends(BORROW) -> deal_entries(direction=PAYABLE,    kind=LOAN)
//	每条 borrow_lend_repayments -> 一张 deal_settlements + 一条全额 deal_allocations
//
// 旧 is_returned=true 的历史数据：
//   - 没有还款行 -> 合成一张等额结算单（沿用 return_date / return_transaction_id）
//   - 有还款行但没还满 -> 合成一张金额 0 的结算单，用 write_off 减免差额，保持「已还清」语义
//
// 迁移后相关交易都标记为不计入收支统计（往来本金/结算），并回填双向关联 ID。
func migrateBorrowLendToDeal() error {
	if !db.Migrator().HasTable("borrow_lends") {
		return nil
	}
	llog.L().Info("migrating legacy borrow_lends -> deal_entries/deal_settlements/deal_allocations")

	entries, err := loadLegacyBorrowLends()
	if err != nil {
		return err
	}
	repayments, err := loadLegacyRepayments()
	if err != nil {
		return err
	}
	repaidByEntry := make(map[uint32][]legacyRepaymentRow)
	for _, r := range repayments {
		repaidByEntry[r.BorrowLendId] = append(repaidByEntry[r.BorrowLendId], r)
	}

	for _, old := range entries {
		if err := migrateOneBorrowLend(old, repaidByEntry[old.Id]); err != nil {
			return err
		}
	}

	// DROP 旧表（先子后主）
	for _, t := range []string{"borrow_lend_repayments", "borrow_lends"} {
		if err := db.Exec("DROP TABLE IF EXISTS " + t).Error; err != nil {
			llog.L().Warnf("drop legacy table %s: %v", t, err)
			continue
		}
		llog.L().Infof("dropped legacy table %s", t)
	}
	llog.L().Info("borrow_lend -> deal migration completed")
	return nil
}

// loadLegacyBorrowLends 读取旧借贷记录（跳过软删行；列不存在则跳过）
func loadLegacyBorrowLends() ([]legacyBorrowLendRow, error) {
	cols := []string{"id", "type", "amount"}
	for _, c := range []string{
		"counterparty", "asset_account_id", "user_id", "note", "record_date",
		"transaction_id", "return_transaction_id", "is_returned", "return_date",
	} {
		if db.Migrator().HasColumn("borrow_lends", c) {
			cols = append(cols, c)
		}
	}
	where := ""
	if db.Migrator().HasColumn("borrow_lends", "deleted_at") {
		where = " WHERE deleted_at IS NULL"
	}

	var rows []legacyBorrowLendRow
	err := db.Raw("SELECT " + strings.Join(cols, ", ") + " FROM borrow_lends" + where).Scan(&rows).Error
	return rows, err
}

// loadLegacyRepayments 读取旧还款记录（跳过软删行）
func loadLegacyRepayments() ([]legacyRepaymentRow, error) {
	if !db.Migrator().HasTable("borrow_lend_repayments") {
		return nil, nil
	}
	cols := []string{"id", "borrow_lend_id", "amount"}
	for _, c := range []string{"asset_account_id", "user_id", "note", "record_date", "transaction_id"} {
		if db.Migrator().HasColumn("borrow_lend_repayments", c) {
			cols = append(cols, c)
		}
	}
	where := ""
	if db.Migrator().HasColumn("borrow_lend_repayments", "deleted_at") {
		where = " WHERE deleted_at IS NULL"
	}

	var rows []legacyRepaymentRow
	err := db.Raw("SELECT " + strings.Join(cols, ", ") + " FROM borrow_lend_repayments" + where).Scan(&rows).Error
	return rows, err
}

// migrateOneBorrowLend 迁移单条借贷（含其还款）到往来三表
func migrateOneBorrowLend(old legacyBorrowLendRow, reps []legacyRepaymentRow) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 旧 BorrowLendType: LEND = 1（出借，别人欠我）/ BORROW = 2（借入，我欠别人）
		direction := int32(native.DealDirection_PAYABLE)
		if old.Type == 1 {
			direction = int32(native.DealDirection_RECEIVABLE)
		}
		kind := int32(native.DealKind_LOAN)

		entry := &entity.DealEntryORM{
			Direction:      &direction,
			Kind:           &kind,
			Counterparty:   old.Counterparty,
			Amount:         &old.Amount,
			AssetAccountId: old.AssetAccountId,
			TransactionId:  old.TransactionId,
			RecordDate:     old.RecordDate,
			Note:           old.Note,
			UserId:         old.UserId,
		}
		if err := tx.Create(entry).Error; err != nil {
			return err
		}
		entryId := *entry.Id

		// 回填交易反查 + 排除统计
		if err := markTransactionAsDeal(tx, old.TransactionId); err != nil {
			return err
		}

		var repaid int64
		for _, r := range reps {
			amount := r.Amount
			settlement, err := createMigratedSettlement(tx, direction, amount, 0, r.AssetAccountId,
				r.UserId, r.Note, r.RecordDate, r.TransactionId)
			if err != nil {
				return err
			}
			if err := createMigratedAllocation(tx, *settlement.Id, entryId, amount, 0, r.UserId); err != nil {
				return err
			}
			repaid += amount
		}

		returned := old.IsReturned != nil && *old.IsReturned
		switch {
		case returned && len(reps) == 0:
			// 旧版「一次性标记归还」：合成等额结算单
			date := old.ReturnDate
			if date == nil {
				date = old.RecordDate
			}
			note := strPtr("旧数据：一次性归还")
			settlement, err := createMigratedSettlement(tx, direction, old.Amount, 0, old.AssetAccountId,
				old.UserId, note, date, old.ReturnTransactionId)
			if err != nil {
				return err
			}
			return createMigratedAllocation(tx, *settlement.Id, entryId, old.Amount, 0, old.UserId)
		case returned && repaid < old.Amount:
			// 已标记还清但还款行没还满：差额按减免处理，保持「已还清」
			shortfall := old.Amount - repaid
			settlement, err := createMigratedSettlement(tx, direction, 0, 0, old.AssetAccountId,
				old.UserId, strPtr("旧数据：差额减免"), old.RecordDate, nil)
			if err != nil {
				return err
			}
			return createMigratedAllocation(tx, *settlement.Id, entryId, 0, shortfall, old.UserId)
		}
		return nil
	})
}

// createMigratedSettlement 建一张迁移用结算单，并回填交易反查
func createMigratedSettlement(tx *gorm.DB, direction int32, amount int64, fee int64,
	accountId *uint32, userId *string, note *string, date *time.Time, txId *uint32) (*entity.DealSettlementORM, error) {

	settlement := &entity.DealSettlementORM{
		Direction:              &direction,
		Amount:                 &amount,
		Fee:                    &fee,
		AssetAccountId:         accountId,
		PrincipalTransactionId: txId,
		RecordDate:             date,
		Note:                   note,
		UserId:                 userId,
	}
	if err := tx.Create(settlement).Error; err != nil {
		return nil, err
	}
	if err := markTransactionAsDeal(tx, txId); err != nil {
		return nil, err
	}
	return settlement, nil
}

// createMigratedAllocation 建一条核销明细
func createMigratedAllocation(tx *gorm.DB, settlementId, entryId uint32, amount, writeOff int64, userId *string) error {
	allocation := &entity.DealAllocationORM{
		SettlementId: &settlementId,
		EntryId:      &entryId,
		Amount:       &amount,
		WriteOff:     &writeOff,
		UserId:       userId,
	}
	return tx.Create(allocation).Error
}

// markTransactionAsDeal 把交易标记为不计入收支统计（往来本金/结算）
func markTransactionAsDeal(tx *gorm.DB, transactionId *uint32) error {
	if transactionId == nil || *transactionId == 0 {
		return nil
	}
	return tx.Model(&entity.TransactionORM{}).Where("id = ?", *transactionId).
		Update("exclude_from_stats", true).Error
}

// MigrateSettlementDealAccount 回填 deal_settlements.deal_account_id（幂等）
//
// 这一列是「这张结算单冲的是哪个往来账户的账」。早期没记它，重跑核销时只能拿
// 资金账户去猜，结果把核销额度算到了别的账上（见 排错记录 §4.15）。
//
// 回填优先级：
//  1. 核销明细里事项所属的账户（最可靠——它就是当时冲的账）；
//  2. transfer_account_id（转账式结算的目标账户）。
//
// 都没有就**留 NULL**，绝不退到资金账户——那会把核销范围圈到别的账上。
// 留 NULL 的结算单在重跑核销时会被跳过，宁可不动也不写错。
func MigrateSettlementDealAccount() error {
	if !db.Migrator().HasColumn(&entity.DealSettlementORM{}, "deal_account_id") {
		return nil
	}

	var settlements []*entity.DealSettlementORM
	if err := db.Where("deal_account_id IS NULL").Find(&settlements).Error; err != nil {
		return fmt.Errorf("query settlements without deal_account_id: %w", err)
	}
	if len(settlements) == 0 {
		return nil
	}

	filled := 0
	for _, s := range settlements {
		acc := settlementDealAccountFromAllocations(*s.Id)
		if acc == 0 && s.TransferAccountId != nil && *s.TransferAccountId > 0 {
			acc = *s.TransferAccountId
		}
		if acc == 0 {
			continue
		}
		if err := db.Model(&entity.DealSettlementORM{}).Where("id = ?", *s.Id).
			Update("deal_account_id", acc).Error; err != nil {
			llog.L().Warnf("backfill deal_account_id for settlement %d: %v", *s.Id, err)
			continue
		}
		filled++
	}
	if filled > 0 {
		llog.L().Infof("backfilled deal_account_id for %d settlements", filled)
	}
	return nil
}

// settlementDealAccountFromAllocations 从核销明细反推被冲抵的往来账户
func settlementDealAccountFromAllocations(settlementId uint32) uint32 {
	var acc *uint32
	if err := db.Table("deal_allocations AS al").
		Joins("JOIN deal_entries AS e ON e.id = al.entry_id").
		Where("al.settlement_id = ? AND e.asset_account_id IS NOT NULL", settlementId).
		Select("e.asset_account_id").Limit(1).Scan(&acc).Error; err != nil {
		return 0
	}
	if acc == nil {
		return 0
	}
	return *acc
}
