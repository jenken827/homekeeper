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

// BorrowLendCreate 创建借贷记录，同时创建对应交易记录（事务内）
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

	// 事务：创建借贷记录 + 创建交易记录 + 关联交易ID
	err := db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.BorrowLendCreateTx(tx, orm); err != nil {
			return err
		}
		transactionId, err := createBorrowLendTransactionTx(tx, userId, orm, recordDate)
		if err != nil {
			return err
		}
		if transactionId > 0 {
			if err := db.BorrowLendSetTransactionIdTx(tx, *orm.Id, transactionId); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	return *orm.Id, nil
}

// createBorrowLendTransactionTx 为借贷记录创建对应的交易记录（使用指定事务）
func createBorrowLendTransactionTx(tx *gorm.DB, userId string, orm *native.BorrowLendORM, recordDate time.Time) (uint32, error) {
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

	// 查找该用户自己的「出借」/「借入」分类（创建用户时已自动生成）
	category, err := db.CategoryGetByName(userId, categoryName)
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

	if err := db.TransactionCreateTx(tx, txOrm, nil); err != nil {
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

	repaidMap, err := db.BorrowLendRepaymentSumMap(userId, borrowLendIds(list))
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.BorrowLendItem, len(list))
	for i, item := range list {
		result[i] = buildBorrowLendItem(item, repaidMap[*item.Id])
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

	repaidMap, err := db.BorrowLendRepaymentSumMap(userId, borrowLendIds(list))
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.BorrowLendItem, len(list))
	for i, item := range list {
		result[i] = buildBorrowLendItem(item, repaidMap[*item.Id])
	}

	return &native.BorrowLendListRespData{
		List:          result,
		Total:         &total32,
		TotalLendOut:  &lendOut,
		TotalBorrowed: &borrowed,
	}, nil
}

// borrowLendIds 提取借贷记录ID列表
func borrowLendIds(list []*native.BorrowLendORM) []uint32 {
	ids := make([]uint32, 0, len(list))
	for _, item := range list {
		if item.Id != nil {
			ids = append(ids, *item.Id)
		}
	}
	return ids
}

