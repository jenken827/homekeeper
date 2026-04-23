package services

import (
	"context"
	"errors"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

// 简化的 cron 解析：只支持 daily, weekly, monthly
func parseCronExpr(expr string) (time.Duration, error) {
	switch expr {
	case "daily":
		return 24 * time.Hour, nil
	case "weekly":
		return 7 * 24 * time.Hour, nil
	case "monthly":
		return 30 * 24 * time.Hour, nil // 近似值
	default:
		return 24 * time.Hour, nil // 默认每天
	}
}

func RecurringTaskCreate(ctx context.Context, userId string, req *native.RecurringTaskCreateReq) (uint32, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return 0, &models.Err{E: errors.New("name is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Amount == nil || req.GetAmount() <= 0 {
		return 0, &models.Err{E: errors.New("amount is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		return 0, &models.Err{E: errors.New("type is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.CategoryId == nil || *req.CategoryId == 0 {
		return 0, &models.Err{E: errors.New("category_id is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.AssetAccountId == nil || *req.AssetAccountId == 0 {
		return 0, &models.Err{E: errors.New("asset_account_id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	// 验证分类和账户
	_, err := db.CategoryGetById(req.GetCategoryId(), userId)
	if err != nil {
		return 0, &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
	}
	_, err = db.AssetAccountGetById(req.GetAssetAccountId(), userId)
	if err != nil {
		return 0, &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
	}

	cronExpr := req.GetCronExpr()
	if cronExpr == "" {
		cronExpr = "daily"
	}

	duration, _ := parseCronExpr(cronExpr)
	nextRun := time.Now().Add(duration)

	orm := &native.RecurringTaskORM{
		Name:           req.Name,
		Amount:         req.Amount,
		Type:           (*int32)(req.Type),
		CategoryId:     req.CategoryId,
		AssetAccountId: req.AssetAccountId,
		UserId:         &userId,
		Note:           req.Note,
		CronExpr:       &cronExpr,
		Enabled:        func() *bool { b := true; return &b }(),
		NextRunAt:      &nextRun,
	}

	if err := db.RecurringTaskCreate(orm); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}

func RecurringTaskList(ctx context.Context, userId string, req *native.RecurringTaskListReq) ([]*native.RecurringTask, int64, *models.Err) {
	page := 1
	pageSize := 100
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	list, total, err := db.RecurringTaskList(userId, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.RecurringTask, len(list))
	for i, item := range list {
		pb, err := item.ToPB(ctx)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = &pb
	}
	return result, total, nil
}

func RecurringTaskUpdate(ctx context.Context, userId string, req *native.RecurringTaskUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.RecurringTaskGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("recurring task not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	orm := &native.RecurringTaskORM{
		Id: existing.Id,
	}
	if req.Name != nil {
		orm.Name = req.Name
	}
	if req.Amount != nil {
		orm.Amount = req.Amount
	}
	if req.Type != nil {
		orm.Type = (*int32)(req.Type)
	}
	if req.CategoryId != nil {
		orm.CategoryId = req.CategoryId
	}
	if req.AssetAccountId != nil {
		orm.AssetAccountId = req.AssetAccountId
	}
	if req.Note != nil {
		orm.Note = req.Note
	}
	if req.CronExpr != nil && *req.CronExpr != "" {
		orm.CronExpr = req.CronExpr
		// 更新下次执行时间
		duration, _ := parseCronExpr(*req.CronExpr)
		nextRun := time.Now().Add(duration)
		if existing.NextRunAt == nil || existing.NextRunAt.Before(time.Now()) {
			orm.NextRunAt = &nextRun
		}
	}
	if req.Enabled != nil {
		orm.Enabled = req.Enabled
	}

	if err := db.RecurringTaskUpdate(orm); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func RecurringTaskDelete(ctx context.Context, userId string, req *native.RecurringTaskDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	if err := db.RecurringTaskDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func RecurringTaskToggle(ctx context.Context, userId string, req *native.RecurringTaskToggleReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	_, err := db.RecurringTaskGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("recurring task not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	if err := db.RecurringTaskToggle(req.GetId(), userId, req.GetEnabled()); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// RunRecurringTaskNow 立即执行一次周期性任务
func RunRecurringTaskNow(ctx context.Context, userId string, taskId uint32) *models.Err {
	task, err := db.RecurringTaskGetById(taskId, userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("recurring task not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 创建交易记录
	recordDate := time.Now()
	transaction := &native.TransactionORM{
		Amount:         task.Amount,
		Type:           task.Type,
		CategoryId:     task.CategoryId,
		AssetAccountId: task.AssetAccountId,
		UserId:         task.UserId,
		RecordDate:     &recordDate,
		Note:           func() *string { s := "【自动】" + *task.Name; return &s }(),
	}

	if err := db.TransactionCreate(transaction, nil); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 更新下次执行时间
	duration, _ := parseCronExpr(*task.CronExpr)
	nextRun := time.Now().Add(duration)
	if err := db.UpdateTaskRunTime(taskId, time.Now(), nextRun); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	return nil
}

// AutoRunRecurringTasks 自动执行到期的周期性任务（由定时调度调用）
func AutoRunRecurringTasks(ctx context.Context) {
	tasks, err := db.GetEnabledRecurringTasks()
	if err != nil {
		return
	}

	now := time.Now()
	for _, task := range tasks {
		if task.NextRunAt != nil && task.NextRunAt.Before(now) {
			RunRecurringTaskNow(ctx, *task.UserId, *task.Id)
		}
	}
}
