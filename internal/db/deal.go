package db

import (
	"time"

	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

// ============================================================
// 往来三表的 DAO
//
// 只做 CRUD；核销校验、交易镜像等业务编排放在 services 层，
// 由服务层用 GetDB().Transaction(...) 组合这里的 *Tx 版本。
// ============================================================

// DealAllocationSum 某条往来事项的核销合计
type DealAllocationSum struct {
	EntryId  uint32
	Amount   int64 // 冲抵本金合计
	WriteOff int64 // 减免合计
}

// ---------- DealEntry ----------

// DealEntryCreateTx 创建往来事项（使用指定事务）
func DealEntryCreateTx(tx *gorm.DB, e *native.DealEntryORM) error {
	return tx.Create(e).Error
}

// DealEntryGetById 按 ID 查询当前用户的往来事项
func DealEntryGetById(id uint32, userId string) (*native.DealEntryORM, error) {
	var e native.DealEntryORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// DealEntryList 查询往来事项列表
//
// status 是派生状态（remaining 与 amount 的关系），用 LEFT JOIN 聚合子查询在 SQL 里过滤，
// 保证分页 total 与筛选结果一致。
func DealEntryList(userId string, direction *native.DealDirection, status *native.DealStatus,
	kind *native.DealKind, page, pageSize int) ([]*native.DealEntryORM, int64, error) {

	base := db.Table("deal_entries AS e").
		Joins("LEFT JOIN (SELECT entry_id, SUM(amount) AS amount, SUM(write_off) AS write_off " +
			"FROM deal_allocations GROUP BY entry_id) AS a ON a.entry_id = e.id").
		Where("e.user_id = ?", userId)

	if direction != nil && *direction != native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		base = base.Where("e.direction = ?", *direction)
	}
	if kind != nil && *kind != native.DealKind_DEAL_KIND_UNSPECIFIED {
		base = base.Where("e.kind = ?", *kind)
	}
	if status != nil && *status != native.DealStatus_DEAL_STATUS_UNSPECIFIED {
		remaining := "(e.amount - COALESCE(a.amount, 0) - COALESCE(a.write_off, 0))"
		switch *status {
		case native.DealStatus_OPEN:
			base = base.Where(remaining + " = e.amount")
		case native.DealStatus_PARTIAL:
			base = base.Where(remaining + " > 0 AND " + remaining + " < e.amount")
		case native.DealStatus_SETTLED:
			base = base.Where(remaining + " <= 0")
		}
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []*native.DealEntryORM
	q := base.Select("e.*").Order("e.record_date DESC, e.id DESC")
	if page > 0 && pageSize > 0 {
		q = q.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// DealEntryUpdateTx 更新往来事项（使用指定事务）
func DealEntryUpdateTx(tx *gorm.DB, e *native.DealEntryORM) error {
	return tx.Model(&native.DealEntryORM{}).Where("id = ?", e.Id).Updates(e).Error
}

// DealEntryDeleteTx 硬删除往来事项（使用指定事务）
func DealEntryDeleteTx(tx *gorm.DB, id uint32, userId string) error {
	return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&native.DealEntryORM{}).Error
}

// DealEntrySetTransactionIdTx 回填事项关联的发生交易（使用指定事务）
func DealEntrySetTransactionIdTx(tx *gorm.DB, id, transactionId uint32) error {
	return tx.Model(&native.DealEntryORM{}).Where("id = ?", id).
		Update("transaction_id", transactionId).Error
}

// ---------- DealAllocation ----------

// DealAllocationCreateTx 创建核销明细（使用指定事务）
func DealAllocationCreateTx(tx *gorm.DB, a *native.DealAllocationORM) error {
	return tx.Create(a).Error
}

// DealAllocationSumByEntries 批量统计多条事项的核销额（避免列表 N+1）
func DealAllocationSumByEntries(entryIds []uint32) (map[uint32]DealAllocationSum, error) {
	result := make(map[uint32]DealAllocationSum, len(entryIds))
	if len(entryIds) == 0 {
		return result, nil
	}
	var rows []DealAllocationSum
	if err := db.Model(&native.DealAllocationORM{}).
		Select("entry_id, COALESCE(SUM(amount), 0) AS amount, COALESCE(SUM(write_off), 0) AS write_off").
		Where("entry_id IN ?", entryIds).
		Group("entry_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.EntryId] = r
	}
	return result, nil
}

// DealAllocationListBySettlements 查询若干结算单的核销明细
func DealAllocationListBySettlements(settlementIds []uint32) ([]*native.DealAllocationORM, error) {
	if len(settlementIds) == 0 {
		return nil, nil
	}
	var list []*native.DealAllocationORM
	if err := db.Where("settlement_id IN ?", settlementIds).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DealAllocationEntryIdsBySettlement 查询某结算单核销了哪些事项
func DealAllocationEntryIdsBySettlement(settlementId uint32) ([]uint32, error) {
	var ids []uint32
	if err := db.Model(&native.DealAllocationORM{}).
		Where("settlement_id = ?", settlementId).
		Pluck("entry_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// DealAllocationDeleteByEntryTx 删除某事项的全部核销明细（使用指定事务）
func DealAllocationDeleteByEntryTx(tx *gorm.DB, entryId uint32, userId string) error {
	return tx.Where("entry_id = ? AND user_id = ?", entryId, userId).
		Delete(&native.DealAllocationORM{}).Error
}

// DealAllocationDeleteBySettlementTx 删除某结算单的全部核销明细（使用指定事务）
func DealAllocationDeleteBySettlementTx(tx *gorm.DB, settlementId uint32) error {
	return tx.Where("settlement_id = ?", settlementId).Delete(&native.DealAllocationORM{}).Error
}

// DealAllocationDeleteByEntryTxUnscopedUser 删除某事项的全部核销明细（不校验 user，内部用）
func DealAllocationDeleteByEntryTxUnscopedUser(tx *gorm.DB, entryId uint32) error {
	return tx.Where("entry_id = ?", entryId).Delete(&native.DealAllocationORM{}).Error
}

// ---------- DealSettlement ----------

// DealSettlementCreateTx 创建结算单（使用指定事务）
func DealSettlementCreateTx(tx *gorm.DB, s *native.DealSettlementORM) error {
	return tx.Create(s).Error
}

// DealSettlementGetById 按 ID 查询当前用户的结算单
func DealSettlementGetById(id uint32, userId string) (*native.DealSettlementORM, error) {
	var s native.DealSettlementORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// DealSettlementList 查询结算单列表（可按事项过滤）
func DealSettlementList(userId string, entryId *uint32, direction *native.DealDirection,
	page, pageSize int) ([]*native.DealSettlementORM, int64, error) {

	q := db.Model(&native.DealSettlementORM{}).Where("user_id = ?", userId)
	if entryId != nil && *entryId > 0 {
		q = q.Where("id IN (SELECT settlement_id FROM deal_allocations WHERE entry_id = ?)", *entryId)
	}
	if direction != nil && *direction != native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		q = q.Where("direction = ?", *direction)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*native.DealSettlementORM
	q = q.Order("record_date DESC, id DESC")
	if page > 0 && pageSize > 0 {
		q = q.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// DealSettlementDeleteTx 硬删除结算单（使用指定事务）
func DealSettlementDeleteTx(tx *gorm.DB, id uint32, userId string) error {
	return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&native.DealSettlementORM{}).Error
}

// ---------- 汇总 ----------

// DealSummary 未结清应收/应付合计与未结清、逾期数量
func DealSummary(userId string, now time.Time) (receivable, payable int64, openCount, overdueCount int, err error) {
	var rows []struct {
		Direction int32
		Remaining int64
		Cnt       int64
	}
	joinAgg := "LEFT JOIN (SELECT entry_id, SUM(amount) AS amount, SUM(write_off) AS write_off " +
		"FROM deal_allocations GROUP BY entry_id) AS a ON a.entry_id = e.id"
	remaining := "(e.amount - COALESCE(a.amount, 0) - COALESCE(a.write_off, 0))"

	if err = db.Table("deal_entries AS e").
		Select("e.direction AS direction, SUM("+remaining+") AS remaining, "+
			"SUM(CASE WHEN "+remaining+" > 0 THEN 1 ELSE 0 END) AS cnt").
		Joins(joinAgg).
		Where("e.user_id = ?", userId).
		Group("e.direction").
		Scan(&rows).Error; err != nil {
		return 0, 0, 0, 0, err
	}
	for _, r := range rows {
		if r.Remaining <= 0 {
			continue
		}
		if native.DealDirection(r.Direction) == native.DealDirection_RECEIVABLE {
			receivable += r.Remaining
		} else if native.DealDirection(r.Direction) == native.DealDirection_PAYABLE {
			payable += r.Remaining
		}
		openCount += int(r.Cnt)
	}

	var overdue int64
	if err = db.Table("deal_entries AS e").
		Joins(joinAgg).
		Where("e.user_id = ? AND e.due_date IS NOT NULL AND e.due_date < ?", userId, now).
		Where(remaining + " > 0").
		Count(&overdue).Error; err != nil {
		return 0, 0, 0, 0, err
	}
	return receivable, payable, openCount, int(overdue), nil
}

// DealEntryGetByTransactionId 由发生交易反查镜像的往来事项
func DealEntryGetByTransactionId(transactionId uint32, userId string) (*native.DealEntryORM, error) {
	var e native.DealEntryORM
	if err := db.Where("transaction_id = ? AND user_id = ?", transactionId, userId).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// DealEntryGetByTransactionIdTx 同上（使用指定事务）
func DealEntryGetByTransactionIdTx(tx *gorm.DB, transactionId uint32) (*native.DealEntryORM, error) {
	var e native.DealEntryORM
	if err := tx.Where("transaction_id = ?", transactionId).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// DealSettlementGetByTransactionIdTx 由本金交易反查镜像的结算单（使用指定事务）
func DealSettlementGetByTransactionIdTx(tx *gorm.DB, transactionId uint32) (*native.DealSettlementORM, error) {
	var s native.DealSettlementORM
	if err := tx.Where("principal_transaction_id = ?", transactionId).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// DealSettlementGetByFeeTransactionIdTx 由利息交易反查结算单（使用指定事务）
func DealSettlementGetByFeeTransactionIdTx(tx *gorm.DB, transactionId uint32) (*native.DealSettlementORM, error) {
	var s native.DealSettlementORM
	if err := tx.Where("fee_transaction_id = ?", transactionId).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// DealEntryListOpen 取某用户某方向的未结清事项（按发生日期 FIFO），用于自动核销
func DealEntryListOpen(userId string, direction native.DealDirection) ([]*native.DealEntryORM, error) {
	return dealEntryListOpen(db, userId, direction)
}

// DealEntryListOpenTx 同上（使用指定事务）
func DealEntryListOpenTx(tx *gorm.DB, userId string, direction native.DealDirection) ([]*native.DealEntryORM, error) {
	return dealEntryListOpen(tx, userId, direction)
}

func dealEntryListOpen(q *gorm.DB, userId string, direction native.DealDirection) ([]*native.DealEntryORM, error) {
	var list []*native.DealEntryORM
	joinAgg := "LEFT JOIN (SELECT entry_id, SUM(amount) AS amount, SUM(write_off) AS write_off " +
		"FROM deal_allocations GROUP BY entry_id) AS a ON a.entry_id = e.id"
	remaining := "(e.amount - COALESCE(a.amount, 0) - COALESCE(a.write_off, 0))"
	if err := q.Table("deal_entries AS e").
		Select("e.*").
		Joins(joinAgg).
		Where("e.user_id = ? AND e.direction = ?", userId, direction).
		Where(remaining + " > 0").
		Order("e.record_date ASC, e.id ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DealAllocationSumTx 统计某条事项的核销合计（使用指定事务）
func DealAllocationSumTx(tx *gorm.DB, entryId uint32) (DealAllocationSum, error) {
	var row DealAllocationSum
	err := tx.Model(&native.DealAllocationORM{}).
		Select("entry_id, COALESCE(SUM(amount), 0) AS amount, COALESCE(SUM(write_off), 0) AS write_off").
		Where("entry_id = ?", entryId).
		Group("entry_id").
		Scan(&row).Error
	return row, err
}

// DealEntryGetByIdTx 按 ID 查询往来事项（使用指定事务，不校验 user）
func DealEntryGetByIdTx(tx *gorm.DB, id uint32) (*native.DealEntryORM, error) {
	var e native.DealEntryORM
	if err := tx.Where("id = ?", id).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}
