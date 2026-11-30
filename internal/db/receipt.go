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

// ReceiptListQuery 单据列表过滤条件
type ReceiptListQuery struct {
	UserId    string
	DraftOnly bool
	StartDate *string // YYYY-MM-DD（含）
	EndDate   *string // YYYY-MM-DD（含）
	Page      int
	PageSize  int
}

// ReceiptList 按条件列单据（倒序）
func ReceiptList(q ReceiptListQuery) ([]*entity.ReceiptORM, int64, error) {
	page, pageSize := q.Page, q.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	query := db.Model(&entity.ReceiptORM{}).Where("user_id = ?", q.UserId)
	if q.DraftOnly {
		query = query.Where("draft = ?", true)
	}
	if q.StartDate != nil && *q.StartDate != "" {
		query = query.Where("occurred_at >= ?", *q.StartDate)
	}
	if q.EndDate != nil && *q.EndDate != "" {
		query = query.Where("occurred_at <= ?", *q.EndDate)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []*entity.ReceiptORM
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// ReceiptItemCounts 批量统计行项目数（避免列表 N+1）
func ReceiptItemCounts(receiptIds []uint32) (map[uint32]int, error) {
	out := make(map[uint32]int, len(receiptIds))
	if len(receiptIds) == 0 {
		return out, nil
	}
	type row struct {
		ReceiptId uint32
		Cnt       int
	}
	var rows []row
	err := db.Model(&entity.LineItemORM{}).
		Select("receipt_id, COUNT(*) AS cnt").
		Where("receipt_id IN ?", receiptIds).
		Group("receipt_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ReceiptId] = r.Cnt
	}
	return out, nil
}

// ReceiptSetTransaction 回填财务投影（幂等）
func ReceiptSetTransaction(id, transactionId uint32) error {
	return db.Model(&entity.ReceiptORM{}).
		Where("id = ?", id).
		Update("transaction_id", transactionId).Error
}

// ReceiptSetDraft 更新草稿标记
func ReceiptSetDraft(id uint32, draft bool) error {
	return db.Model(&entity.ReceiptORM{}).Where("id = ?", id).Update("draft", draft).Error
}

// ReceiptDelete 删除草稿单据及其行项目（有交易的单据不允许走这里）
func ReceiptDelete(id uint32, userId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("receipt_id = ?", id).Delete(&entity.LineItemORM{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.ReceiptORM{}).Error
	})
}
