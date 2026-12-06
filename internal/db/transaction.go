package db

import (
	"sort"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// TransactionCreate 创建交易记录
func TransactionCreate(t *entity.TransactionORM, tagIds []uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return TransactionCreateTx(tx, t, tagIds)
	})
}

// transactionCreateTx 创建交易记录（使用指定事务）
func TransactionCreateTx(tx *gorm.DB, t *entity.TransactionORM, tagIds []uint32) error {
	if err := tx.Create(t).Error; err != nil {
		return err
	}
	// 同步更新资产账户余额
	if t.AssetAccountId != nil && t.Type != nil && t.Amount != nil {
		if *t.Type == int32(native.TransactionType_TRANSFER) && t.TransferAccountId != nil && *t.TransferAccountId > 0 {
			// 转账逻辑：转出账户减少，转入账户增加
			if err := AssetAccountApplyTransfer(tx, *t.AssetAccountId, *t.TransferAccountId, *t.Amount, false); err != nil {
				return err
			}
		} else {
			// 收支逻辑
			if err := AssetAccountApplyTransaction(tx, *t.AssetAccountId, *t.Type, *t.Amount, false); err != nil {
				return err
			}
		}
	}
	if len(tagIds) > 0 {
		for _, tagId := range tagIds {
			if err := tx.Create(&TransactionTag{TransactionId: *t.Id, TagId: tagId}).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&entity.TagORM{}).Where("id IN ?", tagIds).UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error; err != nil {
			return err
		}
	}
	// 失效统计缓存
	if t.RecordDate != nil {
		InvalidateTransactionStats(tx, *t.UserId, transactionAccountIds(t), *t.RecordDate)
	}
	return nil
}

// transactionAccountIds 一笔流水涉及的资金账户（转出 + 转入）
func transactionAccountIds(t *entity.TransactionORM) []uint32 {
	ids := make([]uint32, 0, 2)
	var primary uint32
	if t.AssetAccountId != nil && *t.AssetAccountId > 0 {
		primary = *t.AssetAccountId
		ids = append(ids, primary)
	}
	if t.TransferAccountId != nil && *t.TransferAccountId > 0 && *t.TransferAccountId != primary {
		ids = append(ids, *t.TransferAccountId)
	}
	return ids
}

