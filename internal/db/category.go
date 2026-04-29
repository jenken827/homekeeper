package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// CategoryCreate 创建分类
func CategoryCreate(c *native.CategoryORM) error {
	return db.Create(c).Error
}

// CategoryList 获取分类列表
func CategoryList(userId string, categoryType *native.TransactionType, page, pageSize int) ([]*native.CategoryORM, int64, error) {
	var list []*native.CategoryORM
	var total int64

	query := db.Model(&native.CategoryORM{}).Where("user_id = ? OR is_system = ?", userId, true)
	if categoryType != nil && *categoryType != native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		query = query.Where("type = ?", *categoryType)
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

// CategoryGetById 根据ID获取分类
func CategoryGetById(id uint32, userId string) (*native.CategoryORM, error) {
	var c native.CategoryORM
	if err := db.Where("id = ? AND (user_id = ? OR is_system = ?)", id, userId, true).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// CategoryUpdate 更新分类
func CategoryUpdate(c *native.CategoryORM) error {
	return db.Where("id = ?", c.Id).Updates(c).Error
}

// CategoryDelete 删除分类
func CategoryDelete(id uint32, userId string) error {
	return db.Where("id = ? AND user_id = ? AND is_system = ?", id, userId, false).Delete(&native.CategoryORM{}).Error
}

// CategoryGetByName 根据名称获取系统分类
func CategoryGetByName(name string, categoryType native.TransactionType) (*native.CategoryORM, error) {
	var c native.CategoryORM
	if err := db.Where("name = ? AND type = ? AND is_system = ?", name, categoryType, true).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
