package services

import (
	"context"
	"errors"
	"math"
	"time"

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
