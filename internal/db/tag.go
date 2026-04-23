package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

// TagCreate 创建标签
func TagCreate(t *native.TagORM) error {
	return db.Create(t).Error
}

// TagGetByName 根据名称获取标签
func TagGetByName(name, userId string) (*native.TagORM, error) {
	var t native.TagORM
	if err := db.Where("name = ? AND user_id = ?", name, userId).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TagList 获取标签列表
func TagList(userId string, keyword string, page, pageSize int) ([]*native.TagORM, int64, error) {
	var list []*native.TagORM
	var total int64

	query := db.Model(&native.TagORM{}).Where("user_id = ?", userId)
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 && pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Offset(offset).Limit(pageSize)
	}

	if err := query.Order("usage_count DESC, id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// TagGetById 根据ID获取标签
func TagGetById(id uint32, userId string) (*native.TagORM, error) {
	var t native.TagORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TagDelete 删除标签
func TagDelete(id uint32, userId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tag_id = ?", id).Delete(&TransactionTag{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&native.TagORM{}).Error
	})
}

// TagIncrementUsage 增加标签使用次数
func TagIncrementUsage(tagIds []uint32) error {
	if len(tagIds) == 0 {
		return nil
	}
	return db.Model(&native.TagORM{}).Where("id IN ?", tagIds).UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error
}

// TagDecrementUsage 减少标签使用次数
func TagDecrementUsage(tagIds []uint32) error {
	if len(tagIds) == 0 {
		return nil
	}
	return db.Model(&native.TagORM{}).Where("id IN ?", tagIds).UpdateColumn("usage_count", gorm.Expr("CASE WHEN usage_count > 0 THEN usage_count - 1 ELSE 0 END")).Error
}
