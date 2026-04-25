package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// AssetAccountCreate 创建资产账户
func AssetAccountCreate(a *native.AssetAccountORM) error {
	return db.Create(a).Error
}

// AssetAccountList 获取资产账户列表
func AssetAccountList(userId string, page, pageSize int) ([]*native.AssetAccountORM, int64, error) {
	var list []*native.AssetAccountORM
	var total int64

	query := db.Model(&native.AssetAccountORM{}).Where("user_id = ?", userId)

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
func AssetAccountGetById(id uint32, userId string) (*native.AssetAccountORM, error) {
	var a native.AssetAccountORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// AssetAccountUpdate 更新资产账户
func AssetAccountUpdate(a *native.AssetAccountORM) error {
	return db.Where("id = ?", a.Id).Updates(a).Error
}

// AssetAccountDelete 删除资产账户
func AssetAccountDelete(id uint32, userId string) error {
	return db.Where("id = ? AND user_id = ?", id, userId).Delete(&native.AssetAccountORM{}).Error
}

// AssetAccountSummary 资产账户汇总统计（含每个账户的收支明细）
func AssetAccountSummary(userId string) (totalAssets, totalIncome, totalExpense int64, accounts []*native.AssetAccountStatItem, err error) {
	var result struct {
		TotalAssets  int64
		TotalIncome  int64
		TotalExpense int64
	}

	// 总资产 = 所有账户初始余额 + 收入 - 支出
	err = db.Raw(`
		SELECT 
			COALESCE(SUM(a.initial_balance), 0) + 
			COALESCE(SUM(CASE WHEN t.type = 2 THEN t.amount ELSE 0 END), 0) -
			COALESCE(SUM(CASE WHEN t.type = 1 THEN t.amount ELSE 0 END), 0) as total_assets,
			COALESCE(SUM(CASE WHEN t.type = 2 THEN t.amount ELSE 0 END), 0) as total_income,
			COALESCE(SUM(CASE WHEN t.type = 1 THEN t.amount ELSE 0 END), 0) as total_expense
		FROM asset_accounts a
		LEFT JOIN transactions t ON t.asset_account_id = a.id AND t.deleted_at IS NULL
		WHERE a.user_id = ? AND a.deleted_at IS NULL
	`, userId).Scan(&result).Error

	if err != nil {
		return 0, 0, 0, nil, err
	}

	// 查询每个账户的收支明细
	var accountStats []struct {
		Id             uint32
		Name           string
		Icon           string
		InitialBalance int64
		Income         int64
		Expense        int64
	}
	err = db.Raw(`
		SELECT 
			a.id,
			a.name,
			COALESCE(a.icon, '') as icon,
			COALESCE(a.initial_balance, 0) as initial_balance,
			COALESCE(SUM(CASE WHEN t.type = 2 THEN t.amount ELSE 0 END), 0) as income,
			COALESCE(SUM(CASE WHEN t.type = 1 THEN t.amount ELSE 0 END), 0) as expense
		FROM asset_accounts a
		LEFT JOIN transactions t ON t.asset_account_id = a.id AND t.deleted_at IS NULL
		WHERE a.user_id = ? AND a.deleted_at IS NULL
		GROUP BY a.id, a.name, a.icon, a.initial_balance
		ORDER BY a.sort_order ASC, a.id ASC
	`, userId).Scan(&accountStats).Error

	if err != nil {
		return 0, 0, 0, nil, err
	}

	for _, s := range accountStats {
		currentBalance := s.InitialBalance + s.Income - s.Expense
		accounts = append(accounts, &native.AssetAccountStatItem{
			Id:             &s.Id,
			Name:           &s.Name,
			Icon:           &s.Icon,
			InitialBalance: &s.InitialBalance,
			CurrentBalance: &currentBalance,
			Income:         &s.Income,
			Expense:        &s.Expense,
		})
	}

	return result.TotalAssets, result.TotalIncome, result.TotalExpense, accounts, nil
}
