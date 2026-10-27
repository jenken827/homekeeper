package db

import (
	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
)

// TagCreate 创建标签
func TagCreate(t *entity.TagORM) error {
	return db.Create(t).Error
}

// TagGetByName 根据名称获取标签
func TagGetByName(name, userId string) (*entity.TagORM, error) {
	var t entity.TagORM
	if err := db.Where("name = ? AND user_id = ?", name, userId).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TagList 获取标签列表
func TagList(userId string, keyword string, page, pageSize int) ([]*entity.TagORM, int64, error) {
	var list []*entity.TagORM
	var total int64

	query := db.Model(&entity.TagORM{}).Where("user_id = ?", userId)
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
func TagGetById(id uint32, userId string) (*entity.TagORM, error) {
	var t entity.TagORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TagDelete 删除标签：清理关联表 + 软删标签本体
//
// 流水本身不动（金额/分类/账户保持不变），只是不再带这个标签；
// recurring_task_tags 也必须一起清理，否则周期性任务到期自动记账时会把这个
// 已删除的标签重新挂回新流水（且把它的 usage_count 又加回去）。
//
// 先按 user_id 确认标签归属，再动关联表：避免调用方传错 id 时误删他人的关联数据。
func TagDelete(id uint32, userId string) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		var tag entity.TagORM
		if err := tx.Where("id = ? AND user_id = ?", id, userId).First(&tag).Error; err != nil {
			return err
		}
		if err := tx.Where("tag_id = ?", id).Delete(&TransactionTag{}).Error; err != nil {
			return err
		}
		if err := tx.Where("tag_id = ?", id).Delete(&RecurringTaskTag{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.TagORM{}).Error
	}); err != nil {
		return err
	}
	// 标签统计受删除影响，立即失效该用户的统计缓存（否则 5 分钟 TTL 内仍可能显示旧数据）
	ClearUserStatsCache(userId)
	return nil
}
