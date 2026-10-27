package services

import (
	"context"
	"errors"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"jenken827.com/jenken827/money-tracker/utils"
)

func TransactionCreate(ctx context.Context, userId string, req *native.TransactionCreateReq) (uint32, *models.Err) {
	if req.Amount == nil || req.GetAmount() <= 0 {
		return 0, &models.Err{E: errors.New("amount is required and must be positive"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		return 0, &models.Err{E: errors.New("type is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.AssetAccountId == nil || *req.AssetAccountId == 0 {
		return 0, &models.Err{E: errors.New("asset_account_id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	// 转账验证
	if req.GetType() == native.TransactionType_TRANSFER {
		if req.TransferAccountId == nil || *req.TransferAccountId == 0 {
			return 0, &models.Err{E: errors.New("transfer_account_id is required for transfer"), C: native.RespCode_PARAMS_ERROR}
		}
		if req.GetAssetAccountId() == req.GetTransferAccountId() {
			return 0, &models.Err{E: errors.New("cannot transfer to same account"), C: native.RespCode_PARAMS_ERROR}
		}
		// 验证转入账户存在
		_, err := db.AssetAccountGetById(req.GetTransferAccountId(), userId)
		if err != nil {
			return 0, &models.Err{E: errors.New("transfer account not found"), C: native.RespCode_NOT_FOUND}
		}
	} else {
		// 收支类型需要分类
		if req.CategoryId == nil || *req.CategoryId == 0 {
			return 0, &models.Err{E: errors.New("category_id is required"), C: native.RespCode_PARAMS_ERROR}
		}
		// 验证分类存在
		_, err := db.CategoryGetById(req.GetCategoryId(), userId)
		if err != nil {
			return 0, &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
		}
	}

	// 验证账户存在
	_, err := db.AssetAccountGetById(req.GetAssetAccountId(), userId)
	if err != nil {
		return 0, &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
	}

	recordDate := time.Now()
	if req.RecordDate != nil && req.GetRecordDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetRecordDate()); err == nil {
			recordDate = parsed
		}
	}

	orm := &entity.TransactionORM{
		Amount:            req.Amount,
		Type:              (*int32)(req.Type),
		CategoryId:        req.CategoryId,
		AssetAccountId:    req.AssetAccountId,
		UserId:            &userId,
		RecordDate:        &recordDate,
		Note:              req.Note,
		TransferAccountId: req.TransferAccountId,
		Location:          req.Location,
	}

	var tagIds []uint32
	if req.TagIds != nil {
		tagIds = req.TagIds
	}

	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.TransactionCreateTx(tx, orm, tagIds); err != nil {
			return err
		}
		// 往来型账户上的交易自动镜像为往来事项/结算
		return syncDealMirrorOnTransactionTx(tx, orm, "create")
	})
	if err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}

func TransactionUpdate(ctx context.Context, userId string, req *native.TransactionUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.TransactionGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("transaction not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	if req.CategoryId != nil && *req.CategoryId > 0 {
		_, err := db.CategoryGetById(req.GetCategoryId(), userId)
		if err != nil {
			return &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
		}
	}
	if req.AssetAccountId != nil && *req.AssetAccountId > 0 {
		_, err := db.AssetAccountGetById(req.GetAssetAccountId(), userId)
		if err != nil {
			return &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
		}
	}
	if req.TransferAccountId != nil && *req.TransferAccountId > 0 {
		_, err := db.AssetAccountGetById(req.GetTransferAccountId(), userId)
		if err != nil {
			return &models.Err{E: errors.New("transfer account not found"), C: native.RespCode_NOT_FOUND}
		}
	}

	// 确定最终的交易类型
	txType := native.TransactionType_EXPENSE
	if existing.Type != nil {
		txType = native.TransactionType(*existing.Type)
	}
	if req.Type != nil {
		txType = req.GetType()
	}
	// 转账验证
	if txType == native.TransactionType_TRANSFER {
		transferAccountId := uint32(0)
		if existing.TransferAccountId != nil {
			transferAccountId = *existing.TransferAccountId
		}
		if req.TransferAccountId != nil {
			transferAccountId = req.GetTransferAccountId()
		}
		assetAccountId := uint32(0)
		if existing.AssetAccountId != nil {
			assetAccountId = *existing.AssetAccountId
		}
		if req.AssetAccountId != nil {
			assetAccountId = req.GetAssetAccountId()
		}
		if transferAccountId == 0 {
			return &models.Err{E: errors.New("transfer_account_id is required for transfer"), C: native.RespCode_PARAMS_ERROR}
		}
		if assetAccountId == transferAccountId {
			return &models.Err{E: errors.New("cannot transfer to same account"), C: native.RespCode_PARAMS_ERROR}
		}
	}

	orm := &entity.TransactionORM{
		Id: existing.Id,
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
	if req.TransferAccountId != nil {
		orm.TransferAccountId = req.TransferAccountId
	}
	if req.RecordDate != nil && req.GetRecordDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetRecordDate()); err == nil {
			orm.RecordDate = &parsed
		}
	}
	if req.Note != nil {
		orm.Note = req.Note
	}
	if req.Location != nil {
		orm.Location = req.Location
	}

	var tagIds []uint32
	if req.TagIds != nil {
		tagIds = req.TagIds
	}

	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.TransactionUpdateTx(tx, orm, tagIds); err != nil {
			return err
		}
		// 取更新后的最终状态，重建往来镜像（避免镜像与交易漂移）
		final, err := db.TransactionGetByIdTx(tx, req.GetId(), userId)
		if err != nil {
			return err
		}
		return syncDealMirrorOnTransactionTx(tx, final, "update")
	})
	if err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func TransactionDelete(ctx context.Context, userId string, req *native.TransactionDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.TransactionGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("transaction not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 先撤掉往来镜像（若该交易是往来账户上的消费/还款）
		if err := syncDealMirrorOnTransactionTx(tx, existing, "delete"); err != nil {
			return err
		}
		return db.TransactionDeleteTx(tx, req.GetId(), userId)
	})
	if err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func TransactionGet(ctx context.Context, userId string, req *native.TransactionGetReq) (*native.TransactionItem, *models.Err) {
	if req.Id == nil || *req.Id == 0 {
		return nil, &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	orm, err := db.TransactionGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("transaction not found"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	item, err := buildTransactionItem(ctx, orm)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
	}
	return item, nil
}

func TransactionList(ctx context.Context, userId string, req *native.TransactionListReq) ([]*native.TransactionItem, int64, *models.Err) {
	page := 1
	pageSize := 20
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var startDate, endDate *time.Time
	if req.StartDate != nil && req.GetStartDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetStartDate()); err == nil {
			startDate = &parsed
		}
	}
	if req.EndDate != nil && req.GetEndDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetEndDate()); err == nil {
			endDate = &parsed
		}
	}

	list, total, err := db.TransactionList(userId, startDate, endDate, req.Type, req.CategoryId, req.AssetAccountId, req.TagIds, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.TransactionItem, len(list))
	for i, item := range list {
		itemPb, err := buildTransactionItem(ctx, item)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = itemPb
	}
	return result, total, nil
}

