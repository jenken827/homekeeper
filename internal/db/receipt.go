package db

import (
	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
)

// ReceiptCreate 在一个事务里创建单据与行项目。
//
// receipt 的 Id 由自增回填，行项目统一挂到它上面——不这样做的话，
// 并发写入会拿到半张单据（有单无行）。
func ReceiptCreate(receipt *entity.ReceiptORM, items []*entity.LineItemORM) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(receipt).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		for _, item := range items {
			item.ReceiptId = receipt.Id
		}
		return tx.Create(&items).Error
	})
}

// ReceiptGetById 取单据（含行项目）；userId 为空表示不校验归属
func ReceiptGetById(id uint32, userId string) (*entity.ReceiptORM, []*entity.LineItemORM, error) {
	var receipt entity.ReceiptORM
	query := db.Where("id = ?", id)
	if userId != "" {
		query = query.Where("user_id = ?", userId)
	}
	if err := query.First(&receipt).Error; err != nil {
		return nil, nil, err
	}

	var items []*entity.LineItemORM
	if err := db.Where("receipt_id = ?", id).Order("id ASC").Find(&items).Error; err != nil {
		return nil, nil, err
	}
	return &receipt, items, nil
}

// ReceiptSetTransaction 回填财务投影（幂等）
func ReceiptSetTransaction(id, transactionId uint32) error {
	return db.Model(&entity.ReceiptORM{}).
		Where("id = ?", id).
		Update("transaction_id", transactionId).Error
}

// ReceiptList 按用户列单据（倒序）
func ReceiptList(userId string, limit int) ([]*entity.ReceiptORM, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []*entity.ReceiptORM
	err := db.Where("user_id = ?", userId).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
