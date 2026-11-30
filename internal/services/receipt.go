package services

import (
	"context"
	"errors"
	"math"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// ReceiptCreate 创建单据（可选地同时生成财务交易）。
//
// 规则：
//   - 行金额为 0 时按 qty × unit_price 计算；
//   - 整单金额为 0 时取行金额之和；
//   - 两者都给了就必须相等（小票的折扣行、抹零最容易在这里出错，宁可报错让人看）；
//   - draft=true 只落单据，不生成交易（AI 写入的默认行为）。
func ReceiptCreate(ctx context.Context, userId string, req *native.ReceiptCreateReq) (uint32, *models.Err) {
	if req.GetAmount() < 0 {
		return 0, &models.Err{E: errors.New("amount must not be negative"), C: native.RespCode_PARAMS_ERROR}
	}
	if len(req.Items) == 0 && req.GetAmount() <= 0 {
		return 0, &models.Err{E: errors.New("receipt needs amount or items"), C: native.RespCode_PARAMS_ERROR}
	}

	// 非草稿会立刻生成交易，交易必须有分类与账户——先校验，
	// 免得单据落库了、交易却失败，留下孤立单据。
	if !req.GetDraft() && req.GetAmount() > 0 {
		if req.GetCategoryId() == 0 || req.GetAssetAccountId() == 0 {
			return 0, &models.Err{
				E: errors.New("non-draft receipt requires category_id and asset_account_id"),
				C: native.RespCode_PARAMS_ERROR,
			}
		}
	}

	items := make([]*entity.LineItemORM, 0, len(req.Items))
	var itemSum int64
	for _, in := range req.Items {
		amount := in.GetAmount()
		if amount < 0 {
			return 0, &models.Err{E: errors.New("line amount must not be negative"), C: native.RespCode_PARAMS_ERROR}
		}
		// 用户常只说「一瓶酱油 12.8」：数量缺省按 1 件，别让它变成 0 元。
		qty := in.GetQty()
		if qty == 0 {
			qty = 1
		}
		if amount == 0 && in.GetUnitPrice() != 0 {
			amount = int64(math.Round(qty * float64(in.GetUnitPrice())))
		}
		itemSum += amount

		phrase := in.GetPhrase()
		unit := in.GetUnit()
		item := &entity.LineItemORM{
			UserId:    &userId,
			Phrase:    &phrase,
			Qty:       ptrFloat64(qty),
			Unit:      &unit,
			UnitPrice: ptrInt64(in.GetUnitPrice()),
			Amount:    &amount,
		}
		if in.CategoryHint != nil {
			item.CategoryHint = in.CategoryHint
		}
		if in.Note != nil {
			item.Note = in.Note
		}
		items = append(items, item)
	}

	total := req.GetAmount()
	if total == 0 {
		total = itemSum
	}
	// 只有行金额齐全时才校验合计：用户常常只报总价和物品名，不报单价。
	if len(items) > 0 && itemSum > 0 && total != itemSum {
		return 0, &models.Err{
			E: errors.New("receipt amount does not match sum of line items"),
			C: native.RespCode_PARAMS_ERROR,
		}
	}

	occurredAt := req.GetOccurredAt()
	if occurredAt == "" {
		occurredAt = time.Now().Format("2006-01-02")
	}

	source := req.GetSource()
	if source == "" {
		source = "manual"
	}

	receipt := &entity.ReceiptORM{
		Amount:     &total,
		OccurredAt: &occurredAt,
		UserId:     &userId,
		Source:     &source,
		Draft:      ptrBool(req.GetDraft()),
	}
	if req.Merchant != nil {
		receipt.Merchant = req.Merchant
	}
	if req.AssetAccountId != nil && req.GetAssetAccountId() > 0 {
		receipt.AssetAccountId = req.AssetAccountId
	}
	if req.CategoryId != nil && req.GetCategoryId() > 0 {
		receipt.CategoryId = req.CategoryId
	}
	if req.RawInput != nil {
		receipt.RawInput = req.RawInput
	}
	if req.Note != nil {
		receipt.Note = req.Note
	}

	if err := db.ReceiptCreate(receipt, items); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if receipt.Id == nil {
		return 0, &models.Err{E: errors.New("receipt id not returned"), C: native.RespCode_INTERNAL_ERROR}
	}
	receiptId := *receipt.Id

	// 草稿：到此为止，等用户在 App 里确认；非草稿：立刻生成交易并回填。
	if req.GetDraft() || total == 0 {
		return receiptId, nil
	}

	txReq := &native.TransactionCreateReq{
		Amount:         &total,
		Type:           native.TransactionType_EXPENSE.Enum(),
		CategoryId:     req.CategoryId,
		AssetAccountId: req.AssetAccountId,
		RecordDate:     &occurredAt,
	}
	if req.Note != nil {
		txReq.Note = req.Note
	}
	txId, txErr := TransactionCreate(ctx, userId, txReq)
	if txErr != nil {
		return receiptId, txErr
	}
	if err := db.ReceiptSetTransaction(receiptId, txId); err != nil {
		return receiptId, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return receiptId, nil
}

func ptrFloat64(v float64) *float64 { return &v }
func ptrInt64(v int64) *int64       { return &v }
func ptrBool(v bool) *bool          { return &v }

// ===== 列表 / 详情 / 确认 / 删除 =====

// buildReceiptItem 把实体转成列表项（补分类名与账户名）
func buildReceiptItem(ctx context.Context, userId string, r *entity.ReceiptORM, itemCount int) *native.ReceiptItem {
	item := &native.ReceiptItem{
		Id:             r.Id,
		Amount:         r.Amount,
		OccurredAt:     r.OccurredAt,
		Merchant:       r.Merchant,
		CategoryId:     r.CategoryId,
		AssetAccountId: r.AssetAccountId,
		Source:         r.Source,
		Draft:          r.Draft,
		TransactionId:  r.TransactionId,
		Note:           r.Note,
	}
	if itemCount > 0 {
		count := int32(itemCount)
		item.ItemCount = &count
	}
	if r.CreatedAt != nil {
		item.CreatedAt = timestamppb.New(*r.CreatedAt)
	}
	if r.CategoryId != nil && *r.CategoryId > 0 {
		if category, err := db.CategoryGetById(*r.CategoryId, userId); err == nil {
			item.CategoryName = category.Name
		}
	}
	if r.AssetAccountId != nil && *r.AssetAccountId > 0 {
		if account, err := db.AssetAccountGetById(*r.AssetAccountId, userId); err == nil {
			item.AssetAccountName = account.Name
		}
	}
	return item
}

// ReceiptList 分页列单据
func ReceiptList(ctx context.Context, userId string, req *native.ReceiptListReq) ([]*native.ReceiptItem, int64, *models.Err) {
	rows, total, err := db.ReceiptList(db.ReceiptListQuery{
		UserId:    userId,
		DraftOnly: req.GetDraftOnly(),
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Page:      int(req.GetPage()),
		PageSize:  int(req.GetPageSize()),
	})
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	ids := make([]uint32, 0, len(rows))
	for _, row := range rows {
		if row.Id != nil {
			ids = append(ids, *row.Id)
		}
	}
	counts, err := db.ReceiptItemCounts(ids)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	out := make([]*native.ReceiptItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, buildReceiptItem(ctx, userId, row, counts[*row.Id]))
	}
	return out, total, nil
}

// ReceiptGet 单据详情（含行项目）
func ReceiptGet(ctx context.Context, userId string, req *native.ReceiptGetReq) (*native.ReceiptGetRespData, *models.Err) {
	if req.GetId() == 0 {
		return nil, &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}
	receipt, items, err := db.ReceiptGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("receipt not found"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	views := make([]*native.ReceiptLineItemView, 0, len(items))
	for _, item := range items {
		views = append(views, &native.ReceiptLineItemView{
			Id:           item.Id,
			Phrase:       item.Phrase,
			Qty:          item.Qty,
			Unit:         item.Unit,
			UnitPrice:    item.UnitPrice,
			Amount:       item.Amount,
			CategoryHint: item.CategoryHint,
		})
	}
	return &native.ReceiptGetRespData{
		Receipt: buildReceiptItem(ctx, userId, receipt, len(items)),
		Items:   views,
	}, nil
}

// ReceiptConfirm 把草稿单据确认成一笔交易（幂等）。
//
// 草稿阶段 AI 往往只知道金额和明细，分类/账户可能缺，所以这里允许用请求里的值覆盖。
func ReceiptConfirm(ctx context.Context, userId string, req *native.ReceiptConfirmReq) (*native.ReceiptConfirmRespData, *models.Err) {
	if req.GetId() == 0 {
		return nil, &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}
	receipt, _, err := db.ReceiptGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("receipt not found"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 已入账：直接返回原交易（重复确认不该产生第二笔）
	if receipt.TransactionId != nil && *receipt.TransactionId > 0 {
		return &native.ReceiptConfirmRespData{
			ReceiptId:     receipt.Id,
			TransactionId: receipt.TransactionId,
		}, nil
	}

	amount := receiptAmount(receipt)
	if amount <= 0 {
		return nil, &models.Err{E: errors.New("receipt amount is zero"), C: native.RespCode_PARAMS_ERROR}
	}

	categoryId := req.GetCategoryId()
	if categoryId == 0 && receipt.CategoryId != nil {
		categoryId = *receipt.CategoryId
	}
	accountId := req.GetAssetAccountId()
	if accountId == 0 && receipt.AssetAccountId != nil {
		accountId = *receipt.AssetAccountId
	}
	if categoryId == 0 || accountId == 0 {
		return nil, &models.Err{
			E: errors.New("confirm requires category_id and asset_account_id"),
			C: native.RespCode_PARAMS_ERROR,
		}
	}

	occurredAt := req.GetOccurredAt()
	if occurredAt == "" {
		occurredAt = receiptOccurredAt(receipt)
	}
	if occurredAt == "" {
		occurredAt = time.Now().Format("2006-01-02")
	}

	txReq := &native.TransactionCreateReq{
		Amount:         &amount,
		Type:           native.TransactionType_EXPENSE.Enum(),
		CategoryId:     &categoryId,
		AssetAccountId: &accountId,
		RecordDate:     &occurredAt,
	}
	if req.Note != nil {
		txReq.Note = req.Note
	} else if receipt.Note != nil {
		txReq.Note = receipt.Note
	}

	txId, txErr := TransactionCreate(ctx, userId, txReq)
	if txErr != nil {
		return nil, txErr
	}
	if err := db.ReceiptSetTransaction(req.GetId(), txId); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	_ = db.ReceiptSetDraft(req.GetId(), false)

	return &native.ReceiptConfirmRespData{
		ReceiptId:     req.Id,
		TransactionId: &txId,
	}, nil
}

// ReceiptDelete 删除草稿单据；已入账的必须先删交易，避免账实不符
func ReceiptDelete(ctx context.Context, userId string, req *native.ReceiptDeleteReq) *models.Err {
	if req.GetId() == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}
	receipt, _, err := db.ReceiptGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("receipt not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if receipt.TransactionId != nil && *receipt.TransactionId > 0 {
		return &models.Err{
			E: errors.New("receipt already booked; delete the transaction first"),
			C: native.RespCode_PARAMS_ERROR,
		}
	}
	if err := db.ReceiptDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// ORM 字段是 optional 生成的指针，这里集中做 nil 安全取值。
func receiptAmount(r *entity.ReceiptORM) int64 {
	if r == nil || r.Amount == nil {
		return 0
	}
	return *r.Amount
}

func receiptOccurredAt(r *entity.ReceiptORM) string {
	if r == nil || r.OccurredAt == nil {
		return ""
	}
	return *r.OccurredAt
}