// TransactionGetById 根据ID获取交易记录
func TransactionGetById(id uint32, userId string) (*entity.TransactionORM, error) {
	var t entity.TransactionORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TransactionGetByIdAny 按 ID 取流水（不校验归属）
//
// 只给「已经用账户做过群组权限校验」的服务层用。
func TransactionGetByIdAny(id uint32) (*entity.TransactionORM, error) {
	var t entity.TransactionORM
	if err := db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TransactionGetByIdTx 根据ID获取交易记录（使用指定事务）
func TransactionGetByIdTx(tx *gorm.DB, id uint32, userId string) (*entity.TransactionORM, error) {
	var t entity.TransactionORM
	if err := tx.Where("id = ? AND user_id = ?", id, userId).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TransactionList 获取交易列表（仅本人私有账户）
func TransactionList(userId string, startDate, endDate *time.Time, transactionType *native.TransactionType, categoryId, assetAccountId *uint32, tagIds []uint32, page, pageSize int) ([]*entity.TransactionORM, int64, error) {
	return TransactionListScoped(PrivateScope(userId), startDate, endDate, transactionType, categoryId, assetAccountId, tagIds, page, pageSize)
}

// TransactionListScoped 按私有/共享作用域获取交易列表
func TransactionListScoped(scope DataScope, startDate, endDate *time.Time, transactionType *native.TransactionType, categoryId, assetAccountId *uint32, tagIds []uint32, page, pageSize int) ([]*entity.TransactionORM, int64, error) {
	var list []*entity.TransactionORM
	var total int64

	where, args := scope.TxWhere("transactions")
	query := db.Model(&entity.TransactionORM{}).Where(where, args...)

	if startDate != nil {
		query = query.Where("record_date >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("record_date < ?", *endDate)
	}
	if transactionType != nil && *transactionType != native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		query = query.Where("type = ?", *transactionType)
	}
	if categoryId != nil && *categoryId > 0 {
		query = query.Where("category_id = ?", *categoryId)
	}
	if assetAccountId != nil && *assetAccountId > 0 {
		query = query.Where("asset_account_id = ?", *assetAccountId)
	}
	if len(tagIds) > 0 {
		query = query.Where("id IN (SELECT transaction_id FROM transaction_tags WHERE tag_id IN ?)", tagIds)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("record_date DESC, id DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// TransactionUpdate 更新交易记录
func TransactionUpdate(t *entity.TransactionORM, newTagIds []uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return TransactionUpdateTx(tx, t, newTagIds)
	})
}

// TransactionUpdateTx 更新交易记录（使用指定事务）
func TransactionUpdateTx(tx *gorm.DB, t *entity.TransactionORM, newTagIds []uint32) error {
	// 获取旧交易记录（用于撤销资产账户余额影响）
	var oldTx entity.TransactionORM
	if err := tx.Where("id = ?", *t.Id).First(&oldTx).Error; err != nil {
		return err
	}

	// 反向撤销旧交易对账户的影响
	if oldTx.AssetAccountId != nil && *oldTx.AssetAccountId > 0 && oldTx.Type != nil && oldTx.Amount != nil {
		if *oldTx.Type == int32(native.TransactionType_TRANSFER) && oldTx.TransferAccountId != nil && *oldTx.TransferAccountId > 0 {
			// 撤销转账
			if err := AssetAccountApplyTransfer(tx, *oldTx.AssetAccountId, *oldTx.TransferAccountId, *oldTx.Amount, true); err != nil {
				return err
			}
		} else {
			// 撤销收支
			if err := AssetAccountApplyTransaction(tx, *oldTx.AssetAccountId, *oldTx.Type, *oldTx.Amount, true); err != nil {
				return err
			}
		}
	}

	// 获取旧标签
	var oldTags []TransactionTag
	if err := tx.Where("transaction_id = ?", *t.Id).Find(&oldTags).Error; err != nil {
		return err
	}

	// 更新交易
	if err := tx.Where("id = ?", t.Id).Updates(t).Error; err != nil {
		return err
	}

	// 应用新交易对账户的影响
	newAccountId := t.AssetAccountId
	newType := t.Type
	newAmount := t.Amount
	newTransferAccountId := t.TransferAccountId
	if newAccountId == nil {
		newAccountId = oldTx.AssetAccountId
	}
	if newType == nil {
		newType = oldTx.Type
	}
	if newAmount == nil {
		newAmount = oldTx.Amount
	}
	if newTransferAccountId == nil {
		newTransferAccountId = oldTx.TransferAccountId
	}
	if newAccountId != nil && *newAccountId > 0 && newType != nil && newAmount != nil {
		if *newType == int32(native.TransactionType_TRANSFER) && newTransferAccountId != nil && *newTransferAccountId > 0 {
			// 应用转账
			if err := AssetAccountApplyTransfer(tx, *newAccountId, *newTransferAccountId, *newAmount, false); err != nil {
				return err
			}
		} else {
			// 应用收支
			if err := AssetAccountApplyTransaction(tx, *newAccountId, *newType, *newAmount, false); err != nil {
				return err
			}
		}
	}

	// 删除旧标签关联
	if err := tx.Where("transaction_id = ?", *t.Id).Delete(&TransactionTag{}).Error; err != nil {
		return err
	}

	// 减少旧标签使用次数
	if len(oldTags) > 0 {
		oldTagIds := make([]uint32, len(oldTags))
		for i, ot := range oldTags {
			oldTagIds[i] = ot.TagId
		}
		if err := tx.Model(&entity.TagORM{}).Where("id IN ?", oldTagIds).UpdateColumn("usage_count", gorm.Expr("CASE WHEN usage_count > 0 THEN usage_count - 1 ELSE 0 END")).Error; err != nil {
			return err
		}
	}

	// 创建新标签关联
	if len(newTagIds) > 0 {
		for _, tagId := range newTagIds {
			if err := tx.Create(&TransactionTag{TransactionId: *t.Id, TagId: tagId}).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&entity.TagORM{}).Where("id IN ?", newTagIds).UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error; err != nil {
			return err
		}
	}

	// 失效统计缓存：旧账户与新账户两侧的作用域都要失效（改账户时统计会迁移）
	recorder := ""
	if oldTx.UserId != nil {
		recorder = *oldTx.UserId
	}
	if t.UserId != nil {
		recorder = *t.UserId
	}
	txDate := time.Now()
	if oldTx.RecordDate != nil {
		txDate = *oldTx.RecordDate
	}
	if t.RecordDate != nil {
		txDate = *t.RecordDate
	}
	accountIds := append(transactionAccountIds(t), transactionAccountIds(&oldTx)...)
	if recorder != "" {
		InvalidateTransactionStats(tx, recorder, accountIds, txDate)
	}

	return nil
}

// TransactionDelete 删除交易记录
func TransactionDelete(id uint32, userId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return TransactionDeleteTx(tx, id, userId)
	})
}

// TransactionDeleteTx 删除交易记录（使用指定事务）
func TransactionDeleteTx(tx *gorm.DB, id uint32, userId string) error {
	// 获取旧标签
	var oldTags []TransactionTag
	if err := tx.Where("transaction_id = ?", id).Find(&oldTags).Error; err != nil {
		return err
	}

	// 获取交易记录（用于缓存失效和撤销账户余额）
	var txOrm entity.TransactionORM
	if err := tx.Where("id = ? AND user_id = ?", id, userId).First(&txOrm).Error; err != nil {
		return err
	}

	// 反向撤销对资产账户的影响
	if txOrm.AssetAccountId != nil && *txOrm.AssetAccountId > 0 && txOrm.Type != nil && txOrm.Amount != nil {
		if *txOrm.Type == int32(native.TransactionType_TRANSFER) && txOrm.TransferAccountId != nil && *txOrm.TransferAccountId > 0 {
			// 撤销转账
			if err := AssetAccountApplyTransfer(tx, *txOrm.AssetAccountId, *txOrm.TransferAccountId, *txOrm.Amount, true); err != nil {
				return err
			}
		} else {
			// 撤销收支
			if err := AssetAccountApplyTransaction(tx, *txOrm.AssetAccountId, *txOrm.Type, *txOrm.Amount, true); err != nil {
				return err
			}
		}
	}

	// 软删除交易
	if err := tx.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.TransactionORM{}).Error; err != nil {
		return err
	}

	// 删除标签关联
	if err := tx.Where("transaction_id = ?", id).Delete(&TransactionTag{}).Error; err != nil {
		return err
	}

	// 减少标签使用次数
	if len(oldTags) > 0 {
		oldTagIds := make([]uint32, len(oldTags))
		for i, ot := range oldTags {
			oldTagIds[i] = ot.TagId
		}
		if err := tx.Model(&entity.TagORM{}).Where("id IN ?", oldTagIds).UpdateColumn("usage_count", gorm.Expr("CASE WHEN usage_count > 0 THEN usage_count - 1 ELSE 0 END")).Error; err != nil {
			return err
		}
	}

	// 失效统计缓存
	if txOrm.RecordDate != nil {
		InvalidateTransactionStats(tx, userId, transactionAccountIds(&txOrm), *txOrm.RecordDate)
	}

	return nil
}

// TransactionSummary 月度收支汇总
// statsDateRange 计算统计查询的日期范围
// 优先使用自定义区间，否则从 year/month 计算
func statsDateRange(year, month int, customStart, customEnd *time.Time) (start, end time.Time) {
	if customStart != nil && customEnd != nil {
		return *customStart, customEnd.AddDate(0, 0, 1) // end 日期 +1 天变为开区间上界
	}
	if month == 0 {
		start = time.Date(year, time.January, 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(1, 0, 0)
	} else {
		start = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(0, 1, 0)
	}
	return
}

func TransactionSummary(userId string, year, month int, customStart, customEnd *time.Time) (income, expense int64, err error) {
	return TransactionSummaryScoped(PrivateScope(userId), year, month, customStart, customEnd)
}

// TransactionSummaryScoped 按私有/共享作用域汇总收支
func TransactionSummaryScoped(scope DataScope, year, month int, customStart, customEnd *time.Time) (income, expense int64, err error) {
	start, end := statsDateRange(year, month, customStart, customEnd)
	where, args := scope.TxAssetWhere("transactions")

	var result struct {
		Income  int64
		Expense int64
	}

	query := db.Model(&entity.TransactionORM{}).
		Select("SUM(CASE WHEN type = ? THEN amount ELSE 0 END) as income, SUM(CASE WHEN type = ? THEN amount ELSE 0 END) as expense", native.TransactionType_INCOME, native.TransactionType_EXPENSE).
		Where("record_date >= ? AND record_date < ?", start, end).
		Where("COALESCE(exclude_from_stats, false) = false")
	err = query.Where(where, args...).Scan(&result).Error

	return result.Income, result.Expense, err
}

// TransactionCategoryStats 分类统计（仅本人私有账户）
func TransactionCategoryStats(userId string, year, month int, transactionType native.TransactionType, customStart, customEnd *time.Time) ([]*native.CategoryStat, error) {
	return TransactionCategoryStatsScoped(PrivateScope(userId), year, month, transactionType, customStart, customEnd)
}

// TransactionCategoryStatsScoped 分类统计
//
// 共享账里的流水可能用各成员自己的分类，所以按 category_id 关联分类名，
// 不再限定分类必须属于当前用户。
func TransactionCategoryStatsScoped(scope DataScope, year, month int, transactionType native.TransactionType, customStart, customEnd *time.Time) ([]*native.CategoryStat, error) {
	start, end := statsDateRange(year, month, customStart, customEnd)
	where, args := scope.TxAssetWhere("t")
	args = append(args, start, end, transactionType)

	raw := `
		SELECT
			COALESCE(c.id, 0) as category_id,
			COALESCE(c.name, '') as category_name,
			COALESCE(SUM(t.amount), 0) as total_amount
		FROM transactions t
		LEFT JOIN categories c ON c.id = t.category_id
		WHERE ` + where + `
			AND t.record_date >= ? AND t.record_date < ? AND t.type = ?
			AND COALESCE(t.exclude_from_stats, false) = false
		GROUP BY c.id, c.name
		HAVING COALESCE(SUM(t.amount), 0) > 0
		ORDER BY total_amount DESC
	`

	var stats []*native.CategoryStat
	if err := db.Raw(raw, args...).Scan(&stats).Error; err != nil {
		return nil, err
	}
	fillCategoryPercent(stats)
	return stats, nil
}

// fillCategoryPercent 计算分类占比
func fillCategoryPercent(stats []*native.CategoryStat) {
	var total int64
	for _, s := range stats {
		if s.TotalAmount != nil {
			total += *s.TotalAmount
		}
	}
	if total <= 0 {
		return
	}
	for _, s := range stats {
		if s.TotalAmount != nil {
			p := float32(*s.TotalAmount) / float32(total) * 100
			s.Percentage = &p
		}
	}
}

// TransactionAssetAccountStats 资产账户统计（仅本人私有账户）
func TransactionAssetAccountStats(userId string, year, month int, transactionType *native.TransactionType, customStart, customEnd *time.Time) ([]*native.AssetAccountStat, error) {
	return TransactionAssetAccountStatsScoped(PrivateScope(userId), year, month, transactionType, customStart, customEnd)
}

// TransactionAssetAccountStatsScoped 资产账户统计
//
// 共享账户的流水对群组成员统一口径：账户属于群组，谁记的账都算这个账户。
func TransactionAssetAccountStatsScoped(scope DataScope, year, month int, transactionType *native.TransactionType, customStart, customEnd *time.Time) ([]*native.AssetAccountStat, error) {
	start, end := statsDateRange(year, month, customStart, customEnd)

	txType := native.TransactionType_EXPENSE
	if transactionType != nil && *transactionType != native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		txType = *transactionType
	}

	accountWhere := "a.user_id = ? AND COALESCE(a.group_id, 0) = 0"
	accountArgs := []any{scope.UserId}
	if scope.IsGroup() {
		accountWhere = "a.group_id = ?"
		accountArgs = []any{scope.GroupId}
	}
	// 占位符顺序：JOIN 里的 record_date/type 在前，WHERE 里的账户条件在后
	args := append([]any{start, end, txType}, accountArgs...)

	raw := `
		SELECT
			a.id as asset_account_id,
			a.name as asset_account_name,
			COALESCE(SUM(t.amount), 0) as total_amount
		FROM asset_accounts a
		LEFT JOIN transactions t ON t.asset_account_id = a.id AND t.record_date >= ? AND t.record_date < ? AND t.type = ? AND COALESCE(t.exclude_from_stats, false) = false
		WHERE ` + accountWhere + `
		GROUP BY a.id, a.name
		HAVING COALESCE(SUM(t.amount), 0) > 0
		ORDER BY total_amount DESC
	`

	var stats []*native.AssetAccountStat
	if err := db.Raw(raw, args...).Scan(&stats).Error; err != nil {
		return nil, err
	}
	fillAssetPercent(stats)
	return stats, nil
}

// fillAssetPercent 计算账户占比
func fillAssetPercent(stats []*native.AssetAccountStat) {
	var total int64
	for _, s := range stats {
		if s.TotalAmount != nil {
			total += *s.TotalAmount
		}
	}
	if total <= 0 {
		return
	}
	for _, s := range stats {
		if s.TotalAmount != nil {
			p := float32(*s.TotalAmount) / float32(total) * 100
			s.Percentage = &p
		}
	}
}

// TransactionTagStats 标签统计（仅本人私有账户）
func TransactionTagStats(userId string, year, month int, transactionType *native.TransactionType, customStart, customEnd *time.Time) ([]*native.TagStat, error) {
	return TransactionTagStatsScoped(PrivateScope(userId), year, month, transactionType, customStart, customEnd)
}

// TransactionTagStatsScoped 标签统计
//
// 共享账里各成员用的是自己的标签，所以群组口径按标签 ID 关联名称，
// 不再限定标签必须属于当前用户。
func TransactionTagStatsScoped(scope DataScope, year, month int, transactionType *native.TransactionType, customStart, customEnd *time.Time) ([]*native.TagStat, error) {
	start, end := statsDateRange(year, month, customStart, customEnd)

	var stats []*native.TagStat
	var raw string
	var args []any

	typeClause := ""
	if transactionType != nil && *transactionType != native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		typeClause = " AND tr.type = ?"
		args = append(args, *transactionType)
	}

	if scope.IsGroup() {
		args = append([]any{start, end}, args...)
		args = append(args, scope.GroupId)
		raw = `
			SELECT
				tg.id as tag_id,
				tg.name as tag_name,
				COALESCE(SUM(tr.amount), 0) as total_amount,
				tg.usage_count
			FROM tags tg
			JOIN transaction_tags tt ON tt.tag_id = tg.id
			JOIN transactions tr ON tr.id = tt.transaction_id
				AND tr.record_date >= ? AND tr.record_date < ?` + typeClause + `
				AND COALESCE(tr.exclude_from_stats, false) = false
			WHERE EXISTS (
				SELECT 1 FROM asset_accounts a
				WHERE a.group_id = ? AND a.id = tr.asset_account_id)
			GROUP BY tg.id, tg.name, tg.usage_count
		`
	} else {
		args = append([]any{scope.UserId, start, end}, args...)
		args = append(args, scope.UserId)
		raw = `
			SELECT
				tg.id as tag_id,
				tg.name as tag_name,
				COALESCE(SUM(tr.amount), 0) as total_amount,
				tg.usage_count
			FROM tags tg
			LEFT JOIN transaction_tags tt ON tt.tag_id = tg.id
			LEFT JOIN transactions tr ON tr.id = tt.transaction_id
				AND tr.user_id = ? AND tr.record_date >= ? AND tr.record_date < ?` + typeClause + `
				AND COALESCE(tr.exclude_from_stats, false) = false
				AND NOT EXISTS (
					SELECT 1 FROM asset_accounts a
					WHERE COALESCE(a.group_id, 0) > 0 AND a.id = tr.asset_account_id)
			WHERE tg.user_id = ?
			GROUP BY tg.id, tg.name, tg.usage_count
		`
	}

	if err := db.Raw(raw, args...).Scan(&stats).Error; err != nil {
		return nil, err
	}

	// 过滤掉无金额的标签
	var filtered []*native.TagStat
	for _, s := range stats {
		if s.TotalAmount != nil && *s.TotalAmount > 0 {
			filtered = append(filtered, s)
		}
	}
	return filtered, nil
}

