package db

import (
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
)

// InventoryItemGetByName 按名字取物品（精确匹配）
func InventoryItemGetByName(userId, name string) (*entity.InventoryItemORM, error) {
	var row entity.InventoryItemORM
	err := db.Where("user_id = ? AND name = ?", userId, name).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// InventoryItemCreate 新建物品
func InventoryItemCreate(item *entity.InventoryItemORM) error {
	return db.Create(item).Error
}

// InventoryItemGetById 按 ID 取物品
func InventoryItemGetById(id uint32, userId string) (*entity.InventoryItemORM, error) {
	var row entity.InventoryItemORM
	err := db.Where("id = ? AND user_id = ?", id, userId).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// InventoryItemList 列出该用户的物品
func InventoryItemList(userId string) ([]*entity.InventoryItemORM, error) {
	var rows []*entity.InventoryItemORM
	err := db.Where("user_id = ? AND archived_at IS NULL", userId).Order("name ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLotCreate 新建批次
func InventoryLotCreate(lot *entity.InventoryLotORM) error {
	return db.Create(lot).Error
}

// InventoryActiveLots 某物品的可用批次，按到期日升序（无到期日的排最后）
func InventoryActiveLots(itemId uint32) ([]*entity.InventoryLotORM, error) {
	var rows []*entity.InventoryLotORM
	err := db.Where("item_id = ? AND status = ?", itemId, "active").
		Order("CASE WHEN expires_at = '' OR expires_at IS NULL THEN 1 ELSE 0 END, expires_at ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLotSetQty 更新批次剩余量与状态
func InventoryLotSetQty(id uint32, qty float64, status string) error {
	return db.Model(&entity.InventoryLotORM{}).Where("id = ?", id).
		Updates(map[string]any{"qty": qty, "status": status}).Error
}

// InventoryLedgerAppend 记一条库存流水
func InventoryLedgerAppend(entry *entity.InventoryLedgerORM) error {
	return db.Create(entry).Error
}

// InventoryStockRow 库存聚合行
type InventoryStockRow struct {
	ItemId        uint32
	Name          string
	BaseUnit      string
	CategoryPath  string
	Sensitivity   int32
	Qty           float64
	SoonestExpiry string
	Location      string
}

// InventoryStock 按物品聚合并发量（只算 active 批次）
//
// 到期判定不落状态：`expires_at < 今天` 由查询侧决定是否算过期，
// 这样定时任务停了数据也不会错。
func InventoryStock(userId string) ([]InventoryStockRow, error) {
	var rows []InventoryStockRow
	err := db.Raw(`
		SELECT i.id AS item_id,
		       i.name,
		       COALESCE(i.base_unit,'') AS base_unit,
		       COALESCE(i.category_path,'') AS category_path,
		       COALESCE(i.sensitivity,0) AS sensitivity,
		       COALESCE(SUM(CASE WHEN l.status = 'active' THEN l.qty ELSE 0 END), 0) AS qty,
		       COALESCE(MIN(CASE WHEN l.status = 'active' AND l.expires_at != '' THEN l.expires_at END), '') AS soonest_expiry,
		       COALESCE(i.default_location,'') AS location
		FROM inventory_items i
		LEFT JOIN inventory_lots l ON l.item_id = i.id
		WHERE i.user_id = ? AND i.archived_at IS NULL
		GROUP BY i.id
		ORDER BY i.name ASC
	`, userId).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLotsExpiring 在给定日期前到期的可用批次
func InventoryLotsExpiring(userId, before string) ([]*entity.InventoryLotORM, error) {
	var rows []*entity.InventoryLotORM
	err := db.Where("user_id = ? AND status = ? AND expires_at != '' AND expires_at <= ?",
		userId, "active", before).
		Order("expires_at ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
