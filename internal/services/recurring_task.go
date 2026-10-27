package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// parseCronTime 从 cron 表达式中解析时间部分，格式: <cron>@HH:MM
// 无 @ 则默认 12:00
func parseCronTime(expr string) (cronPart string, hour, minute int) {
	hour = 12
	minute = 0
	parts := strings.SplitN(expr, "@", 2)
	cronPart = parts[0]
	if len(parts) == 2 {
		timeParts := strings.SplitN(parts[1], ":", 2)
		if h, err := strconv.Atoi(timeParts[0]); err == nil && h >= 0 && h <= 23 {
			hour = h
		}
		if len(timeParts) == 2 {
			if m, err := strconv.Atoi(timeParts[1]); err == nil && m >= 0 && m <= 59 {
				minute = m
			}
		}
	}
	return
}

// calcNextRun 根据 cron 表达式计算下次执行时间
// 支持格式: daily, daily@HH:MM, weekly:N, weekly:N@HH:MM, monthly:N, monthly:N@HH:MM
func calcNextRun(expr string) time.Time {
	cronPart, hour, minute := parseCronTime(expr)
	now := time.Now()

	switch {
	case cronPart == "daily":
		// 今天的时间还没过，就今天；否则明天
		target := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if target.After(now) {
			return target
		}
		next := now.AddDate(0, 0, 1)
		return time.Date(next.Year(), next.Month(), next.Day(), hour, minute, 0, 0, next.Location())

	case cronPart == "weekly" || strings.HasPrefix(cronPart, "weekly:"):
		weekday := time.Monday
		if strings.HasPrefix(cronPart, "weekly:") {
			if n, err := strconv.Atoi(cronPart[7:]); err == nil && n >= 1 && n <= 7 {
				weekday = time.Weekday(n)
			}
		}
		// 检查本周是否还有机会
		daysUntil := int(weekday - now.Weekday())
		if daysUntil < 0 {
			daysUntil += 7
		}
		if daysUntil == 0 {
			// 今天就是目标星期
			target := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
			if target.After(now) {
				return target
			}
			daysUntil = 7
		}
		next := now.AddDate(0, 0, daysUntil)
		return time.Date(next.Year(), next.Month(), next.Day(), hour, minute, 0, 0, next.Location())

	case cronPart == "monthly" || strings.HasPrefix(cronPart, "monthly:"):
		day := 1
		if strings.HasPrefix(cronPart, "monthly:") {
			if n, err := strconv.Atoi(cronPart[8:]); err == nil && n >= 1 && n <= 31 {
				day = n
			}
		}
		// 检查本月是否还有机会
		t := time.Date(now.Year(), now.Month(), day, hour, minute, 0, 0, now.Location())
		if t.Month() != now.Month() {
			// 该月没有这一天，取月末
			t = time.Date(now.Year(), now.Month()+1, 0, hour, minute, 0, 0, now.Location())
		}
		if t.After(now) {
			return t
		}
		// 下个月
		next := now.AddDate(0, 1, 0)
		t = time.Date(next.Year(), next.Month(), day, hour, minute, 0, 0, next.Location())
		if t.Month() != next.Month() {
			t = time.Date(next.Year(), next.Month()+1, 0, hour, minute, 0, 0, next.Location())
		}
		return t

	default:
		target := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if target.After(now) {
			return target
		}
		next := now.AddDate(0, 0, 1)
		return time.Date(next.Year(), next.Month(), next.Day(), hour, minute, 0, 0, next.Location())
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

	nextRun := calcNextRun(cronExpr)

	orm := &entity.RecurringTaskORM{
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

	if err := db.RecurringTaskCreate(orm, req.TagIds); err != nil {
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
		// 填充标签ID
		tagIds, _ := db.GetRecurringTaskTagIds(*item.Id)
		pb.TagIds = tagIds
		result[i] = pb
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

	orm := &entity.RecurringTaskORM{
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
		nextRun := calcNextRun(*req.CronExpr)
		orm.NextRunAt = &nextRun
	}
	if req.Enabled != nil {
		orm.Enabled = req.Enabled
	}

	if err := db.RecurringTaskUpdate(orm, req.TagIds); err != nil {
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

// RunRecurringTaskNow 立即执行一次周期性任务（事务内）
func RunRecurringTaskNow(ctx context.Context, userId string, taskId uint32) *models.Err {
	task, err := db.RecurringTaskGetById(taskId, userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("recurring task not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 事务：创建交易记录 + 更新执行时间
	err2 := db.GetDB().Transaction(func(tx *gorm.DB) error {
		recordDate := time.Now()
		transaction := &entity.TransactionORM{
			Amount:         task.Amount,
			Type:           task.Type,
			CategoryId:     task.CategoryId,
			AssetAccountId: task.AssetAccountId,
			UserId:         task.UserId,
			RecordDate:     &recordDate,
			Note:           func() *string { s := "【自动】" + *task.Name; return &s }(),
		}

		// 获取任务的标签ID
		tagIds, _ := db.GetRecurringTaskTagIds(taskId)

		if err := db.TransactionCreateTx(tx, transaction, tagIds); err != nil {
			return err
		}

		// 更新下次执行时间
		nextRun := calcNextRun(*task.CronExpr)
		if err := db.UpdateTaskRunTimeTx(tx, taskId, time.Now(), nextRun); err != nil {
			return err
		}

		return nil
	})
	if err2 != nil {
		return &models.Err{E: err2, C: native.RespCode_DB_ERROR}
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