// GetTransactionTagIds 获取交易的标签ID列表
func GetTransactionTagIds(transactionId uint32) ([]uint32, error) {
	var tags []TransactionTag
	if err := db.Where("transaction_id = ?", transactionId).Find(&tags).Error; err != nil {
		return nil, err
	}
	ids := make([]uint32, len(tags))
	for i, t := range tags {
		ids[i] = t.TagId
	}
	return ids, nil
}

// TransactionTrendRow 趋势查询的一行（按天或按月聚合）
type TransactionTrendRow struct {
	Label   string
	Income  int64
	Expense int64
}

// TransactionTrend 按天/按月聚合收支，用于统计页折线图
//
// 与 TransactionSummary 同一口径：只算 income/expense，
// 并且必须排除 exclude_from_stats（往来本金/结算不计入收支）。
//
// **分桶在 Go 里按本地时区做**，不用 SQL 的日期函数：数据库存的是时间点，
// SQL 的 to_char / strftime 会按「数据库会话时区」截断，本地 10-01 00:00(+08)
// 会被算成 09-30，按天/按月都会错位（见 排错记录 §4.16）。
func TransactionTrend(userId string, start, end time.Time, byMonth bool) ([]TransactionTrendRow, error) {
	return TransactionTrendScoped(PrivateScope(userId), start, end, byMonth)
}

