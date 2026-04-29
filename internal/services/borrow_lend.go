package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"jenken827.com/jenken827/money-tracker/utils"
	"gorm.io/gorm"
)

// BorrowLendCreate 创建借贷记录，同时创建对应交易记录
func BorrowLendCreate(ctx context.Context, userId string, req *native.BorrowLendCreateReq) (uint32, *models.Err) {
	if req.Amount == nil || req.GetAmount() <= 0 {
		return 0, &models.Err{E: errors.New("amount is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.BorrowLendType_BORROW_LEND_TYPE_UNSPECIFIED {
		return 0, &models.Err{E: errors.New("type is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Counterparty == nil || req.GetCounterparty() == "" {
		return 0, &models.Err{E: errors.New("counterparty is required"), C: native.RespCode_PARAMS_ERROR}
	}

	// 验证资产账户
	if req.AssetAccountId != nil && *req.AssetAccountId > 0 {
		_, err := db.AssetAccountGetById(req.GetAssetAccountId(), userId)
		if err != nil {
			return 0, &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
		}
	}

	var recordDate time.Time
	if req.GetRecordDate() != "" {
		if parsed, err := utils.ParseFlexibleDate(req.GetRecordDate()); err == nil {
			recordDate = parsed
		}
	}
	if recordDate.IsZero() {
		recordDate = time.Now()
	}

	isReturned := false
	orm := &native.BorrowLendORM{
		Type:           (*int32)(req.Type),
		Amount:         req.Amount,
		Counterparty:   req.Counterparty,
		AssetAccountId: req.AssetAccountId,
		UserId:         &userId,
		Note:           req.Note,
		IsReturned:     &isReturned,
		RecordDate:     &recordDate,
	}

	if err := db.BorrowLendCreate(orm); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 创建关联的交易记录
	transactionId, err := createBorrowLendTransaction(userId, orm, recordDate)
	if err != nil {
		// 交易创建失败不影响借贷记录，仅记录日志
		fmt.Printf("Warning: failed to create transaction for borrow/lend record %d: %v\n", *orm.Id, err)
	} else if transactionId > 0 {
		_ = db.BorrowLendSetTransactionId(*orm.Id, transactionId)
	}

	return *orm.Id, nil
}

// createBorrowLendTransaction 为借贷记录创建对应的交易记录
func createBorrowLendTransaction(userId string, orm *native.BorrowLendORM, recordDate time.Time) (uint32, error) {
	// 确定交易类型和分类
	var txType native.TransactionType
	var categoryName string

	switch *orm.Type {
	case int32(native.BorrowLendType_LEND):
		txType = native.TransactionType_EXPENSE // 出借 = 支出（钱出去了）
		categoryName = "出借"
	case int32(native.BorrowLendType_BORROW):
		txType = native.TransactionType_INCOME // 借入 = 收入（钱进来了）
		categoryName = "借入"
	default:
		return 0, nil
	}

	// 查找对应系统分类
	category, err := db.CategoryGetByName(categoryName, txType)
	if err != nil {
		return 0, fmt.Errorf("category '%s' not found: %w", categoryName, err)
	}

	var categoryId uint32
	if category.Id != nil {
		categoryId = *category.Id
	}

	// 构建备注
	var note *string
	if orm.Counterparty != nil && *orm.Counterparty != "" {
		label := "出借"
		if *orm.Type == int32(native.BorrowLendType_BORROW) {
			label = "借入"
		}
		noteStr := fmt.Sprintf("【%s】%s", label, *orm.Counterparty)
		note = &noteStr
	}

	txOrm := &native.TransactionORM{
		Type:           int32Ptr(int32(txType)),
		Amount:         orm.Amount,
		CategoryId:     &categoryId,
		AssetAccountId: orm.AssetAccountId,
		UserId:         &userId,
		Note:           note,
		RecordDate:     &recordDate,
	}

	if err := db.TransactionCreate(txOrm, nil); err != nil {
		return 0, err
	}

	if txOrm.Id != nil {
		return *txOrm.Id, nil
	}
	return 0, nil
}

// BorrowLendList 获取借贷记录列表
func BorrowLendList(ctx context.Context, userId string, req *native.BorrowLendListReq) ([]*native.BorrowLendItem, int64, *models.Err) {
	page := 1
	pageSize := 50
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	var borrowLendType *native.BorrowLendType
	if req.Type != nil && *req.Type != native.BorrowLendType_BORROW_LEND_TYPE_UNSPECIFIED {
		borrowLendType = req.Type
	}

	var isReturned *bool
	if req.IsReturned != nil {
		isReturned = req.IsReturned
	}

	list, total, err := db.BorrowLendList(userId, borrowLendType, isReturned, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.BorrowLendItem, len(list))
	for i, item := range list {
		result[i] = buildBorrowLendItem(item)
	}

	return result, total, nil
}

// BorrowLendListWithData 获取借贷记录列表含汇总
func BorrowLendListWithData(ctx context.Context, userId string, req *native.BorrowLendListReq) (*native.BorrowLendListRespData, *models.Err) {
	page := 1
	pageSize := 50
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	var borrowLendType *native.BorrowLendType
	if req.Type != nil && *req.Type != native.BorrowLendType_BORROW_LEND_TYPE_UNSPECIFIED {
		borrowLendType = req.Type
	}

	var isReturned *bool
	if req.IsReturned != nil {
		isReturned = req.IsReturned
	}

	list, total, err := db.BorrowLendList(userId, borrowLendType, isReturned, page, pageSize)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	lendOut, borrowed, _ := db.BorrowLendSummary(userId)
	total32 := int32(total)

	result := make([]*native.BorrowLendItem, len(list))
	for i, item := range list {
		result[i] = buildBorrowLendItem(item)
	}

	return &native.BorrowLendListRespData{
		List:          result,
		Total:         &total32,
		TotalLendOut:  &lendOut,
		TotalBorrowed: &borrowed,
	}, nil
}

// BorrowLendUpdate 更新借贷记录
func BorrowLendUpdate(ctx context.Context, userId string, req *native.BorrowLendUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.BorrowLendGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("borrow/lend record not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	orm := &native.BorrowLendORM{
		Id:     existing.Id,
		UserId: existing.UserId,
	}
	if req.Type != nil {
		orm.Type = (*int32)(req.Type)
	}
	if req.Amount != nil {
		orm.Amount = req.Amount
	}
	if req.Counterparty != nil {
		orm.Counterparty = req.Counterparty
	}
	if req.AssetAccountId != nil {
		orm.AssetAccountId = req.AssetAccountId
	}
	if req.Note != nil {
		orm.Note = req.Note
	}
	if req.RecordDate != nil && *req.RecordDate != "" {
		if parsed, err := utils.ParseFlexibleDate(*req.RecordDate); err == nil {
			orm.RecordDate = &parsed
		}
	}

	if err := db.BorrowLendUpdate(orm); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 如果金额或类型变更，同步更新关联交易
	needUpdateTx := false
	if req.Amount != nil && (existing.Amount == nil || *existing.Amount != *req.Amount) {
		needUpdateTx = true
	}
	if req.Type != nil && (existing.Type == nil || *existing.Type != int32(*req.Type)) {
		needUpdateTx = true
	}

	if needUpdateTx && existing.TransactionId != nil && *existing.TransactionId > 0 {
		// 删除旧交易，创建新交易
		_ = db.TransactionDelete(*existing.TransactionId, userId)

		// 读取更新后的记录
		updated, err := db.BorrowLendGetById(req.GetId(), userId)
		if err == nil {
			txDate := time.Now()
			if updated.RecordDate != nil {
				txDate = *updated.RecordDate
			}
			txId, err := createBorrowLendTransaction(userId, updated, txDate)
			if err == nil && txId > 0 {
				_ = db.BorrowLendSetTransactionId(req.GetId(), txId)
			}
		}
	} else if req.RecordDate != nil && *req.RecordDate != "" && existing.TransactionId != nil && *existing.TransactionId > 0 {
		// 仅日期变更时，更新关联交易的日期
		if parsed, err := utils.ParseFlexibleDate(*req.RecordDate); err == nil {
			_ = db.TransactionUpdate(&native.TransactionORM{
				Id:         existing.TransactionId,
				RecordDate: &parsed,
			}, nil)
		}
	}

	return nil
}

// BorrowLendDelete 删除借贷记录，同时删除关联交易
func BorrowLendDelete(ctx context.Context, userId string, req *native.BorrowLendDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.BorrowLendGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("borrow/lend record not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 删除原始关联交易
	if existing.TransactionId != nil && *existing.TransactionId > 0 {
		_ = db.TransactionDelete(*existing.TransactionId, userId)
	}

	// 删除归还时的反向交易
	if existing.ReturnTransactionId != nil && *existing.ReturnTransactionId > 0 {
		_ = db.TransactionDelete(*existing.ReturnTransactionId, userId)
	}

	if err := db.BorrowLendDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// BorrowLendReturn 标记归还/撤销归还，同时创建/删除反向交易
func BorrowLendReturn(ctx context.Context, userId string, req *native.BorrowLendReturnReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.BorrowLendGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("borrow/lend record not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	isReturned := req.GetIsReturned()

	if isReturned {
		// 标记为已归还：创建反向交易
		// 出借归还 → 收入（钱回来了），借入归还 → 支出（钱还出去了）
		var reverseType native.TransactionType
		var categoryName string

		switch *existing.Type {
		case int32(native.BorrowLendType_LEND):
			reverseType = native.TransactionType_INCOME // 出借归还 = 收入
			categoryName = "出借"
		case int32(native.BorrowLendType_BORROW):
			reverseType = native.TransactionType_EXPENSE // 借入归还 = 支出
			categoryName = "借入"
		default:
			return &models.Err{E: errors.New("invalid borrow/lend type"), C: native.RespCode_PARAMS_ERROR}
		}

		// 查找对应系统分类
		category, err := db.CategoryGetByName(categoryName, reverseType)
		if err != nil {
			return &models.Err{E: fmt.Errorf("category '%s' not found for return: %w", categoryName, err), C: native.RespCode_DB_ERROR}
		}

		var categoryId uint32
		if category.Id != nil {
			categoryId = *category.Id
		}

		label := "出借归还"
		if *existing.Type == int32(native.BorrowLendType_BORROW) {
			label = "借入归还"
		}
		counterparty := ""
		if existing.Counterparty != nil {
			counterparty = *existing.Counterparty
		}
		noteStr := fmt.Sprintf("【%s】%s", label, counterparty)
		now := time.Now()

		txOrm := &native.TransactionORM{
			Type:           int32Ptr(int32(reverseType)),
			Amount:         existing.Amount,
			CategoryId:     &categoryId,
			AssetAccountId: existing.AssetAccountId,
			UserId:         &userId,
			Note:           &noteStr,
			RecordDate:     &now,
		}

		if err := db.TransactionCreate(txOrm, nil); err != nil {
			return &models.Err{E: fmt.Errorf("failed to create return transaction: %w", err), C: native.RespCode_DB_ERROR}
		}

		// 保存归还交易ID
		if txOrm.Id != nil {
			_ = db.BorrowLendSetReturnTransactionId(req.GetId(), *txOrm.Id)
		}

		// 设置归还状态和归还日期
		if err := db.BorrowLendSetReturned(req.GetId(), userId, true); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
	} else {
		// 撤销归还：删除反向交易
		if existing.ReturnTransactionId != nil && *existing.ReturnTransactionId > 0 {
			if err := db.TransactionDelete(*existing.ReturnTransactionId, userId); err != nil {
				return &models.Err{E: fmt.Errorf("failed to delete return transaction: %w", err), C: native.RespCode_DB_ERROR}
			}
		}

		if err := db.BorrowLendSetReturned(req.GetId(), userId, false); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
	}

	return nil
}

func buildBorrowLendItem(t *native.BorrowLendORM) *native.BorrowLendItem {
	item := &native.BorrowLendItem{
		Id:                  t.Id,
		Type:                (*native.BorrowLendType)(t.Type),
		Amount:              t.Amount,
		Counterparty:        t.Counterparty,
		AssetAccountId:      t.AssetAccountId,
		Note:                t.Note,
		IsReturned:          t.IsReturned,
		TransactionId:       t.TransactionId,
		ReturnTransactionId: t.ReturnTransactionId,
	}

	if t.RecordDate != nil {
		s := t.RecordDate.Format(time.RFC3339)
		item.RecordDate = &s
	}
	if t.ReturnDate != nil {
		s := t.ReturnDate.Format(time.RFC3339)
		item.ReturnDate = &s
	}

	// 获取账户名称
	if t.AssetAccountId != nil && *t.AssetAccountId > 0 {
		userId := ""
		if t.UserId != nil {
			userId = *t.UserId
		}
		acc, err := db.AssetAccountGetById(*t.AssetAccountId, userId)
		if err == nil && acc.Name != nil {
			item.AssetAccountName = acc.Name
		}
	}

	return item
}

func int32Ptr(v int32) *int32 {
	return &v
}
