package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// StockRow 库存聚合行（给 MCP 与将来的前端用）
type StockRow struct {
	ItemId        uint32
	Name          string
	GroupId       uint32 // 0 = 私有物品；>0 = 群组共享
	BaseUnit      string
	CategoryPath  string
	Sensitivity   int32
	Qty           float64
	SoonestExpiry string
	Location      string
	ExpiresInDays int // -1 = 无到期日
}

// ConsumedLot 被扣减的批次
type ConsumedLot struct {
	LotId     uint32
	Qty       float64
	ExpiresAt string
}

// ConsumeResult 一次消耗的结果
type ConsumeResult struct {
	ItemId    uint32
	ItemName  string
	Unit      string
	Consumed  float64
	Remaining float64
	Lots      []ConsumedLot
}

// dayOf 统一成 YYYY-MM-DD
func dayOf(raw string) string {
	if raw == "" {
		return ""
	}
	if len(raw) >= 10 {
		return raw[:10]
	}
	return raw
}

// InventoryStockFromReceipt 把一张单据的行项目转成库存批次。
//
// 一句「买了挂面」在记账那边只是一行金额，在库存这边是一个批次——
// 两边共用同一张单据，所以入库不需要再录一次。
func InventoryStockFromReceipt(ctx context.Context, userId string, receiptId uint32) (int, *models.Err) {
	return InventoryStockFromReceiptInGroup(ctx, userId, receiptId, 0)
}