// TransactionTrendScoped 按私有/共享作用域聚合收支趋势
func TransactionTrendScoped(scope DataScope, start, end time.Time, byMonth bool) ([]TransactionTrendRow, error) {
	var rows []struct {
		RecordDate time.Time
		Type       int32
		Amount     int64
	}
	where, args := scope.TxAssetWhere("transactions")
	if err := db.Model(&entity.TransactionORM{}).
		Select("record_date, type, amount").
		Where(where, args...).
		Where("record_date >= ? AND record_date < ?", start, end).
		Where("COALESCE(exclude_from_stats, false) = false").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	type agg struct{ income, expense int64 }
	buckets := make(map[string]*agg, 64)
	for _, r := range rows {
		label := r.RecordDate.In(time.Local).Format("2006-01-02")
		if byMonth {
			label = r.RecordDate.In(time.Local).Format("2006-01")
		}
		a, ok := buckets[label]
		if !ok {
			a = &agg{}
			buckets[label] = a
		}
		switch native.TransactionType(r.Type) {
		case native.TransactionType_INCOME:
			a.income += r.Amount
		case native.TransactionType_EXPENSE:
			a.expense += r.Amount
		}
	}

	// 标签是 ISO 格式，字典序即时间序
	labels := make([]string, 0, len(buckets))
	for label := range buckets {
		labels = append(labels, label)
	}
	sort.Strings(labels)

	out := make([]TransactionTrendRow, 0, len(labels))
	for _, label := range labels {
		out = append(out, TransactionTrendRow{
			Label:   label,
			Income:  buckets[label].income,
			Expense: buckets[label].expense,
		})
	}
	return out, nil
}
