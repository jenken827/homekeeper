package db

import (
	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
)

// CategoryCreate 创建分类
func CategoryCreate(c *entity.CategoryORM) error {
	return db.Create(c).Error
}

// CategoryList 获取某用户的分类列表
func CategoryList(userId string, page, pageSize int) ([]*entity.CategoryORM, int64, error) {
	var list []*entity.CategoryORM
	var total int64

	query := db.Model(&entity.CategoryORM{}).Where("user_id = ?", userId)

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

// CategoryGetById 根据 ID 获取当前用户的分类
func CategoryGetById(id uint32, userId string) (*entity.CategoryORM, error) {
	var c entity.CategoryORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// CategoryUpdate 更新分类
func CategoryUpdate(c *entity.CategoryORM) error {
	return db.Where("id = ?", c.Id).Updates(c).Error
}

// CategoryDelete 删除分类（硬删除）：先把引用它的流水/周期性任务置为未分类，再删除分类本体
//
// transactions.category_id 与 recurring_tasks.category_id 都是无外键的裸列，
// 不置空就会出现「流水显示未分类、但分类统计里仍有这个分类」的不一致，
// 周期性任务自动记账时还会把已删分类重新带回流水。
//
// 先确认这条分类属于本人（删除 0 行即返回 ErrRecordNotFound），再清引用，
// 不会留下「分类还在、引用却被清空」的中间状态。
func CategoryDelete(id uint32, userId string) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.CategoryORM{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Model(&entity.TransactionORM{}).
			Where("category_id = ? AND user_id = ?", id, userId).
			Update("category_id", gorm.Expr("NULL")).Error; err != nil {
			return err
		}
		return tx.Model(&entity.RecurringTaskORM{}).
			Where("category_id = ? AND user_id = ?", id, userId).
			Update("category_id", gorm.Expr("NULL")).Error
	}); err != nil {
		return err
	}
	// 分类统计受删除影响，立即失效该用户的统计缓存（否则 TTL 内仍可能显示旧数据）
	ClearUserStatsCache(userId)
	return nil
}

// CategoryGetByName 按名称获取当前用户的分类
//
// 借贷模块创建「出借」/「借入」交易时用它查找分类。
func CategoryGetByName(userId, name string) (*entity.CategoryORM, error) {
	var c entity.CategoryORM
	if err := db.Where("user_id = ? AND name = ?", userId, name).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
