package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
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

// CategoryDelete 删除分类：把引用它的流水/周期性任务置为未分类，再软删分类本体
//
// transactions.category_id 与 recurring_tasks.category_id 都是无外键的裸列，软删分类
// 不会自动断开引用；不置空就会出现「流水显示未分类、但分类统计里仍有这个已删分类」
// 的不一致，周期性任务自动记账时还会把已删分类重新带回流水。
//
// 先确认这条分类可删（属于本人且非系统分类），再清引用：删除 0 行时直接返回，
// 不会留下「分类还在、引用却被清空」的中间状态。
func CategoryDelete(id uint32, userId string) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ? AND user_id = ? AND is_system = ?", id, userId, false).Delete(&native.CategoryORM{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Model(&native.TransactionORM{}).
			Where("category_id = ? AND user_id = ?", id, userId).
			Update("category_id", gorm.Expr("NULL")).Error; err != nil {
			return err
		}
		return tx.Model(&native.RecurringTaskORM{}).
			Where("category_id = ? AND user_id = ?", id, userId).
			Update("category_id", gorm.Expr("NULL")).Error
	}); err != nil {
		return err
	}
	// 分类统计受删除影响，立即失效该用户的统计缓存（否则 5 分钟 TTL 内仍可能显示旧数据）
	ClearUserStatsCache(userId)
	return nil
}

// CategoryGetByName 根据名称获取系统分类
func CategoryGetByName(name string, categoryType native.TransactionType) (*native.CategoryORM, error) {
	var c native.CategoryORM
	if err := db.Where("name = ? AND type = ? AND is_system = ?", name, categoryType, true).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