func TransactionSummary(ctx context.Context, userId string, req *native.TransactionSummaryReq) (*native.TransactionSummaryRespData, *models.Err) {
	if req.Year == nil {
		return nil, &models.Err{E: errors.New("year is required"), C: native.RespCode_PARAMS_ERROR}
	}

	income, expense, err := db.TransactionSummary(userId, int(req.GetYear()), int(req.GetMonth()), nil, nil)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	return &native.TransactionSummaryRespData{
		TotalIncome:  &income,
		TotalExpense: &expense,
		Balance:      func() *int64 { b := income - expense; return &b }(),
	}, nil
}

func TransactionCategoryStats(ctx context.Context, userId string, req *native.TransactionCategoryStatsReq) ([]*native.CategoryStat, *models.Err) {
	if req.Year == nil {
		return nil, &models.Err{E: errors.New("year is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		return nil, &models.Err{E: errors.New("type is required"), C: native.RespCode_PARAMS_ERROR}
	}

	stats, err := db.TransactionCategoryStats(userId, int(req.GetYear()), int(req.GetMonth()), req.GetType(), nil, nil)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return stats, nil
}

func TransactionAssetAccountStats(ctx context.Context, userId string, req *native.TransactionAssetAccountStatsReq) ([]*native.AssetAccountStat, *models.Err) {
	if req.Year == nil {
		return nil, &models.Err{E: errors.New("year is required"), C: native.RespCode_PARAMS_ERROR}
	}

	stats, err := db.TransactionAssetAccountStats(userId, int(req.GetYear()), int(req.GetMonth()), nil, nil, nil)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return stats, nil
}

func TransactionTagStats(ctx context.Context, userId string, req *native.TransactionTagStatsReq) ([]*native.TagStat, *models.Err) {
	if req.Year == nil || req.Month == nil {
		return nil, &models.Err{E: errors.New("year and month are required"), C: native.RespCode_PARAMS_ERROR}
	}

	stats, err := db.TransactionTagStats(userId, int(req.GetYear()), int(req.GetMonth()), req.Type, nil, nil)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return stats, nil
}

func TransactionStatsBatch(ctx context.Context, userId string, req *native.TransactionStatsBatchReq) (*native.TransactionStatsBatchRespData, *models.Err) {
	var customStart, customEnd *time.Time
	if req.StartDate != nil && req.GetStartDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetStartDate()); err == nil {
			customStart = &parsed
		}
	}
	if req.EndDate != nil && req.GetEndDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetEndDate()); err == nil {
			customEnd = &parsed
		}
	}

	// 自定义区间模式不需要 year
	if customStart == nil || customEnd == nil {
		if req.Year == nil {
			return nil, &models.Err{E: errors.New("year is required when start_date/end_date not provided"), C: native.RespCode_PARAMS_ERROR}
		}
	}

	year := int(req.GetYear())
	month := int(req.GetMonth())
	catStatsType := req.GetCategoryStatsType()
	if catStatsType == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		catStatsType = native.TransactionType_EXPENSE
	}

	data, err := db.TransactionStatsBatch(userId, year, month, catStatsType, customStart, customEnd)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return data, nil
}

