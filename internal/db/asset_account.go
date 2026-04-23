package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// AssetAccountCreate 创建资产账户
func AssetAccountCreate(a *native.AssetAccountORM) error {
	return db.Create(a).Error
}

// AssetAccountList 获取资产账户列表
func AssetAccountList(userId string, accountType *native.AssetAccountType, page, pageSize int) ([]*native.AssetAccountORM, int64, error) {
	var list []*native.AssetAccountORM
	var total int64

	query := db.Model(&native.AssetAccountORM{}).Where("user_id = ? OR is_system = ?", userId, true)
	if accountType != nil && *accountType != native.AssetAccountType_ASSET_ACCOUNT_TYPE_UNSPECIFIED {
		query = query.Where("type = ?", *accountType)
	}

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
	if err := db.Where("id = ? AND (user_id = ? OR is_system = ?)", id, userId, true).First(&a).Error; err != nil {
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
	return db.Where("id = ? AND user_id = ? AND is_system = ?", id, userId, false).Delete(&native.AssetAccountORM{}).Error
}
