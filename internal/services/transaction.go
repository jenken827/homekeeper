package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/utils"
)

func TransactionCreate(ctx context.Context, userId string, req *native.TransactionCreateReq) (uint32, *models.Err) {
	if req.Amount == nil || req.GetAmount() <= 0 {
		return 0, &models.Err{E: errors.New("金额不能为空且必须大于 0"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		return 0, &models.Err{E: errors.New("缺少类型"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.AssetAccountId == nil || *req.AssetAccountId == 0 {
		return 0, &models.Err{E: errors.New("缺少账户"), C: native.RespCode_PARAMS_ERROR}
	}

	// 转账验证
	if req.GetType() == native.TransactionType_TRANSFER {
		if req.TransferAccountId == nil || *req.TransferAccountId == 0 {
			return 0, &models.Err{E: errors.New("转账需要填写对方账户"), C: native.RespCode_PARAMS_ERROR}
		}
		if req.GetAssetAccountId() == req.GetTransferAccountId() {
			return 0, &models.Err{E: errors.New("转出和转入不能是同一个账户"), C: native.RespCode_PARAMS_ERROR}
		}
		if e := requireAccountWrite(userId, req.GetTransferAccountId(), "对方账户"); e != nil {
			return 0, e
		}
	} else {
		// 收支类型需要分类
		if req.CategoryId == nil || *req.CategoryId == 0 {
			return 0, &models.Err{E: errors.New("缺少分类"), C: native.RespCode_PARAMS_ERROR}
		}
		// 验证分类存在
		_, err := db.CategoryGetById(req.GetCategoryId(), userId)
		if err != nil {
			return 0, &models.Err{E: errors.New("分类不存在"), C: native.RespCode_NOT_FOUND}
		}
	}

	// 验证账户存在且有写权限（群组共享账户只读成员不能记账）
	if e := requireAccountWrite(userId, req.GetAssetAccountId(), "账户"); e != nil {
		return 0, e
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

	err := db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.TransactionCreateTx(tx, orm, tagIds); err != nil {
			return err
		}
		// 往来型账户上的交易自动镜像为往来事项/结算
		return syncDealMirrorOnTransactionTx(tx, orm, "create")
	})
	if err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	// AI 一轮对话里带的小票/截图，自动挂到刚记的这笔上（普通接口调用 ctx 里没有）
	attachToTransaction(ctx, *orm.Id)
	return *orm.Id, nil
}

func TransactionUpdate(ctx context.Context, userId string, req *native.TransactionUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.TransactionGetByIdAny(req.GetId())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("流水不存在"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	// 只能改自己记的账：群组成员能看，但不替别人改
	if existing.UserId == nil || *existing.UserId != userId {
		return &models.Err{E: errors.New("只能修改自己记的流水"), C: native.RespCode_PERMISSION_DENIED}
	}

	if req.CategoryId != nil && *req.CategoryId > 0 {
		_, err := db.CategoryGetById(req.GetCategoryId(), userId)
		if err != nil {
			return &models.Err{E: errors.New("分类不存在"), C: native.RespCode_NOT_FOUND}
		}
	}
	if req.AssetAccountId != nil && *req.AssetAccountId > 0 {
		if e := requireAccountWrite(userId, req.GetAssetAccountId(), "账户"); e != nil {
			return e
		}
	}
	if req.TransferAccountId != nil && *req.TransferAccountId > 0 {
		if e := requireAccountWrite(userId, req.GetTransferAccountId(), "对方账户"); e != nil {
			return e
		}
	}
	// 没改账户时也要确认原账户还能写（成员被降成只读后就别改这笔了）
	if req.AssetAccountId == nil && existing.AssetAccountId != nil {
		if e := requireAccountWrite(userId, *existing.AssetAccountId, "账户"); e != nil {
			return e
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
			return &models.Err{E: errors.New("转账需要填写对方账户"), C: native.RespCode_PARAMS_ERROR}
		}
		if assetAccountId == transferAccountId {
			return &models.Err{E: errors.New("转出和转入不能是同一个账户"), C: native.RespCode_PARAMS_ERROR}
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
		return &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.TransactionGetByIdAny(req.GetId())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("流水不存在"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if existing.UserId == nil || *existing.UserId != userId {
		return &models.Err{E: errors.New("只能删除自己记的流水"), C: native.RespCode_PERMISSION_DENIED}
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
		return nil, &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}

	orm, err := db.TransactionGetByIdAny(req.GetId())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("流水不存在"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if e := requireTransactionRead(userId, orm); e != nil {
		return nil, e
	}

	lookups := loadTxLookups([]*entity.TransactionORM{orm})
	item, err := buildTransactionItem(ctx, orm, lookups)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
	}
	return item, nil
}

// requireAccountWrite 校验账户可写（私有本人或群组写权限）
func requireAccountWrite(userId string, accountId uint32, label string) *models.Err {
	_, _, canWrite, _, e := assetAccountAccess(userId, accountId)
	if e != nil {
		if e.C == native.RespCode_NOT_FOUND {
			return &models.Err{E: fmt.Errorf("%s不存在", label), C: native.RespCode_NOT_FOUND}
		}
		return e
	}
	if !canWrite {
		return &models.Err{E: fmt.Errorf("%s对你是只读共享，不能记账", label), C: native.RespCode_PERMISSION_DENIED}
	}
	return nil
}

// requireTransactionRead 记账人本人或能读其账户的群组成员可以看流水详情
func requireTransactionRead(userId string, t *entity.TransactionORM) *models.Err {
	if t.UserId != nil && *t.UserId == userId {
		return nil
	}
	for _, id := range transactionAccountIdsOf(t) {
		if _, _, _, _, e := assetAccountAccess(userId, id); e == nil {
			return nil
		}
	}
	return &models.Err{E: errors.New("没有权限查看这笔流水"), C: native.RespCode_PERMISSION_DENIED}
}

// transactionAccountIdsOf 流水涉及的资金账户
func transactionAccountIdsOf(t *entity.TransactionORM) []uint32 {
	ids := make([]uint32, 0, 2)
	if t.AssetAccountId != nil && *t.AssetAccountId > 0 {
		ids = append(ids, *t.AssetAccountId)
	}
	if t.TransferAccountId != nil && *t.TransferAccountId > 0 && *t.TransferAccountId != *t.AssetAccountId {
		ids = append(ids, *t.TransferAccountId)
	}
	return ids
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

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return nil, 0, e
	}
	list, total, err := db.TransactionListScoped(scope, startDate, endDate, req.Type, req.CategoryId, req.AssetAccountId, req.TagIds, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	lookups := loadTxLookups(list)
	result := make([]*native.TransactionItem, len(list))
	for i, item := range list {
		itemPb, err := buildTransactionItem(ctx, item, lookups)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = itemPb
	}
	return result, total, nil
}

func TransactionSummary(ctx context.Context, userId string, req *native.TransactionSummaryReq) (*native.TransactionSummaryRespData, *models.Err) {
	if req.Year == nil {
		return nil, &models.Err{E: errors.New("缺少年份"), C: native.RespCode_PARAMS_ERROR}
	}

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	income, expense, err := db.TransactionSummaryScoped(scope, int(req.GetYear()), int(req.GetMonth()), nil, nil)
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
		return nil, &models.Err{E: errors.New("缺少年份"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		return nil, &models.Err{E: errors.New("缺少类型"), C: native.RespCode_PARAMS_ERROR}
	}

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	stats, err := db.TransactionCategoryStatsScoped(scope, int(req.GetYear()), int(req.GetMonth()), req.GetType(), nil, nil)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return stats, nil
}

func TransactionAssetAccountStats(ctx context.Context, userId string, req *native.TransactionAssetAccountStatsReq) ([]*native.AssetAccountStat, *models.Err) {
	if req.Year == nil {
		return nil, &models.Err{E: errors.New("缺少年份"), C: native.RespCode_PARAMS_ERROR}
	}

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	stats, err := db.TransactionAssetAccountStatsScoped(scope, int(req.GetYear()), int(req.GetMonth()), nil, nil, nil)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return stats, nil
}

func TransactionTagStats(ctx context.Context, userId string, req *native.TransactionTagStatsReq) ([]*native.TagStat, *models.Err) {
	if req.Year == nil || req.Month == nil {
		return nil, &models.Err{E: errors.New("缺少年份或月份"), C: native.RespCode_PARAMS_ERROR}
	}

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	stats, err := db.TransactionTagStatsScoped(scope, int(req.GetYear()), int(req.GetMonth()), req.Type, nil, nil)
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
			return nil, &models.Err{E: errors.New("不传起止日期时必须给年份"), C: native.RespCode_PARAMS_ERROR}
		}
	}

	year := int(req.GetYear())
	month := int(req.GetMonth())
	catStatsType := req.GetCategoryStatsType()
	if catStatsType == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		catStatsType = native.TransactionType_EXPENSE
	}

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	data, err := db.TransactionStatsBatch(scope, year, month, catStatsType, customStart, customEnd)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return data, nil
}

// txLookups 流水列表回填账户名/记账人昵称的批量查询结果（避免 N+1）
type txLookups struct {
	accounts map[uint32]*entity.AssetAccountORM
	names    map[string]string
}

// loadTxLookups 一次性取列表里涉及的账户与用户
func loadTxLookups(list []*entity.TransactionORM) *txLookups {
	lookups := &txLookups{
		accounts: make(map[uint32]*entity.AssetAccountORM, len(list)),
		names:    make(map[string]string, len(list)),
	}
	accountIds := make([]uint32, 0, len(list)*2)
	userIds := make([]string, 0, len(list))
	seenAccount := make(map[uint32]bool, len(list)*2)
	seenUser := make(map[string]bool, len(list))
	for _, t := range list {
		for _, id := range []*uint32{t.AssetAccountId, t.TransferAccountId} {
			if id != nil && *id > 0 && !seenAccount[*id] {
				seenAccount[*id] = true
				accountIds = append(accountIds, *id)
			}
		}
		if t.UserId != nil && *t.UserId != "" && !seenUser[*t.UserId] {
			seenUser[*t.UserId] = true
			userIds = append(userIds, *t.UserId)
		}
	}

	if accounts, err := db.AssetAccountsByIds(accountIds); err == nil {
		for _, a := range accounts {
			if a.Id != nil {
				lookups.accounts[*a.Id] = a
			}
		}
	}
	ids := make([]uint32, 0, len(userIds))
	for _, raw := range userIds {
		if id, err := strconv.ParseUint(raw, 10, 32); err == nil {
			ids = append(ids, uint32(id))
		}
	}
	if users, err := db.UsersByIds(ids); err == nil {
		for _, u := range users {
			name := derefStr(u.Nickname)
			if name == "" {
				name = derefStr(u.Username)
			}
			lookups.names[strconv.FormatUint(uint64(derefUint32(u.Id)), 10)] = name
		}
	}
	return lookups
}

func accountFromLookup(lookups *txLookups, id *uint32) *entity.AssetAccountORM {
	if lookups == nil || id == nil {
		return nil
	}
	return lookups.accounts[*id]
}

// buildTransactionItem 构建交易列表项（含关联信息）
func buildTransactionItem(ctx context.Context, t *entity.TransactionORM, lookups *txLookups) (*native.TransactionItem, error) {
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
	// 小票 / 支付截图：列表不展开，详情靠这个字段渲染
	if t.Id != nil {
		item.Attachments = AgentTransactionAttachments(*t.Id)
	}

	userId := ""
	if t.UserId != nil {
		userId = *t.UserId
	}
	item.OperatorUserId = t.UserId
	if lookups != nil {
		if name, ok := lookups.names[userId]; ok {
			item.OperatorName = &name
		}
	}

	// 获取分类名称和图标
	if t.CategoryId != nil && *t.CategoryId > 0 {
		cat, err := db.CategoryGetById(*t.CategoryId, userId)
		if err == nil && cat.Name != nil {
			item.CategoryName = cat.Name
			item.CategoryIcon = cat.Icon
		}
	}

	// 账户名称：共享账户可能不是当前用户创建的，按 id 取而不是按归属取
	asset := accountFromLookup(lookups, t.AssetAccountId)
	if asset == nil && t.AssetAccountId != nil && *t.AssetAccountId > 0 {
		asset, _ = db.AssetAccountGetByIdAny(*t.AssetAccountId)
	}
	if asset != nil && asset.Name != nil {
		item.AssetAccountName = asset.Name
	}
	transfer := accountFromLookup(lookups, t.TransferAccountId)
	if transfer == nil && t.TransferAccountId != nil && *t.TransferAccountId > 0 {
		transfer, _ = db.AssetAccountGetByIdAny(*t.TransferAccountId)
	}
	if transfer != nil && transfer.Name != nil {
		item.TransferAccountName = transfer.Name
	}
	if f := groupIdOfAccount(asset); f > 0 {
		item.GroupId = &f
	} else if f := groupIdOfAccount(transfer); f > 0 {
		item.GroupId = &f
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
		return nil, &models.Err{E: errors.New("开始日期必须是 YYYY-MM-DD"), C: native.RespCode_PARAMS_ERROR}
	}
	end, err := parseTrendDate(req.GetEndDate())
	if err != nil {
		return nil, &models.Err{E: errors.New("结束日期必须是 YYYY-MM-DD"), C: native.RespCode_PARAMS_ERROR}
	}
	if end.Before(start) {
		return nil, &models.Err{E: errors.New("结束日期不能早于开始日期"), C: native.RespCode_PARAMS_ERROR}
	}

	granularity := req.GetGranularity()
	if granularity == native.TrendGranularity_TREND_GRANULARITY_UNSPECIFIED {
		granularity = native.TrendGranularity_TREND_DAY
	}
	byMonth := granularity == native.TrendGranularity_TREND_MONTH

	// end 是含的日期，查询用左闭右开
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	rows, dbErr := db.TransactionTrendScoped(scope, start, end.AddDate(0, 0, 1), byMonth)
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