// BorrowLendUpdate 更新借贷记录（事务内）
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

	// 判断是否需要重建关联交易
	needUpdateTx := false
	if req.Amount != nil && (existing.Amount == nil || *existing.Amount != *req.Amount) {
		needUpdateTx = true
	}
	if req.Type != nil && (existing.Type == nil || *existing.Type != int32(*req.Type)) {
		needUpdateTx = true
	}

	// 事务：更新借贷记录 + 同步关联交易
	err2 := db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.BorrowLendUpdateTx(tx, orm); err != nil {
			return err
		}

		if needUpdateTx && existing.TransactionId != nil && *existing.TransactionId > 0 {
			// 删除旧交易，创建新交易
			if err := db.TransactionDeleteTx(tx, *existing.TransactionId, userId); err != nil {
				return err
			}

			// 读取更新后的记录
			updated, err := db.BorrowLendGetById(req.GetId(), userId)
			if err != nil {
				return err
			}
			txDate := time.Now()
			if updated.RecordDate != nil {
				txDate = *updated.RecordDate
			}
			txId, err := createBorrowLendTransactionTx(tx, userId, updated, txDate)
			if err != nil {
				return err
			}
			if txId > 0 {
				if err := db.BorrowLendSetTransactionIdTx(tx, req.GetId(), txId); err != nil {
					return err
				}
			}
		} else if req.RecordDate != nil && *req.RecordDate != "" && existing.TransactionId != nil && *existing.TransactionId > 0 {
			// 仅日期变更时，更新关联交易的日期
			if parsed, err := utils.ParseFlexibleDate(*req.RecordDate); err == nil {
				if err := db.TransactionUpdateTx(tx, &native.TransactionORM{
					Id:         existing.TransactionId,
					RecordDate: &parsed,
				}, nil); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err2 != nil {
		return &models.Err{E: err2, C: native.RespCode_DB_ERROR}
	}

	return nil
}

// BorrowLendDelete 删除借贷记录，同时删除关联交易（事务内）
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

	// 事务：删除关联交易 + 删除借贷记录
	err2 := db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 删除原始关联交易
		if existing.TransactionId != nil && *existing.TransactionId > 0 {
			if err := db.TransactionDeleteTx(tx, *existing.TransactionId, userId); err != nil {
				return err
			}
		}

		// 删除归还时的反向交易
		if existing.ReturnTransactionId != nil && *existing.ReturnTransactionId > 0 {
			if err := db.TransactionDeleteTx(tx, *existing.ReturnTransactionId, userId); err != nil {
				return err
			}
		}

		if err := db.BorrowLendDeleteTx(tx, req.GetId(), userId); err != nil {
			return err
		}
		return nil
	})
	if err2 != nil {
		return &models.Err{E: err2, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// BorrowLendReturn 标记归还/撤销归还，同时创建/删除反向交易（事务内）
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

	// 事务：创建/删除反向交易 + 更新归还状态
	err2 := db.GetDB().Transaction(func(tx *gorm.DB) error {
		if isReturned {
			// 标记为已归还：创建反向交易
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
				return errors.New("invalid borrow/lend type")
			}

			category, err := db.CategoryGetByName(userId, categoryName)
			if err != nil {
				return fmt.Errorf("category '%s' not found for return: %w", categoryName, err)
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

			if err := db.TransactionCreateTx(tx, txOrm, nil); err != nil {
				return fmt.Errorf("failed to create return transaction: %w", err)
			}

			// 保存归还交易ID
			if txOrm.Id != nil {
				if err := db.BorrowLendSetReturnTransactionIdTx(tx, req.GetId(), *txOrm.Id); err != nil {
					return err
				}
			}

			// 设置归还状态
			if err := db.BorrowLendSetReturnedTx(tx, req.GetId(), userId, true); err != nil {
				return err
			}
		} else {
			// 撤销归还：删除反向交易
			if existing.ReturnTransactionId != nil && *existing.ReturnTransactionId > 0 {
				if err := db.TransactionDeleteTx(tx, *existing.ReturnTransactionId, userId); err != nil {
					return fmt.Errorf("failed to delete return transaction: %w", err)
				}
			}

			if err := db.BorrowLendSetReturnedTx(tx, req.GetId(), userId, false); err != nil {
				return err
			}
		}

		return nil
	})
	if err2 != nil {
		return &models.Err{E: err2, C: native.RespCode_DB_ERROR}
	}

	return nil
}

func buildBorrowLendItem(t *native.BorrowLendORM, repaid int64) *native.BorrowLendItem {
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
		RepaidAmount:        &repaid,
	}

	// 剩余金额与还清状态（兼容旧数据：is_returned=true 且无归还记录视为已还清）
	amount := int64(0)
	if t.Amount != nil {
		amount = *t.Amount
	}
	remaining := amount - repaid
	if remaining < 0 {
		remaining = 0
	}
	isSettled := repaid >= amount
	if t.IsReturned != nil && *t.IsReturned && repaid == 0 {
		remaining = 0
		isSettled = true
	}
	item.RemainingAmount = &remaining
	item.IsSettled = &isSettled

	if t.RecordDate != nil {
		s := t.RecordDate.Format("2006-01-02")
		item.RecordDate = &s
	}
	if t.ReturnDate != nil {
		s := t.ReturnDate.Format("2006-01-02")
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

// BorrowLendRepaymentList 获取归还记录列表（含汇总）
func BorrowLendRepaymentList(ctx context.Context, userId string, req *native.BorrowLendRepaymentListReq) (*native.BorrowLendRepaymentListRespData, *models.Err) {
	if req.BorrowLendId == nil || req.GetBorrowLendId() == 0 {
		return nil, &models.Err{E: errors.New("borrow_lend_id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.BorrowLendGetById(req.GetBorrowLendId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("borrow/lend record not found"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	list, err := db.BorrowLendRepaymentListByBorrowLendId(req.GetBorrowLendId(), userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.BorrowLendRepaymentItem, len(list))
	for i, r := range list {
		result[i] = buildBorrowLendRepaymentItem(r)
	}

	total32 := int32(len(result))
	repaid := int64(0)
	for _, r := range list {
		if r.Amount != nil {
			repaid += *r.Amount
		}
	}
	amount := int64(0)
	if existing.Amount != nil {
		amount = *existing.Amount
	}
	remaining := amount - repaid
	if remaining < 0 {
		remaining = 0
	}
	isSettled := repaid >= amount
	if existing.IsReturned != nil && *existing.IsReturned && repaid == 0 {
		remaining = 0
		isSettled = true
	}

	return &native.BorrowLendRepaymentListRespData{
		List:            result,
		Total:           &total32,
		RepaidAmount:    &repaid,
		RemainingAmount: &remaining,
		IsSettled:       &isSettled,
	}, nil
}

// BorrowLendRepaymentCreate 添加归还记录（事务：归还记录 + 反向交易 + 更新还清状态）
func BorrowLendRepaymentCreate(ctx context.Context, userId string, req *native.BorrowLendRepaymentCreateReq) *models.Err {
	if req.BorrowLendId == nil || req.GetBorrowLendId() == 0 {
		return &models.Err{E: errors.New("borrow_lend_id is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Amount == nil || req.GetAmount() <= 0 {
		return &models.Err{E: errors.New("amount is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.AssetAccountId == nil || *req.AssetAccountId == 0 {
		return &models.Err{E: errors.New("asset_account_id is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if _, err := db.AssetAccountGetById(req.GetAssetAccountId(), userId); err != nil {
		return &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
	}

	existing, err := db.BorrowLendGetById(req.GetBorrowLendId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("borrow/lend record not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	repaid, err := db.BorrowLendRepaymentSum(req.GetBorrowLendId(), userId)
	if err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	amount := int64(0)
	if existing.Amount != nil {
		amount = *existing.Amount
	}
	alreadyReturned := existing.IsReturned != nil && *existing.IsReturned
	if repaid >= amount || (alreadyReturned && repaid == 0) {
		return &models.Err{E: errors.New("already settled, cannot add repayment"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.GetAmount() > amount-repaid {
		return &models.Err{E: errors.New("repayment exceeds remaining amount"), C: native.RespCode_PARAMS_ERROR}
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

	orm := &native.BorrowLendRepaymentORM{
		BorrowLendId:   req.BorrowLendId,
		Amount:         req.Amount,
		AssetAccountId: req.AssetAccountId,
		UserId:         &userId,
		Note:           req.Note,
		RecordDate:     &recordDate,
	}

	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.BorrowLendRepaymentCreateTx(tx, orm); err != nil {
			return err
		}

		// 创建反向交易（出借归还=收入 / 借入归还=支出）
		txId, err := createRepaymentTransactionTx(tx, userId, existing, req.GetAmount(), req.GetAssetAccountId(), recordDate)
		if err != nil {
			return err
		}
		if txId > 0 && orm.Id != nil {
			if err := tx.Model(&native.BorrowLendRepaymentORM{}).
				Where("id = ?", *orm.Id).Update("transaction_id", txId).Error; err != nil {
				return err
			}
		}

		// 累计归还达到金额时更新还清状态
		if repaid+req.GetAmount() >= amount {
			if err := db.BorrowLendSetReturnedTx(tx, req.GetBorrowLendId(), userId, true); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// createRepaymentTransactionTx 为单次归还创建反向交易记录（使用指定事务）
func createRepaymentTransactionTx(tx *gorm.DB, userId string, orm *native.BorrowLendORM, amount int64, accountId uint32, recordDate time.Time) (uint32, error) {
	var reverseType native.TransactionType
	var categoryName string

	switch *orm.Type {
	case int32(native.BorrowLendType_LEND):
		reverseType = native.TransactionType_INCOME // 出借归还 = 收入
		categoryName = "出借"
	case int32(native.BorrowLendType_BORROW):
		reverseType = native.TransactionType_EXPENSE // 借入归还 = 支出
		categoryName = "借入"
	default:
		return 0, errors.New("invalid borrow/lend type")
	}

	category, err := db.CategoryGetByName(userId, categoryName)
	if err != nil {
		return 0, fmt.Errorf("category '%s' not found for return: %w", categoryName, err)
	}

	var categoryId uint32
	if category.Id != nil {
		categoryId = *category.Id
	}

	label := "出借归还"
	if *orm.Type == int32(native.BorrowLendType_BORROW) {
		label = "借入归还"
	}
	counterparty := ""
	if orm.Counterparty != nil {
		counterparty = *orm.Counterparty
	}
	noteStr := fmt.Sprintf("【%s】%s", label, counterparty)

	txOrm := &native.TransactionORM{
		Type:           int32Ptr(int32(reverseType)),
		Amount:         &amount,
		CategoryId:     &categoryId,
		AssetAccountId: &accountId,
		UserId:         &userId,
		Note:           &noteStr,
		RecordDate:     &recordDate,
	}

	if err := db.TransactionCreateTx(tx, txOrm, nil); err != nil {
		return 0, fmt.Errorf("failed to create repayment transaction: %w", err)
	}

	if txOrm.Id != nil {
		return *txOrm.Id, nil
	}
	return 0, nil
}

// BorrowLendRepaymentDelete 删除归还记录（事务：删除反向交易 + 归还记录 + 重算还清状态）
func BorrowLendRepaymentDelete(ctx context.Context, userId string, req *native.BorrowLendRepaymentDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.BorrowLendRepaymentGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("repayment not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	err2 := db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 删除归还关联的反向交易
		if existing.TransactionId != nil && *existing.TransactionId > 0 {
			if err := db.TransactionDeleteTx(tx, *existing.TransactionId, userId); err != nil {
				return err
			}
		}

		if err := db.BorrowLendRepaymentDeleteTx(tx, req.GetId(), userId); err != nil {
			return err
		}

		// 重算还清状态
		repaid, err := db.BorrowLendRepaymentSumTx(tx, *existing.BorrowLendId, userId)
		if err != nil {
			return err
		}
		bl, err := db.BorrowLendGetById(*existing.BorrowLendId, userId)
		if err != nil {
			return err
		}
		amount := int64(0)
		if bl.Amount != nil {
			amount = *bl.Amount
		}
		if repaid >= amount {
			if err := db.BorrowLendSetReturnedTx(tx, *existing.BorrowLendId, userId, true); err != nil {
				return err
			}
		} else {
			if err := db.BorrowLendSetReturnedTx(tx, *existing.BorrowLendId, userId, false); err != nil {
				return err
			}
		}
		return nil
	})
	if err2 != nil {
		return &models.Err{E: err2, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func buildBorrowLendRepaymentItem(r *native.BorrowLendRepaymentORM) *native.BorrowLendRepaymentItem {
	item := &native.BorrowLendRepaymentItem{
		Id:             r.Id,
		BorrowLendId:   r.BorrowLendId,
		Amount:         r.Amount,
		AssetAccountId: r.AssetAccountId,
		Note:           r.Note,
		TransactionId:  r.TransactionId,
	}

	if r.RecordDate != nil {
		s := r.RecordDate.Format("2006-01-02")
		item.RecordDate = &s
	}

	if r.AssetAccountId != nil && *r.AssetAccountId > 0 {
		userId := ""
		if r.UserId != nil {
			userId = *r.UserId
		}
		acc, err := db.AssetAccountGetById(*r.AssetAccountId, userId)
		if err == nil && acc.Name != nil {
			item.AssetAccountName = acc.Name
		}
	}

	return item
}

func int32Ptr(v int32) *int32 {
	return &v
}
