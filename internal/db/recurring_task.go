package db

import (
	"time"

	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// RecurringTaskCreate 创建周期性任务
func RecurringTaskCreate(r *native.RecurringTaskORM) error {
	return db.Create(r).Error
}

// RecurringTaskList 获取周期性任务列表
func RecurringTaskList(userId string, page, pageSize int) ([]*native.RecurringTaskORM, int64, error) {
	var list []*native.RecurringTaskORM
	var total int64

	query := db.Model(&native.RecurringTaskORM{}).Where("user_id = ?", userId)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// RecurringTaskGetById 根据ID获取任务
func RecurringTaskGetById(id uint32, userId string) (*native.RecurringTaskORM, error) {
	var r native.RecurringTaskORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

// RecurringTaskUpdate 更新任务
func RecurringTaskUpdate(r *native.RecurringTaskORM) error {
	return db.Where("id = ?", r.Id).Updates(r).Error
}

// RecurringTaskDelete 删除任务
func RecurringTaskDelete(id uint32, userId string) error {
	return db.Where("id = ? AND user_id = ?", id, userId).Delete(&native.RecurringTaskORM{}).Error
}

// RecurringTaskToggle 启用/禁用任务
func RecurringTaskToggle(id uint32, userId string, enabled bool) error {
	return db.Model(&native.RecurringTaskORM{}).Where("id = ? AND user_id = ?", id, userId).Update("enabled", enabled).Error
}

// GetEnabledRecurringTasks 获取所有启用的任务
func GetEnabledRecurringTasks() ([]*native.RecurringTaskORM, error) {
	var list []*native.RecurringTaskORM
	if err := db.Where("enabled = ?", true).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// UpdateTaskRunTime 更新任务执行时间
func UpdateTaskRunTime(id uint32, lastRun, nextRun time.Time) error {
	return db.Model(&native.RecurringTaskORM{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_run_at": lastRun,
		"next_run_at": nextRun,
	}).Error
}