// buildTransactionItem 构建交易列表项（含关联信息）
func buildTransactionItem(ctx context.Context, t *entity.TransactionORM) (*native.TransactionItem, error) {
	item := &native.TransactionItem{
		Id:                t.Id,
		Amount:            t.Amount,
		Type:              (*native.TransactionType)(t.Type),
		CategoryId:        t.CategoryId,
		AssetAccountId:    t.AssetAccountId,
		RecordDate:        func() *string { s := t.RecordDate.Format("2006-01-02"); return &s }(),
		Note:              t.Note,
		TransferAccountId: t.TransferAccountId,
		Location:          t.Location,
	}
	if t.CreatedAt != nil {
		item.CreatedAt = timestamppb.New(*t.CreatedAt)
	}

	userId := ""
	if t.UserId != nil {
		userId = *t.UserId
	}

	// 获取分类名称和图标
	if t.CategoryId != nil && *t.CategoryId > 0 {
		cat, err := db.CategoryGetById(*t.CategoryId, userId)
		if err == nil && cat.Name != nil {
			item.CategoryName = cat.Name
			item.CategoryIcon = cat.Icon
		}
	}

	// 获取账户名称
	if t.AssetAccountId != nil && *t.AssetAccountId > 0 {
		acc, err := db.AssetAccountGetById(*t.AssetAccountId, userId)
		if err == nil && acc.Name != nil {
			item.AssetAccountName = acc.Name
		}
	}

	// 获取转账对方账户名称
	if t.TransferAccountId != nil && *t.TransferAccountId > 0 {
		acc, err := db.AssetAccountGetById(*t.TransferAccountId, userId)
		if err == nil && acc.Name != nil {
			item.TransferAccountName = acc.Name
		}
	}

	// 获取标签
	tagIds, err := db.GetTransactionTagIds(*t.Id)
	if err == nil && len(tagIds) > 0 {
		tags := make([]*native.Tag, 0, len(tagIds))
		for _, tagId := range tagIds {
			tag, err := db.TagGetById(tagId, userId)
			if err == nil {
				pb, _ := tag.ToPB(ctx)
				tags = append(tags, pb)
			}
		}
		item.Tags = tags
	}

	return item, nil
}

// TransactionTrend 收支趋势（折线图数据）
//
// 前端按展示规则决定粒度：月度视图/≤60 天用按天，年度/＞60 天用按月。
func TransactionTrend(ctx context.Context, userId string, req *native.TransactionTrendReq) (*native.TransactionTrendRespData, *models.Err) {
	start, err := parseTrendDate(req.GetStartDate())
	if err != nil {
		return nil, &models.Err{E: errors.New("start_date 必须是 YYYY-MM-DD"), C: native.RespCode_PARAMS_ERROR}
	}
	end, err := parseTrendDate(req.GetEndDate())
	if err != nil {
		return nil, &models.Err{E: errors.New("end_date 必须是 YYYY-MM-DD"), C: native.RespCode_PARAMS_ERROR}
	}
	if end.Before(start) {
		return nil, &models.Err{E: errors.New("end_date 不能早于 start_date"), C: native.RespCode_PARAMS_ERROR}
	}

	granularity := req.GetGranularity()
	if granularity == native.TrendGranularity_TREND_GRANULARITY_UNSPECIFIED {
		granularity = native.TrendGranularity_TREND_DAY
	}
	byMonth := granularity == native.TrendGranularity_TREND_MONTH

	// end 是含的日期，查询用左闭右开
	rows, dbErr := db.TransactionTrend(userId, start, end.AddDate(0, 0, 1), byMonth)
	if dbErr != nil {
		return nil, &models.Err{E: dbErr, C: native.RespCode_DB_ERROR}
	}

	points := make([]*native.TransactionTrendPoint, 0, len(rows))
	var totalIncome, totalExpense, maxValue int64
	for _, r := range rows {
		label := r.Label
		points = append(points, &native.TransactionTrendPoint{
			Label:   &label,
			Income:  &r.Income,
			Expense: &r.Expense,
		})
		totalIncome += r.Income
		totalExpense += r.Expense
		if r.Income > maxValue {
			maxValue = r.Income
		}
		if r.Expense > maxValue {
			maxValue = r.Expense
		}
	}

	return &native.TransactionTrendRespData{
		Points:       points,
		TotalIncome:  &totalIncome,
		TotalExpense: &totalExpense,
		Granularity:  granularity.Enum(),
		MaxValue:     &maxValue,
	}, nil
}

// parseTrendDate 解析 YYYY-MM-DD
func parseTrendDate(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", s, time.Local)
}
