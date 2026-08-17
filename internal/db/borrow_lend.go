package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

// BorrowLendCreate 创建借贷记录
func BorrowLendCreate(b *native.BorrowLendORM) error {
	return db.Create(b).Error
}

// BorrowLendCreateTx 创建借贷记录（使用指定事务）
func BorrowLendCreateTx(tx *gorm.DB, b *native.BorrowLendORM) error {
	return tx.Create(b).Error
}

// BorrowLendList 获取借贷记录列表
func BorrowLendList(userId string, borrowLendType *native.BorrowLendType, isReturned *bool, page, pageSize int) ([]*native.BorrowLendORM, int64, error) {
	var list []*native.BorrowLendORM
	var total int64

	query := db.Model(&native.BorrowLendORM{}).Where("user_id = ?", userId)

	if borrowLendType != nil {
		query = query.Where("type = ?", *borrowLendType)
	}
	if isReturned != nil {
		query = query.Where("is_returned = ?", *isReturned)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 && pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Offset(offset).Limit(pageSize)
	}

	if err := query.Order("record_date DESC, id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// BorrowLendGetById 根据ID获取借贷记录
func BorrowLendGetById(id uint32, userId string) (*native.BorrowLendORM, error) {
	var b native.BorrowLendORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&b).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

// BorrowLendUpdate 更新借贷记录
func BorrowLendUpdate(b *native.BorrowLendORM) error {
	return db.Where("id = ? AND user_id = ?", b.Id, b.UserId).Updates(b).Error
}

// BorrowLendUpdateTx 更新借贷记录（使用指定事务）
func BorrowLendUpdateTx(tx *gorm.DB, b *native.BorrowLendORM) error {
	return tx.Where("id = ? AND user_id = ?", b.Id, b.UserId).Updates(b).Error
}

// BorrowLendDelete 删除借贷记录
func BorrowLendDelete(id uint32, userId string) error {
	return db.Where("id = ? AND user_id = ?", id, userId).Delete(&native.BorrowLendORM{}).Error
}

// BorrowLendDeleteTx 删除借贷记录（使用指定事务）
func BorrowLendDeleteTx(tx *gorm.DB, id uint32, userId string) error {
	return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&native.BorrowLendORM{}).Error
}

// BorrowLendSetReturned 设置归还状态
func BorrowLendSetReturned(id uint32, userId string, isReturned bool) error {
	return db.Model(&native.BorrowLendORM{}).
		Where("id = ? AND user_id = ?", id, userId).
		Update("is_returned", isReturned).Error
}

// BorrowLendSetReturnedTx 设置归还状态（使用指定事务）
func BorrowLendSetReturnedTx(tx *gorm.DB, id uint32, userId string, isReturned bool) error {
	return tx.Model(&native.BorrowLendORM{}).
		Where("id = ? AND user_id = ?", id, userId).
		Update("is_returned", isReturned).Error
}

// BorrowLendSetTransactionId 设置关联的交易ID
func BorrowLendSetTransactionId(id uint32, transactionId uint32) error {
	return db.Model(&native.BorrowLendORM{}).
		Where("id = ?", id).
		Update("transaction_id", transactionId).Error
}

// BorrowLendSetTransactionIdTx 设置关联的交易ID（使用指定事务）
func BorrowLendSetTransactionIdTx(tx *gorm.DB, id uint32, transactionId uint32) error {
	return tx.Model(&native.BorrowLendORM{}).
		Where("id = ?", id).
		Update("transaction_id", transactionId).Error
}

// BorrowLendSetReturnTransactionId 设置归还时创建的反向交易ID
func BorrowLendSetReturnTransactionId(id uint32, transactionId uint32) error {
	return db.Model(&native.BorrowLendORM{}).
		Where("id = ?", id).
		Update("return_transaction_id", transactionId).Error
}

// BorrowLendSetReturnTransactionIdTx 设置归还时创建的反向交易ID（使用指定事务）
func BorrowLendSetReturnTransactionIdTx(tx *gorm.DB, id uint32, transactionId uint32) error {
	return tx.Model(&native.BorrowLendORM{}).
		Where("id = ?", id).
		Update("return_transaction_id", transactionId).Error
}

// BorrowLendSummary 获取借贷汇总（未归还的出借/借入总额，按剩余金额计算）
func BorrowLendSummary(userId string) (lendOut, borrowed int64, err error) {
	var results []struct {
		Type  native.BorrowLendType
		Total int64
	}

	if err := db.Model(&native.BorrowLendORM{}).
		Select("type, COALESCE(SUM(amount - COALESCE(r.repaid, 0)), 0) as total").
		Joins("LEFT JOIN (SELECT borrow_lend_id, SUM(amount) AS repaid FROM borrow_lend_repayments WHERE deleted_at IS NULL GROUP BY borrow_lend_id) r ON r.borrow_lend_id = borrow_lends.id").
		Where("borrow_lends.user_id = ? AND borrow_lends.deleted_at IS NULL", userId).
		Group("type").Find(&results).Error; err != nil {
		return 0, 0, err
	}

	for _, r := range results {
		if r.Type == native.BorrowLendType_LEND {
			lendOut = maxInt64(r.Total, 0)
		} else if r.Type == native.BorrowLendType_BORROW {
			borrowed = maxInt64(r.Total, 0)
		}
	}
	return
}

// maxInt64 返回较大值
func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// BorrowLendRepaymentCreateTx 创建归还记录（使用指定事务）
func BorrowLendRepaymentCreateTx(tx *gorm.DB, r *native.BorrowLendRepaymentORM) error {
	return tx.Create(r).Error
}

// BorrowLendRepaymentListByBorrowLendId 获取指定借贷条目的归还记录列表
func BorrowLendRepaymentListByBorrowLendId(borrowLendId uint32, userId string) ([]*native.BorrowLendRepaymentORM, error) {
	var list []*native.BorrowLendRepaymentORM
	if err := db.Where("borrow_lend_id = ? AND user_id = ?", borrowLendId, userId).
		Order("record_date DESC, id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// BorrowLendRepaymentGetById 根据ID获取归还记录
func BorrowLendRepaymentGetById(id uint32, userId string) (*native.BorrowLendRepaymentORM, error) {
	var r native.BorrowLendRepaymentORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

// BorrowLendRepaymentDeleteTx 删除归还记录（使用指定事务）
func BorrowLendRepaymentDeleteTx(tx *gorm.DB, id uint32, userId string) error {
	return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&native.BorrowLendRepaymentORM{}).Error
}

// BorrowLendRepaymentSum 获取指定借贷条目的已归还总额
func BorrowLendRepaymentSum(borrowLendId uint32, userId string) (int64, error) {
	var total int64
	if err := db.Model(&native.BorrowLendRepaymentORM{}).
		Where("borrow_lend_id = ? AND user_id = ?", borrowLendId, userId).
		Select("COALESCE(SUM(amount), 0)").Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// BorrowLendRepaymentSumTx 获取已归还总额（使用指定事务）
func BorrowLendRepaymentSumTx(tx *gorm.DB, borrowLendId uint32, userId string) (int64, error) {
	var total int64
	if err := tx.Model(&native.BorrowLendRepaymentORM{}).
		Where("borrow_lend_id = ? AND user_id = ?", borrowLendId, userId).
		Select("COALESCE(SUM(amount), 0)").Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// BorrowLendRepaymentSumMap 批量获取多个借贷条目的已归还总额
func BorrowLendRepaymentSumMap(userId string, ids []uint32) (map[uint32]int64, error) {
	result := make(map[uint32]int64)
	if len(ids) == 0 {
		return result, nil
	}
	var rows []struct {
		BorrowLendId uint32
		Total        int64
	}
	if err := db.Model(&native.BorrowLendRepaymentORM{}).
		Select("borrow_lend_id, COALESCE(SUM(amount), 0) as total").
		Where("user_id = ? AND borrow_lend_id IN ?", userId, ids).
		Group("borrow_lend_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.BorrowLendId] = row.Total
	}
	return result, nil
}