// InventoryStockFromReceiptInGroup 同上，但把这次入库的物品记到指定群组（groupID=0 为私有）。
//
// 群组是 2026-12 加的概念：AI/接口得能说清「这袋米是家里共用的」，
// 否则所有东西都会落在创建者私有空间，群组成员在共享范围里永远看不到。
func InventoryStockFromReceiptInGroup(ctx context.Context, userId string, receiptId, groupID uint32) (int, *models.Err) {
	if groupID > 0 {
		if e := requireGroupWriteAccess(userId, groupID, "入库到共享群组"); e != nil {
			return 0, e
		}
	}
	receipt, items, err := db.ReceiptGetById(receiptId, userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, &models.Err{E: errors.New("单据不存在"), C: native.RespCode_NOT_FOUND}
		}
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	acquiredAt := dayOf(receiptOccurredAt(receipt))
	if acquiredAt == "" {
		acquiredAt = time.Now().Format("2006-01-02")
	}
	// 小票图从单据带到物品：用户先传图、后说「登记入库」也能看到图
	receiptImages, _ := db.AttachmentIDsOfReceipt(receiptId)
	if len(receiptImages) == 0 {
		receiptImages = AttachmentIDsFrom(ctx)
	}

	added := 0
	for _, item := range items {
		if item.Phrase == nil || strings.TrimSpace(*item.Phrase) == "" {
			continue
		}
		// 小票上的折扣行、环保袋这类不该入库：数量为 0 的直接跳过
		qty := 1.0
		if item.Qty != nil && *item.Qty > 0 {
			qty = *item.Qty
		}
		name := strings.TrimSpace(*item.Phrase)
		unit := "件"
		if item.Unit != nil && *item.Unit != "" {
			unit = *item.Unit
		}

		invItem, err := InventoryEnsureItemInGroup(ctx, userId, name, unit, groupID)
		if err != nil {
			return added, err
		}
		// 采购凭证挂到入库的每件物品上（没有封面时第一张当封面）
		if invItem.Id != nil {
			attachImagesToInventoryItem(*invItem.Id, receiptImages)
			attachImagesToNewInventoryItem(ctx, *invItem.Id)
		}

		lot := &entity.InventoryLotORM{
			UserId:     &userId,
			ItemId:     invItem.Id,
			Qty:        &qty,
			InitialQty: &qty,
			Unit:       &unit,
			Status:     strPtrValue("active"),
			AcquiredAt: &acquiredAt,
			ReceiptId:  &receiptId,
			LineItemId: item.Id,
		}
		if invItem.DefaultLocation != nil && *invItem.DefaultLocation != "" {
			lot.LocationPath = invItem.DefaultLocation
		}
		if err := db.InventoryLotCreate(lot); err != nil {
			return added, &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		_ = db.InventoryLedgerAppend(&entity.InventoryLedgerORM{
			UserId:     &userId,
			ItemId:     invItem.Id,
			LotId:      lot.Id,
			Delta:      &qty,
			Unit:       &unit,
			Action:     strPtrValue("purchase"),
			Actor:      strPtrValue("ai"),
			OccurredAt: &acquiredAt,
		})
		added++
	}
	return added, nil
}

// InventoryEnsureItem 按名字找物品，没有就建一个（私有）
func InventoryEnsureItem(ctx context.Context, userId, name, unit string) (*entity.InventoryItemORM, *models.Err) {
	return InventoryEnsureItemInGroup(ctx, userId, name, unit, 0)
}

// InventoryEnsureItemInGroup 按名字在指定作用域里找物品，没有就建到该群组（groupID=0 为私有）。
//
// 同名物品在私有和群组里可能各有一份（自己的雨伞 vs 家里共用的雨伞），
// 所以查找必须限定作用域，不能跨范围复用。
func InventoryEnsureItemInGroup(ctx context.Context, userId, name, unit string, groupID uint32) (*entity.InventoryItemORM, *models.Err) {
	scope := db.PrivateScope(userId)
	if groupID > 0 {
		scope = db.GroupScope(groupID)
	}
	if existing, err := db.InventoryItemGetByNameScoped(scope, name); err == nil {
		return existing, nil
	}
	baseUnit := unit
	if baseUnit == "" {
		baseUnit = "件"
	}
	sensitivity := int32(0)
	row := &entity.InventoryItemORM{
		UserId:       &userId,
		Name:         &name,
		BaseUnit:     &baseUnit,
		CategoryPath: strPtrValue(inferInventoryCategory(name)),
		Sensitivity:  &sensitivity,
	}
	if groupID > 0 {
		row.GroupId = &groupID
	}
	if err := db.InventoryItemCreate(row); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	// 新建物品时把图挂上（本轮没图就找同一段对话里刚发过、还没归属的图）
	attachImagesToNewInventoryItem(ctx, derefUint32(row.Id))
	return row, nil
}

// InventorySearch 查询库存（按关键字/分类/是否还有货过滤）
func InventorySearch(ctx context.Context, userId, keyword, category string, onlyAvailable bool) ([]StockRow, *models.Err) {
	return InventorySearchAt(ctx, userId, keyword, category, "", onlyAvailable)
}

// InventorySearchAt 同 InventorySearch，额外支持按位置前缀过滤（「冰箱里有什么」）
func InventorySearchAt(ctx context.Context, userId, keyword, category, location string, onlyAvailable bool) ([]StockRow, *models.Err) {
	return InventorySearchScoped(ctx, db.AllScope(userId, groupIdFor(userId)), keyword, category, location, onlyAvailable)
}

// InventorySearchScoped 按作用域搜索库存（AI 默认含群组共享）
func InventorySearchScoped(ctx context.Context, scope db.DataScope, keyword, category, location string, onlyAvailable bool) ([]StockRow, *models.Err) {
	rows, err := db.InventoryStockScoped(scope)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	kw := strings.TrimSpace(keyword)
	cat := strings.TrimSpace(category)
	loc := strings.TrimSpace(location)
	today := time.Now().Format("2006-01-02")

	out := make([]StockRow, 0, len(rows))
	for _, row := range rows {
		if onlyAvailable && row.Qty <= 0 {
			continue
		}
		if kw != "" && !strings.Contains(row.Name, kw) && !strings.Contains(kw, row.Name) {
			continue
		}
		if cat != "" && !strings.HasPrefix(row.CategoryPath, cat) {
			continue
		}
		if loc != "" && !strings.HasPrefix(row.Location, loc) {
			continue
		}
		item := StockRow{
			ItemId:        row.ItemId,
			Name:          row.Name,
			GroupId:       row.GroupId,
			BaseUnit:      row.BaseUnit,
			CategoryPath:  row.CategoryPath,
			Sensitivity:   row.Sensitivity,
			Qty:           row.Qty,
			SoonestExpiry: row.SoonestExpiry,
			Location:      row.Location,
			ExpiresInDays: -1,
		}
		if row.SoonestExpiry != "" {
			if d, err := time.Parse("2006-01-02", row.SoonestExpiry); err == nil {
				if t, err := time.Parse("2006-01-02", today); err == nil {
					item.ExpiresInDays = int(d.Sub(t).Hours() / 24)
				}
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// InventoryFindItem 名字 → 物品（精确 → 别名 → 包含）
func InventoryFindItem(ctx context.Context, userId, name string) (*entity.InventoryItemORM, *models.Err) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, &models.Err{E: errors.New("物品名不能为空"), C: native.RespCode_PARAMS_ERROR}
	}
	scope := db.AllScope(userId, groupIdFor(userId))
	if row, err := db.InventoryItemGetByNameScoped(scope, name); err == nil {
		return row, nil
	}

	all, err := db.InventoryItemListScoped(scope)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	var fuzzy []string
	for _, row := range all {
		if row.Name == nil {
			continue
		}
		if aliasMatch(row.Aliases, name) {
			return row, nil
		}
	}
	for _, row := range all {
		if row.Name == nil {
			continue
		}
		if strings.Contains(*row.Name, name) || strings.Contains(name, *row.Name) {
			fuzzy = append(fuzzy, *row.Name)
			if len(fuzzy) == 1 {
				return row, nil
			}
		}
	}
	if len(fuzzy) > 1 {
		sort.Strings(fuzzy)
		return nil, &models.Err{
			E: fmt.Errorf("「%s」匹配到多个物品：%s，请说完整名字", name, strings.Join(fuzzy, "、")),
			C: native.RespCode_PARAMS_ERROR,
		}
	}
	return nil, &models.Err{
		E: fmt.Errorf("库存里没有「%s」", name),
		C: native.RespCode_NOT_FOUND,
	}
}

// aliasMatch 别名是 JSON 数组文本；解析失败就当没有别名
func aliasMatch(raw *string, name string) bool {
	if raw == nil || *raw == "" {
		return false
	}
	var aliases []string
	if err := json.Unmarshal([]byte(*raw), &aliases); err != nil {
		return false
	}
	for _, alias := range aliases {
		if alias == name {
			return true
		}
	}
	return false
}

// InventoryConsume 消耗库存：先进先出扣批次，写流水。
//
// all=true 时清空该物品所有可用批次（「馒头没了」）。
func InventoryConsume(ctx context.Context, userId, name string, qty float64, all bool) (*ConsumeResult, *models.Err) {
	item, findErr := InventoryFindItem(ctx, userId, name)
	if findErr != nil {
		return nil, findErr
	}
	if _, e := requireItemWrite(userId, *item.Id); e != nil {
		return nil, e
	}
	return consumeItem(userId, item, qty, all, "ai", "")
}

// InventoryConsumeById 按 id/名字消耗（App 与 MCP 共用同一条扣减逻辑）
func InventoryConsumeById(ctx context.Context, userId string, req *native.InventoryConsumeReq) (*native.InventoryConsumeRespData, *models.Err) {
	item, e := InventoryResolveItem(ctx, userId, req.GetItemId(), req.GetName())
	if e != nil {
		return nil, e
	}
	if _, e := requireItemWrite(userId, *item.Id); e != nil {
		return nil, e
	}
	if !req.GetAll() && req.GetQty() <= 0 {
		return nil, &models.Err{E: errors.New("要么传 qty，要么 all=true"), C: native.RespCode_PARAMS_ERROR}
	}
	result, e := consumeItem(userId, item, req.GetQty(), req.GetAll(), "user", req.GetNote())
	if e != nil {
		return nil, e
	}
	zero := result.Remaining <= 0.0001
	return &native.InventoryConsumeRespData{
		ItemId: &result.ItemId, Name: &result.ItemName, Consumed: &result.Consumed,
		Remaining: &result.Remaining, Unit: &result.Unit, NowZero: &zero,
	}, nil
}

// consumeItem 真正的扣减：按到期日先进先出，逐批改余量并记流水
func consumeItem(userId string, item *entity.InventoryItemORM, qty float64, all bool, actor, note string) (*ConsumeResult, *models.Err) {
	itemName := ""
	if item.Name != nil {
		itemName = *item.Name
	}
	lots, err := db.InventoryActiveLots(*item.Id)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	unit := ""
	if item.BaseUnit != nil {
		unit = *item.BaseUnit
	}

	result := &ConsumeResult{ItemId: *item.Id, ItemName: itemName, Unit: unit}
	today := time.Now().Format("2006-01-02")

	for _, lot := range lots {
		if lot.Qty == nil || *lot.Qty <= 0 {
			continue
		}
		available := *lot.Qty
		take := available
		if !all {
			need := qty - result.Consumed
			if need <= 0 {
				break
			}
			if take > need {
				take = need
			}
		}

		remaining := available - take
		status := "active"
		if remaining <= 0.0001 {
			remaining = 0
			status = "consumed"
		}
		if err := db.InventoryLotSetQty(*lot.Id, remaining, status); err != nil {
			return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		if e := appendLedger(derefStr(item.UserId), *item.Id, *lot.Id, -take, unit, "consume", actor, today, note); e != nil {
			return nil, e
		}

		expires := ""
		if lot.ExpiresAt != nil {
			expires = *lot.ExpiresAt
		}
		result.Lots = append(result.Lots, ConsumedLot{LotId: *lot.Id, Qty: take, ExpiresAt: expires})
		result.Consumed += take
	}

	// 剩余量按物品聚合重新算：all=true 时也要给出「现在是 0」
	if sum, err := db.InventoryActiveLotSum(*item.Id); err == nil {
		result.Remaining = sum
	}
	return result, nil
}

// InventoryExpiring 在 days 天内到期的批次（本人私有 + 群组共享）
func InventoryExpiring(ctx context.Context, userId string, days int) ([]StockRow, *models.Err) {
	return InventoryExpiringScoped(ctx, db.AllScope(userId, groupIdFor(userId)), days)
}

// InventoryExpiringScoped 按作用域取临期批次
func InventoryExpiringScoped(ctx context.Context, scope db.DataScope, days int) ([]StockRow, *models.Err) {
	if days <= 0 {
		days = 7
	}
	before := time.Now().AddDate(0, 0, days).Format("2006-01-02")
	lots, err := db.InventoryLotsExpiringScoped(scope, before)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	seen := map[uint32]bool{}
	out := make([]StockRow, 0, len(lots))
	for _, lot := range lots {
		if lot.ItemId == nil || seen[*lot.ItemId] {
			continue
		}
		item, err := db.InventoryItemGetByIdAny(*lot.ItemId)
		if err != nil || item.Name == nil {
			continue
		}
		seen[*lot.ItemId] = true
		row := StockRow{
			ItemId:        *lot.ItemId,
			Name:          *item.Name,
			Qty:           lotQty(lot),
			SoonestExpiry: lotExpiresAt(lot),
			ExpiresInDays: -1,
		}
		if item.BaseUnit != nil {
			row.BaseUnit = *item.BaseUnit
		}
		if lot.LocationPath != nil {
			row.Location = *lot.LocationPath
		}
		// 用「日期差」而不是 time.Until：同一天在 search 和 expiring 里必须给出同一个数字
		if d, err := time.Parse("2006-01-02", lotExpiresAt(lot)); err == nil {
			today, _ := time.Parse("2006-01-02", time.Now().Format("2006-01-02"))
			row.ExpiresInDays = int(d.Sub(today).Hours() / 24)
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SoonestExpiry < out[j].SoonestExpiry })
	return out, nil
}

func strPtrValue(s string) *string { return &s }

func lotQty(lot *entity.InventoryLotORM) float64 {
	if lot == nil || lot.Qty == nil {
		return 0
	}
	return *lot.Qty
}

func lotExpiresAt(lot *entity.InventoryLotORM) string {
	if lot == nil || lot.ExpiresAt == nil {
		return ""
	}
	return *lot.ExpiresAt
}

// ExpiryResult 设置到期日的结果
type ExpiryResult struct {
	ItemId    uint32
	ItemName  string
	LotId     uint32
	ExpiresAt string
}

// InventorySetExpiry 给某物品的一个批次设到期日。
//
// 不指定 lotId 时作用于最新的可用批次——用户说「这袋米 6 个月后过期」，
// 指的通常是刚买的那袋。
func InventorySetExpiry(ctx context.Context, userId, name, expiresAt string, lotId uint32) (*ExpiryResult, *models.Err) {
	item, findErr := InventoryFindItem(ctx, userId, name)
	if findErr != nil {
		return nil, findErr
	}
	itemName := ""
	if item.Name != nil {
		itemName = *item.Name
	}

	lot, err := pickLot(derefStr(item.UserId), *item.Id, lotId)
	if err != nil {
		return nil, err
	}
	if err := db.InventoryLotSetExpiry(*lot.Id, expiresAt); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return &ExpiryResult{
		ItemId:    *item.Id,
		ItemName:  itemName,
		LotId:     *lot.Id,
		ExpiresAt: expiresAt,
	}, nil
}

// MoveResult 换位置的结果
type MoveResult struct {
	ItemId   uint32
	ItemName string
	LotId    uint32
	Location string
}

// InventoryMove 把物品（最新批次）挪到新位置，并记住它的默认位置，
// 这样下次买同样的东西会直接落在同一个柜子。
func InventoryMove(ctx context.Context, userId, name, location string, lotId uint32) (*MoveResult, *models.Err) {
	item, findErr := InventoryFindItem(ctx, userId, name)
	if findErr != nil {
		return nil, findErr
	}
	itemName := ""
	if item.Name != nil {
		itemName = *item.Name
	}

	lot, err := pickLot(derefStr(item.UserId), *item.Id, lotId)
	if err != nil {
		return nil, err
	}
	if err := db.InventoryLotSetLocation(*lot.Id, location); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	_ = db.InventoryItemSetDefaultLocation(*item.Id, location)

	return &MoveResult{
		ItemId:   *item.Id,
		ItemName: itemName,
		LotId:    *lot.Id,
		Location: location,
	}, nil
}

// pickLot 选批次：给了 lotId 就校验归属，否则取最新的可用批次
func pickLot(userId string, itemId, lotId uint32) (*entity.InventoryLotORM, *models.Err) {
	if lotId > 0 {
		lot, err := db.InventoryLotGetById(lotId, userId)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, &models.Err{E: errors.New("批次不存在"), C: native.RespCode_NOT_FOUND}
			}
			return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		if lot.ItemId == nil || *lot.ItemId != itemId {
			return nil, &models.Err{E: errors.New("这个批次不属于该物品"), C: native.RespCode_PARAMS_ERROR}
		}
		return lot, nil
	}

	lot, err := db.InventoryLatestActiveLot(itemId)
	if err == nil {
		return lot, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	// 没有 active 批次时退到最近一个非终态批次：借出的东西要能「归还」
	lot, err = db.InventoryLatestOpenLot(itemId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("该物品还没有可用批次"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return lot, nil
}

// InventoryVocabulary 已有位置与分类：给模型当"可用取值表"，避免同一个柜子写出两种叫法
func InventoryVocabulary(ctx context.Context, userId string, req *native.InventoryVocabularyReq) (locations []string, categories []string, e *models.Err) {
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return nil, nil, e
	}
	locs, err := db.InventoryKnownLocationsScoped(scope)
	if err != nil {
		return nil, nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	cats, err := db.InventoryKnownCategoriesScoped(scope)
	if err != nil {
		return nil, nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	sort.Strings(locs)
	sort.Strings(cats)
	return locs, cats, nil
}

// InventorySetExpiryById 按 id/名字设置到期日（RPC 入口）
func InventorySetExpiryById(ctx context.Context, userId string, req *native.InventorySetExpiryReq) (*native.InventorySetExpiryRespData, *models.Err) {
	item, e := InventoryResolveItem(ctx, userId, req.GetItemId(), req.GetName())
	if e != nil {
		return nil, e
	}
	result, e := InventorySetExpiry(ctx, userId, itemNameOf(item), req.GetExpiresAt(), req.GetLotId())
	if e != nil {
		return nil, e
	}
	return &native.InventorySetExpiryRespData{
		ItemId: &result.ItemId, Name: &result.ItemName, LotId: &result.LotId, ExpiresAt: &result.ExpiresAt,
	}, nil
}

// InventoryMoveById 按 id/名字换位置（RPC 入口）
func InventoryMoveById(ctx context.Context, userId string, req *native.InventoryMoveReq) (*native.InventoryMoveRespData, *models.Err) {
	item, e := InventoryResolveItem(ctx, userId, req.GetItemId(), req.GetName())
	if e != nil {
		return nil, e
	}
	result, e := InventoryMove(ctx, userId, itemNameOf(item), req.GetLocationPath(), req.GetLotId())
	if e != nil {
		return nil, e
	}
	return &native.InventoryMoveRespData{
		ItemId: &result.ItemId, Name: &result.ItemName, LotId: &result.LotId, LocationPath: &result.Location,
	}, nil
}

// itemNameOf 取物品显示名（指针字段统一解包）
func itemNameOf(item *entity.InventoryItemORM) string {
	if item == nil || item.Name == nil {
		return ""
	}
	return *item.Name
}
