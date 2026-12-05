package db

import (
	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// AssetAccountCreate 创建资产账户
func AssetAccountCreate(a *entity.AssetAccountORM) error {
	return db.Create(a).Error
}

// AssetAccountList 获取资产账户列表
func AssetAccountList(userId string, page, pageSize int) ([]*entity.AssetAccountORM, int64, error) {
	var list []*entity.AssetAccountORM
	var total int64

	query := db.Model(&entity.AssetAccountORM{}).Where("user_id = ?", userId)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 && pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Offset(offset).Limit(pageSize)
	}

	if err := query.Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// AssetAccountGetById 根据ID获取资产账户
func AssetAccountGetById(id uint32, userId string) (*entity.AssetAccountORM, error) {
	var a entity.AssetAccountORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// AssetAccountGetByIdAny 按 ID 取账户（不校验归属）
//
// 只给「已经做过家庭权限校验」的服务层用；不要拿它直接对外提供接口。
func AssetAccountGetByIdAny(id uint32) (*entity.AssetAccountORM, error) {
	var a entity.AssetAccountORM
	if err := db.Where("id = ?", id).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// AssetAccountsByIds 批量取账户（流水列表回填账户名用）
func AssetAccountsByIds(ids []uint32) ([]*entity.AssetAccountORM, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []*entity.AssetAccountORM
	if err := db.Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// AssetAccountSetFamily 切换账户归属（0 = 私有；>0 = 家庭共享）
func AssetAccountSetFamily(id uint32, familyId uint32) error {
	return db.Model(&entity.AssetAccountORM{}).Where("id = ?", id).
		Update("family_id", familyId).Error
}

// assetAccountScopeWhere 私有/共享列表的过滤条件
//
// 私有 = 本人创建的、且没有挂在家庭上的账户；共享 = family_id 等于当前家庭。
func assetAccountScopeWhere(userId string, familyId uint32, includePrivate, includeFamily bool) (string, []any) {
	switch {
	case includePrivate && includeFamily && familyId > 0:
		return "((user_id = ? AND COALESCE(family_id, 0) = 0) OR family_id = ?)", []any{userId, familyId}
	case includeFamily && familyId > 0:
		return "family_id = ?", []any{familyId}
	case includePrivate:
		return "user_id = ? AND COALESCE(family_id, 0) = 0", []any{userId}
	default:
		return "1 = 0", nil
	}
}

// AssetAccountListScoped 按私有/共享作用域列出账户
func AssetAccountListScoped(userId string, familyId uint32, includePrivate, includeFamily bool, page, pageSize int) ([]*entity.AssetAccountORM, int64, error) {
	var list []*entity.AssetAccountORM
	var total int64

	where, args := assetAccountScopeWhere(userId, familyId, includePrivate, includeFamily)
	query := db.Model(&entity.AssetAccountORM{}).Where(where, args...)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 && pageSize > 0 {
		query = query.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	if err := query.Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// AssetAccountGetByIdTx 根据ID获取资产账户（使用指定事务）
//
// 事务内必须用这个版本：glebarez/sqlite 是共享缓存单写连接，
// 事务开着时再用全局 db 查询会自锁死。
func AssetAccountGetByIdTx(tx *gorm.DB, id uint32, userId string) (*entity.AssetAccountORM, error) {
	var a entity.AssetAccountORM
	if err := tx.Where("id = ? AND user_id = ?", id, userId).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// AssetAccountUpdate 更新资产账户
func AssetAccountUpdate(a *entity.AssetAccountORM) error {
	return db.Where("id = ?", a.Id).Updates(a).Error
}

// AssetAccountDelete 删除资产账户
func AssetAccountDelete(id uint32, userId string) error {
	return db.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.AssetAccountORM{}).Error
}

// AssetAccountApplyTransaction 应用交易对账户余额的影响
// txType: 1=支出, 2=收入; amount: 交易金额; isReverse: true=撤销(删除/修改时反向操作)
func AssetAccountApplyTransaction(tx *gorm.DB, accountId uint32, txType int32, amount int64, isReverse bool) error {
	if accountId == 0 {
		return nil
	}
	sign := int64(1)
	if isReverse {
		sign = -1
	}

	if txType == int32(native.TransactionType_INCOME) { // type=2 收入
		// 使用单独的 Update 调用确保每个字段都被正确更新
		if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", accountId).Update("current_balance", gorm.Expr("current_balance + ?", sign*amount)).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", accountId).Update("income", gorm.Expr("income + ?", sign*amount)).Error; err != nil {
			return err
		}
	} else if txType == int32(native.TransactionType_EXPENSE) { // type=1 支出
		// 使用单独的 Update 调用确保每个字段都被正确更新
		if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", accountId).Update("current_balance", gorm.Expr("current_balance - ?", sign*amount)).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", accountId).Update("expense", gorm.Expr("expense + ?", sign*amount)).Error; err != nil {
			return err
		}
	}

	return nil
}

// AssetAccountApplyTransfer 应用转账对账户余额的影响
// fromAccountId: 转出账户, toAccountId: 转入账户, amount: 金额, isReverse: true=撤销
func AssetAccountApplyTransfer(tx *gorm.DB, fromAccountId, toAccountId uint32, amount int64, isReverse bool) error {
	sign := int64(1)
	if isReverse {
		sign = -1
	}

	// 转出账户减少余额，记录支出
	if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", fromAccountId).Update("current_balance", gorm.Expr("current_balance - ?", sign*amount)).Error; err != nil {
		return err
	}
	if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", fromAccountId).Update("expense", gorm.Expr("expense + ?", sign*amount)).Error; err != nil {
		return err
	}

	// 转入账户增加余额，记录收入
	if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", toAccountId).Update("current_balance", gorm.Expr("current_balance + ?", sign*amount)).Error; err != nil {
		return err
	}
	if err := tx.Model(&entity.AssetAccountORM{}).Where("id = ?", toAccountId).Update("income", gorm.Expr("income + ?", sign*amount)).Error; err != nil {
		return err
	}

	return nil
}

// AssetAccountSummary 资产账户汇总统计（含每个账户的收支明细）
func AssetAccountSummary(userId string) (totalAssets, totalIncome, totalExpense int64, accounts []*native.AssetAccountStatItem, err error) {
	return AssetAccountSummaryScoped(userId, 0, true, false)
}

// AssetAccountSummaryScoped 按私有/共享作用域汇总
func AssetAccountSummaryScoped(userId string, familyId uint32, includePrivate, includeFamily bool) (totalAssets, totalIncome, totalExpense int64, accounts []*native.AssetAccountStatItem, err error) {
	where, args := assetAccountScopeWhere(userId, familyId, includePrivate, includeFamily)

	// 汇总：直接 SUM 资产表字段
	var result struct {
		TotalAssets  int64
		TotalIncome  int64
		TotalExpense int64
	}
	err = db.Model(&entity.AssetAccountORM{}).
		Select("COALESCE(SUM(current_balance), 0) as total_assets, COALESCE(SUM(income), 0) as total_income, COALESCE(SUM(expense), 0) as total_expense").
		Where(where, args...).
		Scan(&result).Error
	if err != nil {
		return 0, 0, 0, nil, err
	}

	// 各账户明细：直接查资产表
	var list []*entity.AssetAccountORM
	err = db.Where(where, args...).
		Order("sort_order ASC, id ASC").
		Find(&list).Error
	if err != nil {
		return 0, 0, 0, nil, err
	}

	for _, a := range list {
		accounts = append(accounts, &native.AssetAccountStatItem{
			Id:             a.Id,
			Name:           a.Name,
			Icon:           a.Icon,
			CurrentBalance: a.CurrentBalance,
			Income:         a.Income,
			Expense:        a.Expense,
		})
	}

	return result.TotalAssets, result.TotalIncome, result.TotalExpense, accounts, nil
}
