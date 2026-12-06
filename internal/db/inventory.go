package db

import (
	"strings"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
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

// InventoryItemGetByNameScoped 按名字取物品：先找私有，再找群组共享
//
// 同名时优先命中自己的私有物品，避免群组共享把个人物品「遮住」。
func InventoryItemGetByNameScoped(scope DataScope, name string) (*entity.InventoryItemORM, error) {
	if scope.IncludePrivate {
		if row, err := InventoryItemGetByName(scope.UserId, name); err == nil {
			return row, nil
		}
	}
	if scope.IncludeGroup {
		cond, args := groupCond("group_id", scope.Groups())
		if cond == "1 = 0" {
			return nil, gorm.ErrRecordNotFound
		}
		var row entity.InventoryItemORM
		if err := db.Where(cond+" AND name = ?", append(args, name)...).First(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	return nil, gorm.ErrRecordNotFound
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

// InventoryItemGetByIdAny 按 ID 取物品（不校验归属）
//
// 只给「已经做过群组权限校验」的服务层用。
func InventoryItemGetByIdAny(id uint32) (*entity.InventoryItemORM, error) {
	var row entity.InventoryItemORM
	if err := db.Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// InventoryItemSetGroup 切换物品归属（0 = 私有；>0 = 群组共享）
func InventoryItemSetGroup(id uint32, groupId uint32) error {
	return db.Model(&entity.InventoryItemORM{}).Where("id = ?", id).
		Update("group_id", groupId).Error
}

// inventoryItemScopeWhere 物品的私有/共享过滤条件（不给别名）
func inventoryItemScopeWhere(scope DataScope) (string, []any) {
	return inventoryItemScopeWhereAs(scope, "")
}

// inventoryItemScopeWhereAs 同上，按需带表别名（raw SQL / JOIN 里用 "i"）
func inventoryItemScopeWhereAs(scope DataScope, alias string) (string, []any) {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	var parts []string
	var args []any
	if scope.IncludePrivate {
		parts = append(parts, "("+prefix+"user_id = ? AND COALESCE("+prefix+"group_id, 0) = 0)")
		args = append(args, scope.UserId)
	}
	if scope.IncludeGroup {
		cond, groupArgs := groupCond(prefix+"group_id", scope.Groups())
		parts = append(parts, cond)
		args = append(args, groupArgs...)
	}
	if len(parts) == 0 {
		return "1 = 0", nil
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// InventoryItemListAll 列出所有用户的物品（启动时的分类补全用）
func InventoryItemListAll() ([]*entity.InventoryItemORM, error) {
	var rows []*entity.InventoryItemORM
	err := db.Model(&entity.InventoryItemORM{}).Find(&rows).Error
	return rows, err
}

// InventoryItemSetCategory 只改分类
func InventoryItemSetCategory(itemId uint32, categoryPath string) error {
	return db.Model(&entity.InventoryItemORM{}).Where("id = ?", itemId).
		Update("category_path", categoryPath).Error
}

// InventoryItemCoverId 取物品当前封面（0 = 没有）
func InventoryItemCoverId(itemId uint32) uint32 {
	var row struct{ CoverId uint32 }
	_ = db.Model(&entity.InventoryItemORM{}).Select("COALESCE(cover_attachment_id,0) AS cover_id").
		Where("id = ?", itemId).Scan(&row).Error
	return row.CoverId
}

// InventoryItemList 列出该用户的私有物品
func InventoryItemList(userId string) ([]*entity.InventoryItemORM, error) {
	return InventoryItemListScoped(PrivateScope(userId))
}

// InventoryItemListScoped 按私有/共享作用域列出物品
func InventoryItemListScoped(scope DataScope) ([]*entity.InventoryItemORM, error) {
	var rows []*entity.InventoryItemORM
	where, args := inventoryItemScopeWhere(scope)
	err := db.Model(&entity.InventoryItemORM{}).
		Where(where, args...).
		Where("archived_at IS NULL").
		Order("name ASC").Find(&rows).Error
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
	UserId        string
	GroupId       uint32
	BaseUnit      string
	CategoryPath  string
	Sensitivity   int32
	Qty           float64
	SoonestExpiry string
	Location      string
	LotCount      int64
	CoverId       uint32
}

// InventoryStock 按物品聚合并发量（只算 active 批次，仅本人私有物品）
func InventoryStock(userId string) ([]InventoryStockRow, error) {
	return InventoryStockScoped(PrivateScope(userId))
}

// InventoryStockScoped 按私有/共享作用域聚合库存
//
// 到期判定不落状态：`expires_at < 今天` 由查询侧决定是否算过期，
// 这样定时任务停了数据也不会错。
func InventoryStockScoped(scope DataScope) ([]InventoryStockRow, error) {
	var rows []InventoryStockRow
	where, args := inventoryItemScopeWhereAs(scope, "i")
	err := db.Raw(`
		SELECT i.id AS item_id,
		       i.name,
		       COALESCE(i.user_id, '') AS user_id,
		       COALESCE(i.group_id, 0) AS group_id,
		       COALESCE(i.base_unit,'') AS base_unit,
		       COALESCE(i.category_path,'') AS category_path,
		       COALESCE(i.sensitivity,0) AS sensitivity,
		       COALESCE(SUM(CASE WHEN l.status IN ('active','in_use','laundry') THEN l.qty ELSE 0 END), 0) AS qty,
		       COALESCE(MIN(CASE WHEN l.status IN ('active','in_use','laundry') AND l.expires_at != '' THEN l.expires_at END), '') AS soonest_expiry,
		       COALESCE(MAX(CASE WHEN l.status IN ('active','in_use','laundry') THEN l.location_path END), i.default_location, '') AS location,
		       COUNT(CASE WHEN l.status IN ('active','in_use','laundry') THEN 1 END) AS lot_count,
		       COALESCE(i.cover_attachment_id, 0) AS cover_id
		FROM inventory_items i
		LEFT JOIN inventory_lots l ON l.item_id = i.id
		WHERE `+where+` AND i.archived_at IS NULL
		GROUP BY i.id
		ORDER BY i.name ASC
	`, args...).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLotsExpiring 在给定日期前到期的可用批次
func InventoryLotsExpiring(userId, before string) ([]*entity.InventoryLotORM, error) {
	return InventoryLotsExpiringScoped(PrivateScope(userId), before)
}

// InventoryLotsExpiringScoped 按私有/共享作用域取临期批次
func InventoryLotsExpiringScoped(scope DataScope, before string) ([]*entity.InventoryLotORM, error) {
	var rows []*entity.InventoryLotORM
	where, args := inventoryItemScopeWhereAs(scope, "i")
	err := db.Model(&entity.InventoryLotORM{}).
		Joins("JOIN inventory_items i ON i.id = inventory_lots.item_id").
		Where(where, args...).
		Where("inventory_lots.status IN ('active','in_use','laundry') AND inventory_lots.expires_at != '' AND inventory_lots.expires_at <= ?", before).
		Order("inventory_lots.expires_at ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLatestActiveLot 该物品最新入库的可用批次（设到期日/换位置默认作用于它）
func InventoryLatestActiveLot(itemId uint32) (*entity.InventoryLotORM, error) {
	var row entity.InventoryLotORM
	err := db.Where("item_id = ? AND status IN ('active','in_use','laundry')", itemId).
		Order("id DESC").First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// InventoryLotGetById 按 ID 取批次
func InventoryLotGetById(id uint32, userId string) (*entity.InventoryLotORM, error) {
	var row entity.InventoryLotORM
	err := db.Where("id = ? AND user_id = ?", id, userId).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// InventoryLotGetByIdAny 按 ID 取批次（不校验归属）
func InventoryLotGetByIdAny(id uint32) (*entity.InventoryLotORM, error) {
	var row entity.InventoryLotORM
	if err := db.Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// InventoryLotSetExpiry 设置批次到期日
func InventoryLotSetExpiry(id uint32, expiresAt string) error {
	return db.Model(&entity.InventoryLotORM{}).Where("id = ?", id).
		Update("expires_at", expiresAt).Error
}

// InventoryLotSetLocation 设置批次位置
func InventoryLotSetLocation(id uint32, location string) error {
	return db.Model(&entity.InventoryLotORM{}).Where("id = ?", id).
		Update("location_path", location).Error
}

// InventoryItemSetDefaultLocation 同时更新物品的默认位置（下次入库直接落这里）
func InventoryItemSetDefaultLocation(itemId uint32, location string) error {
	return db.Model(&entity.InventoryItemORM{}).Where("id = ?", itemId).
		Update("default_location", location).Error
}

// InventoryKnownLocations 已经用过的位置（避免同一处写两种叫法，仅私有物品）
func InventoryKnownLocations(userId string) ([]string, error) {
	return InventoryKnownLocationsScoped(PrivateScope(userId))
}

// InventoryKnownLocationsScoped 按私有/共享作用域取已用位置
func InventoryKnownLocationsScoped(scope DataScope) ([]string, error) {
	var rows []string
	where, args := inventoryItemScopeWhereAs(scope, "i")
	err := db.Model(&entity.InventoryLotORM{}).
		Joins("JOIN inventory_items i ON i.id = inventory_lots.item_id").
		Where(where, args...).
		Where("inventory_lots.location_path != '' AND inventory_lots.location_path IS NOT NULL").
		Distinct().Pluck("inventory_lots.location_path", &rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryKnownCategories 已经用过的分类前缀（仅私有物品）
func InventoryKnownCategories(userId string) ([]string, error) {
	return InventoryKnownCategoriesScoped(PrivateScope(userId))
}

// InventoryKnownCategoriesScoped 按私有/共享作用域取已用分类
func InventoryKnownCategoriesScoped(scope DataScope) ([]string, error) {
	var rows []string
	where, args := inventoryItemScopeWhere(scope)
	err := db.Model(&entity.InventoryItemORM{}).
		Where(where, args...).
		Where("category_path != '' AND category_path IS NOT NULL").
		Distinct().Pluck("category_path", &rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLotListByItem 某物品的全部批次（含已消耗/已借出），新→旧
func InventoryLotListByItem(itemId uint32) ([]*entity.InventoryLotORM, error) {
	var rows []*entity.InventoryLotORM
	err := db.Where("item_id = ?", itemId).Order("id DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryLedgerListByItem 某物品的最近流水
func InventoryLedgerListByItem(itemId uint32, limit int) ([]*entity.InventoryLedgerORM, error) {
	if limit <= 0 {
		limit = 50
	}
	var rows []*entity.InventoryLedgerORM
	err := db.Where("item_id = ?", itemId).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// InventoryItemUpdate 更新物品档案（只改传入的列）
func InventoryItemUpdate(id uint32, userId string, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return db.Model(&entity.InventoryItemORM{}).Where("id = ? AND user_id = ?", id, userId).
		Updates(fields).Error
}

// InventoryItemDelete 删除物品档案
func InventoryItemDelete(id uint32, userId string) error {
	return db.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.InventoryItemORM{}).Error
}

// InventoryLotDeleteByItem 删除该物品的全部批次
func InventoryLotDeleteByItem(itemId uint32) error {
	return db.Where("item_id = ?", itemId).Delete(&entity.InventoryLotORM{}).Error
}

// InventoryLedgerDeleteByItem 删除该物品的流水（硬删除语义，与其它业务表一致）
func InventoryLedgerDeleteByItem(itemId uint32) error {
	return db.Where("item_id = ?", itemId).Delete(&entity.InventoryLedgerORM{}).Error
}

// InventoryLotSetStatus 改批次状态（借出/归还/丢弃等）
func InventoryLotSetStatus(id uint32, status, note string) error {
	fields := map[string]any{"status": status}
	if note != "" {
		fields["note"] = note
	}
	return db.Model(&entity.InventoryLotORM{}).Where("id = ?", id).Updates(fields).Error
}

// InventoryActiveLotSum 某物品的可用总量
func InventoryActiveLotSum(itemId uint32) (float64, error) {
	var sum float64
	err := db.Model(&entity.InventoryLotORM{}).
		Where("item_id = ? AND status IN ('active','in_use','laundry')", itemId).
		Select("COALESCE(SUM(qty),0)").Scan(&sum).Error
	return sum, err
}

// InventoryLatestOpenLot 最近一个还没有终结的批次（借出/在穿的东西要能操作）
func InventoryLatestOpenLot(itemId uint32) (*entity.InventoryLotORM, error) {
	var row entity.InventoryLotORM
	err := db.Where("item_id = ? AND status NOT IN ('consumed','expired','discarded','donated','lost','retired')", itemId).
		Order("id DESC").First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}
