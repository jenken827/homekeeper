package db

import (
	"database/sql/driver"
	"fmt"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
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
func DealEntryCreateTx(tx *gorm.DB, e *entity.DealEntryORM) error {
	return tx.Create(e).Error
}

// DealEntryGetById 按 ID 查询当前用户的往来事项
func DealEntryGetById(id uint32, userId string) (*entity.DealEntryORM, error) {
	var e entity.DealEntryORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// DealEntryList 查询往来事项列表
//
// status 是派生状态（remaining 与 amount 的关系），用 LEFT JOIN 聚合子查询在 SQL 里过滤，
// 保证分页 total 与筛选结果一致。
// DealEntryFilter 往来事项的公共筛选条件（列表 / 分组 / 自动核销共用）
type DealEntryFilter struct {
	Direction      *native.DealDirection
	Status         *native.DealStatus
	Kind           *native.DealKind
	AssetAccountId *uint32
	EntryId        *uint32    // 只针对某一条事项
	DateFrom       *time.Time // 发生日期下界（含）
	DateTo         *time.Time // 发生日期上界（含）
	// IncludeSettled 为 false 时排除已结清事项（往来页默认口径）
	IncludeSettled bool
	// OnlyOpen 为 true 时只看还有余额的事项（自动核销用）
	OnlyOpen bool
	// AsOf 非空时只考虑发生日期不晚于该日期的事项。
	// 历史回放（补建旧交易的镜像）必须带它：否则 5 月的还款会去冲抵 8 月的消费。
	AsOf *time.Time
}

const dealRemainingExpr = "(e.amount - COALESCE(a.amount, 0) - COALESCE(a.write_off, 0))"

const dealAllocJoin = "LEFT JOIN (SELECT entry_id, SUM(amount) AS amount, SUM(write_off) AS write_off " +
	"FROM deal_allocations GROUP BY entry_id) AS a ON a.entry_id = e.id"

// apply 把筛选条件挂到查询上
func (f DealEntryFilter) apply(q *gorm.DB) *gorm.DB {
	if f.Direction != nil && *f.Direction != native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		q = q.Where("e.direction = ?", *f.Direction)
	}
	if f.Kind != nil && *f.Kind != native.DealKind_DEAL_KIND_UNSPECIFIED {
		q = q.Where("e.kind = ?", *f.Kind)
	}
	if f.AssetAccountId != nil && *f.AssetAccountId > 0 {
		q = q.Where("e.asset_account_id = ?", *f.AssetAccountId)
	}
	if f.EntryId != nil && *f.EntryId > 0 {
		q = q.Where("e.id = ?", *f.EntryId)
	}
	if f.DateFrom != nil {
		q = q.Where("e.record_date >= ?", *f.DateFrom)
	}
	if f.DateTo != nil {
		q = q.Where("e.record_date < ?", f.DateTo.AddDate(0, 0, 1))
	}
	if f.AsOf != nil {
		q = q.Where("e.record_date <= ?", *f.AsOf)
	}
	if f.Status != nil && *f.Status != native.DealStatus_DEAL_STATUS_UNSPECIFIED {
		switch *f.Status {
		case native.DealStatus_OPEN:
			q = q.Where(dealRemainingExpr + " = e.amount")
		case native.DealStatus_PARTIAL:
			q = q.Where(dealRemainingExpr + " > 0 AND " + dealRemainingExpr + " < e.amount")
		case native.DealStatus_SETTLED:
			q = q.Where(dealRemainingExpr + " <= 0")
		}
	} else {
		if !f.IncludeSettled {
			q = q.Where(dealRemainingExpr + " > 0")
		}
	}
	if f.OnlyOpen {
		q = q.Where(dealRemainingExpr + " > 0")
	}
	return q
}

func dealEntryQuery(userId string) *gorm.DB {
	return db.Table("deal_entries AS e").Joins(dealAllocJoin).Where("e.user_id = ?", userId)
}

func DealEntryList(userId string, f DealEntryFilter, page, pageSize int) ([]*entity.DealEntryORM, int64, error) {
	base := f.apply(dealEntryQuery(userId))

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []*entity.DealEntryORM
	q := base.Select("e.*").Order("e.record_date DESC, e.id DESC")
	if page > 0 && pageSize > 0 {
		q = q.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// FlexTime 兼容不同驱动的聚合时间列
//
// PostgreSQL 的 MIN(timestamp) 直接返回 time.Time，而 SQLite（glebarez 纯 Go 驱动）
// 返回字符串，GORM 的 Scan 到 *time.Time 会报
// "unsupported Scan, storing driver.Value type string into type *time.Time"。
type FlexTime struct {
	T *time.Time
}

var flexTimeLayouts = []string{
	"2006-01-02 15:04:05.999999999-07:00",
	"2006-01-02 15:04:05-07:00",
	"2006-01-02 15:04:05.999999999-07",
	"2006-01-02 15:04:05-07",
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

// Scan 实现 sql.Scanner
func (f *FlexTime) Scan(v any) error {
	switch x := v.(type) {
	case nil:
		f.T = nil
	case time.Time:
		f.T = &x
	case []byte:
		return f.parse(string(x))
	case string:
		return f.parse(x)
	default:
		return fmt.Errorf("FlexTime: 不支持的类型 %T", v)
	}
	return nil
}

// Value 实现 driver.Valuer（GORM 要求 Scanner 字段同时实现 Valuer）
func (f FlexTime) Value() (driver.Value, error) {
	if f.T == nil {
		return nil, nil
	}
	return *f.T, nil
}

func (f *FlexTime) parse(s string) error {
	for _, layout := range flexTimeLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			f.T = &t
			return nil
		}
	}
	return fmt.Errorf("FlexTime: 无法解析时间 %q", s)
}

// DealEntryGroupRow 分组聚合结果（按 往来账户 + 方向 + 场景）
type DealEntryGroupRow struct {
	AssetAccountId *uint32
	Direction      *int32
	Kind           *int32 // 组内只有一种场景时才有意义
	KindCount      int64  // 组内出现的场景种类数
	Count          int64
	OpenCount      int64
	TotalAmount    int64
	TotalRemaining int64
	EarliestDate   FlexTime
	LatestDate     FlexTime
	SingleEntryId  *uint32
}

// DealEntryGroupList 按「往来账户 + 方向」聚合，用于往来页折叠展示
//
// 分组键只到账户+方向：结算本来就是「往这个账户还一笔钱」，
// 场景（借贷/先用后付/垫付）只是账户下的细分，混在一起也不会串账。
// 聚合统计覆盖分组内全部事项（含已结清，这样「173 笔 / 累计 ¥6,123.14」是诚实的），
// 但**分组本身是否展示**由未结清条数决定：默认口径下没有余额的分组直接不返回。
func DealEntryGroupList(userId string, f DealEntryFilter) ([]DealEntryGroupRow, error) {
	stat := f
	stat.IncludeSettled = true
	stat.OnlyOpen = false

	var rows []DealEntryGroupRow
	err := stat.apply(dealEntryQuery(userId)).
		Select("e.asset_account_id AS asset_account_id, e.direction AS direction, " +
			"MIN(e.kind) AS kind, COUNT(DISTINCT e.kind) AS kind_count, " +
			"COUNT(*) AS count, " +
			"SUM(CASE WHEN " + dealRemainingExpr + " > 0 THEN 1 ELSE 0 END) AS open_count, " +
			"SUM(e.amount) AS total_amount, " +
			"SUM(CASE WHEN " + dealRemainingExpr + " > 0 THEN " + dealRemainingExpr + " ELSE 0 END) AS total_remaining, " +
			"MIN(e.record_date) AS earliest_date, MAX(e.record_date) AS latest_date, " +
			"MIN(e.id) AS single_entry_id").
		Group("e.asset_account_id, e.direction").
		Order("MAX(e.record_date) DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	// 没显式指定状态、也没要求包含已结清时，隐藏已经没有余额的分组
	if f.Status == nil && !f.IncludeSettled {
		out := make([]DealEntryGroupRow, 0, len(rows))
		for _, r := range rows {
			if r.OpenCount > 0 {
				out = append(out, r)
			}
		}
		return out, nil
	}
	return rows, nil
}

// DealEntryUpdateTx 更新往来事项（使用指定事务）
func DealEntryUpdateTx(tx *gorm.DB, e *entity.DealEntryORM) error {
	return tx.Model(&entity.DealEntryORM{}).Where("id = ?", e.Id).Updates(e).Error
}

// DealEntryDeleteTx 硬删除往来事项（使用指定事务）
func DealEntryDeleteTx(tx *gorm.DB, id uint32, userId string) error {
	return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.DealEntryORM{}).Error
}

// DealEntrySetTransactionIdTx 回填事项关联的发生交易（使用指定事务）
func DealEntrySetTransactionIdTx(tx *gorm.DB, id, transactionId uint32) error {
	return tx.Model(&entity.DealEntryORM{}).Where("id = ?", id).
		Update("transaction_id", transactionId).Error
}

// ---------- DealAllocation ----------

// DealAllocationCreateTx 创建核销明细（使用指定事务）
func DealAllocationCreateTx(tx *gorm.DB, a *entity.DealAllocationORM) error {
	return tx.Create(a).Error
}

// DealAllocationSumByEntries 批量统计多条事项的核销额（避免列表 N+1）
func DealAllocationSumByEntries(entryIds []uint32) (map[uint32]DealAllocationSum, error) {
	result := make(map[uint32]DealAllocationSum, len(entryIds))
	if len(entryIds) == 0 {
		return result, nil
	}
	var rows []DealAllocationSum
	if err := db.Model(&entity.DealAllocationORM{}).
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
func DealAllocationListBySettlements(settlementIds []uint32) ([]*entity.DealAllocationORM, error) {
	if len(settlementIds) == 0 {
		return nil, nil
	}
	var list []*entity.DealAllocationORM
	if err := db.Where("settlement_id IN ?", settlementIds).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DealAllocationEntryIdsBySettlement 查询某结算单核销了哪些事项
func DealAllocationEntryIdsBySettlement(settlementId uint32) ([]uint32, error) {
	var ids []uint32
	if err := db.Model(&entity.DealAllocationORM{}).
		Where("settlement_id = ?", settlementId).
		Pluck("entry_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// DealAllocationSettlementIdsByEntryTx 列出核销过某事项的结算单 id（去重）
//
// 删除已核销的事项前要先知道「删了它会影响哪几张结算单」，删完再逐张重跑 FIFO。
func DealAllocationSettlementIdsByEntryTx(tx *gorm.DB, entryId uint32) ([]uint32, error) {
	var ids []uint32
	if err := tx.Model(&entity.DealAllocationORM{}).
		Where("entry_id = ?", entryId).
		Distinct().Pluck("settlement_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// DealSettlementListByIdsTx 按 id 批量取结算单（使用指定事务）
func DealSettlementListByIdsTx(tx *gorm.DB, ids []uint32) ([]*entity.DealSettlementORM, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var list []*entity.DealSettlementORM
	if err := tx.Where("id IN ?", ids).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DealAllocationDeleteByEntryTx 删除某事项的全部核销明细（使用指定事务）
func DealAllocationDeleteByEntryTx(tx *gorm.DB, entryId uint32, userId string) error {
	return tx.Where("entry_id = ? AND user_id = ?", entryId, userId).
		Delete(&entity.DealAllocationORM{}).Error
}

// DealAllocationDeleteBySettlementTx 删除某结算单的全部核销明细（使用指定事务）
func DealAllocationDeleteBySettlementTx(tx *gorm.DB, settlementId uint32) error {
	return tx.Where("settlement_id = ?", settlementId).Delete(&entity.DealAllocationORM{}).Error
}

// DealAllocationDeleteByEntryTxUnscopedUser 删除某事项的全部核销明细（不校验 user，内部用）
func DealAllocationDeleteByEntryTxUnscopedUser(tx *gorm.DB, entryId uint32) error {
	return tx.Where("entry_id = ?", entryId).Delete(&entity.DealAllocationORM{}).Error
}

// ---------- DealSettlement ----------

// DealSettlementCreateTx 创建结算单（使用指定事务）
func DealSettlementCreateTx(tx *gorm.DB, s *entity.DealSettlementORM) error {
	return tx.Create(s).Error
}

// DealSettlementGetById 按 ID 查询当前用户的结算单
func DealSettlementGetById(id uint32, userId string) (*entity.DealSettlementORM, error) {
	var s entity.DealSettlementORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// DealSettlementList 查询结算单列表（可按事项过滤）
func DealSettlementList(userId string, entryId *uint32, direction *native.DealDirection,
	page, pageSize int) ([]*entity.DealSettlementORM, int64, error) {

	q := db.Model(&entity.DealSettlementORM{}).Where("user_id = ?", userId)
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
	var list []*entity.DealSettlementORM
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
	return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.DealSettlementORM{}).Error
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
func DealEntryGetByTransactionId(transactionId uint32, userId string) (*entity.DealEntryORM, error) {
	var e entity.DealEntryORM
	if err := db.Where("transaction_id = ? AND user_id = ?", transactionId, userId).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// DealEntryGetByTransactionIdTx 同上（使用指定事务）
func DealEntryGetByTransactionIdTx(tx *gorm.DB, transactionId uint32) (*entity.DealEntryORM, error) {
	var e entity.DealEntryORM
	if err := tx.Where("transaction_id = ?", transactionId).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// DealSettlementGetByTransactionIdTx 由本金交易反查镜像的结算单（使用指定事务）
func DealSettlementGetByTransactionIdTx(tx *gorm.DB, transactionId uint32) (*entity.DealSettlementORM, error) {
	var s entity.DealSettlementORM
	if err := tx.Where("principal_transaction_id = ?", transactionId).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// DealSettlementGetByFeeTransactionIdTx 由利息交易反查结算单（使用指定事务）
func DealSettlementGetByFeeTransactionIdTx(tx *gorm.DB, transactionId uint32) (*entity.DealSettlementORM, error) {
	var s entity.DealSettlementORM
	if err := tx.Where("fee_transaction_id = ?", transactionId).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// DealEntryListByIds 按 ID 批量取事项（用于分组里「只有一条」的明细回填）
func DealEntryListByIds(userId string, ids []uint32) ([]*entity.DealEntryORM, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var list []*entity.DealEntryORM
	if err := db.Table("deal_entries AS e").Joins(dealAllocJoin).
		Where("e.user_id = ? AND e.id IN ?", userId, ids).
		Select("e.*").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DealAccountIds 取全部往来型账户 id
func DealAccountIds() ([]uint32, error) {
	var ids []uint32
	if err := db.Model(&entity.AssetAccountORM{}).
		Where("account_type = ?", int32(native.AccountType_DEAL)).
		Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// DealEntryListOpen 取某用户某方向的未结清事项（按发生日期 FIFO），用于自动核销
func DealEntryListOpen(userId string, f DealEntryFilter) ([]*entity.DealEntryORM, error) {
	return dealEntryListOpen(db, userId, f)
}

// DealEntryListOpenTx 同上（使用指定事务）
func DealEntryListOpenTx(tx *gorm.DB, userId string, f DealEntryFilter) ([]*entity.DealEntryORM, error) {
	return dealEntryListOpen(tx, userId, f)
}

// dealEntryListOpen 自动核销的候选集：必须带上账户/日期范围，
// 否则「还信用卡」会去冲抵同一方向上更早的个人借款。
func dealEntryListOpen(q *gorm.DB, userId string, f DealEntryFilter) ([]*entity.DealEntryORM, error) {
	f.IncludeSettled = true
	f.Status = nil
	f.OnlyOpen = true
	filtered := f.apply(q.Table("deal_entries AS e").Joins(dealAllocJoin).Where("e.user_id = ?", userId))

	var list []*entity.DealEntryORM
	if err := filtered.Select("e.*").
		Order("e.record_date ASC, e.id ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DealAllocationSumTx 统计某条事项的核销合计（使用指定事务）
func DealAllocationSumTx(tx *gorm.DB, entryId uint32) (DealAllocationSum, error) {
	var row DealAllocationSum
	err := tx.Model(&entity.DealAllocationORM{}).
		Select("entry_id, COALESCE(SUM(amount), 0) AS amount, COALESCE(SUM(write_off), 0) AS write_off").
		Where("entry_id = ?", entryId).
		Group("entry_id").
		Scan(&row).Error
	return row, err
}

// DealEntryGetByIdTx 按 ID 查询往来事项（使用指定事务，不校验 user）
func DealEntryGetByIdTx(tx *gorm.DB, id uint32) (*entity.DealEntryORM, error) {
	var e entity.DealEntryORM
	if err := tx.Where("id = ?", id).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}
