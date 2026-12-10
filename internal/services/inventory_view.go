package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// 库存「还在家里」的状态：衣物在穿/待洗依然算自有物品，借出/退役/丢弃才不算。
// 各处聚合必须用同一份状态集合，否则列表与详情会对不上。
var inStockStatuses = []string{"active", "in_use", "laundry"}

// lotStates 合法的批次状态
var lotStates = map[string]bool{
	"active": true, "in_use": true, "laundry": true, "lent": true,
	"retired": true, "lost": true, "discarded": true, "donated": true,
	"consumed": true, "expired": true,
}

// terminalStates 一旦进入就代表东西不在家了：落库时把余量清零并记一笔负流水
var terminalStates = map[string]bool{
	"consumed": true, "expired": true, "discarded": true,
	"donated": true, "lost": true, "retired": true,
}

// aliasList 别名以 JSON 数组文本存储，解析失败就当没有别名
func aliasList(raw *string) []string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	var aliases []string
	if err := json.Unmarshal([]byte(*raw), &aliases); err != nil {
		return nil
	}
	return aliases
}

// aliasJSON 别名 → JSON 数组文本
func aliasJSON(aliases []string) string {
	clean := make([]string, 0, len(aliases))
	for _, alias := range aliases {
		if v := strings.TrimSpace(alias); v != "" {
			clean = append(clean, v)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return ""
	}
	return string(raw)
}

// inventoryErr 把 DAO 错误转成带响应码的业务错误
func inventoryErr(err error) *models.Err {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &models.Err{E: errors.New("库存里没有这个物品"), C: native.RespCode_NOT_FOUND}
	}
	return &models.Err{E: err, C: native.RespCode_DB_ERROR}
}

// dayDiff 两个 YYYY-MM-DD 之间的整天差；无日期返回 -1
func dayDiff(raw string) int32 {
	if len(raw) < 10 {
		return -1
	}
	day, err := time.Parse("2006-01-02", raw[:10])
	if err != nil {
		return -1
	}
	today, err := time.Parse("2006-01-02", time.Now().Format("2006-01-02"))
	if err != nil {
		return -1
	}
	return int32(day.Sub(today).Hours() / 24)
}

// inventoryItemAccessOf 取物品并计算当前用户权限
//
// 创建者可读写可管理；群组成员按权限读写，不能改资料/删除/切换归属。
func inventoryItemAccessOf(userId string, itemId uint32) (*entity.InventoryItemORM, bool, bool, *models.Err) {
	item, err := db.InventoryItemGetByIdAny(itemId)
	if err != nil {
		return nil, false, false, inventoryErr(err)
	}
	if item.UserId != nil && *item.UserId == userId {
		return item, true, true, nil
	}
	access, aerr := GroupAccessFor(userId, derefUint32(item.GroupId))
	if aerr != nil {
		return nil, false, false, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	if item.GroupId != nil && *item.GroupId > 0 && access != nil {
		return item, access.CanWrite(), false, nil
	}
	return nil, false, false, &models.Err{E: errors.New("没有权限操作这个物品"), C: native.RespCode_PERMISSION_DENIED}
}

// requireItemWrite 共享物品只有写权限成员能操作
func requireItemWrite(userId string, itemId uint32) (*entity.InventoryItemORM, *models.Err) {
	item, canWrite, _, e := inventoryItemAccessOf(userId, itemId)
	if e != nil {
		return nil, e
	}
	if !canWrite {
		return nil, &models.Err{E: errors.New("这个物品对你是只读共享，不能操作"), C: native.RespCode_PERMISSION_DENIED}
	}
	return item, nil
}

// InventoryResolveItem 按 id 或名字定位物品（本人私有 + 群组共享）
func InventoryResolveItem(ctx context.Context, userId string, itemId uint32, name string) (*entity.InventoryItemORM, *models.Err) {
	if itemId > 0 {
		item, _, _, e := inventoryItemAccessOf(userId, itemId)
		return item, e
	}
	return InventoryFindItem(ctx, userId, name)
}

// itemView 由聚合行构造展示结构（含当前用户权限）
func itemView(row db.InventoryStockRow, userId string, access *GroupAccess, names map[string]string) *native.InventoryItemView {
	expiresIn := dayDiff(row.SoonestExpiry)
	qty := row.Qty
	lotCount := int32(row.LotCount)
	canManage := row.UserId == userId
	canWrite := canManage || (row.GroupId > 0 && access != nil && access.CanWrite())
	view := &native.InventoryItemView{
		Id:                &row.ItemId,
		Name:              strPtrValue(row.Name),
		CategoryPath:      strPtrValue(row.CategoryPath),
		BaseUnit:          strPtrValue(row.BaseUnit),
		Sensitivity:       &row.Sensitivity,
		DefaultLocation:   strPtrValue(row.Location),
		Qty:               &qty,
		SoonestExpiry:     strPtrValue(row.SoonestExpiry),
		ExpiresInDays:     &expiresIn,
		LotCount:          &lotCount,
		Zero:              boolPtr(qty <= 0.0001),
		CoverAttachmentId: &row.CoverId,
		GroupId:           &row.GroupId,
		OwnerUserId:       &row.UserId,
		CanWrite:          &canWrite,
		CanManage:         &canManage,
	}
	if name, ok := names[row.UserId]; ok && name != "" {
		view.OwnerName = &name
	}
	return view
}

// inventoryOwnerNames 批量取物品创建者昵称（共享物品展示「谁的」）
func inventoryOwnerNames(rows []db.InventoryStockRow) map[string]string {
	seen := map[string]bool{}
	ids := make([]uint32, 0, len(rows))
	for _, row := range rows {
		if row.UserId == "" || seen[row.UserId] {
			continue
		}
		seen[row.UserId] = true
		if id, err := strconv.ParseUint(row.UserId, 10, 32); err == nil {
			ids = append(ids, uint32(id))
		}
	}
	users, err := db.UsersByIds(ids)
	if err != nil {
		return nil
	}
	names := make(map[string]string, len(users))
	for _, u := range users {
		name := derefStr(u.Nickname)
		if name == "" {
			name = derefStr(u.Username)
		}
		names[strconv.FormatUint(uint64(derefUint32(u.Id)), 10)] = name
	}
	return names
}

func boolPtr(v bool) *bool { return &v }

// InventoryListView 库存列表（关键字/分类/位置/临期过滤 + 分页）
func InventoryListView(ctx context.Context, userId string, req *native.InventoryListReq) ([]*native.InventoryItemView, int32, *models.Err) {
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return nil, 0, e
	}
	rows, err := db.InventoryStockScoped(scope)
	if err != nil {
		return nil, 0, inventoryErr(err)
	}
	accesses, aerr := GroupAccessMap(userId)
	if aerr != nil {
		return nil, 0, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	ownerNames := inventoryOwnerNames(rows)

	keyword := strings.TrimSpace(req.GetKeyword())
	category := strings.TrimSpace(req.GetCategoryPath())
	location := strings.TrimSpace(req.GetLocationPath())
	// 已用完的物品默认不返回：列表页不该被空壳占满。调用方要全量时显式传 false。
	onlyAvailable := true
	if req.OnlyAvailable != nil {
		onlyAvailable = req.GetOnlyAvailable()
	}
	expiringDays := int(req.GetExpiringDays())

	// 别名搜索：关键字命中别名也算
	aliases := map[uint32][]string{}
	if keyword != "" {
		items, err := db.InventoryItemListScoped(scope)
		if err != nil {
			return nil, 0, inventoryErr(err)
		}
		for _, item := range items {
			if item.Id != nil {
				aliases[*item.Id] = aliasList(item.Aliases)
			}
		}
	}

	filtered := make([]*native.InventoryItemView, 0, len(rows))
	for _, row := range rows {
		if onlyAvailable && row.Qty <= 0 {
			continue
		}
		if !matchKeyword(row, keyword, aliases[row.ItemId]) {
			continue
		}
		if category != "" && !strings.HasPrefix(row.CategoryPath, category) {
			continue
		}
		if location != "" && !strings.HasPrefix(row.Location, location) {
			continue
		}
		view := itemView(row, userId, accesses[row.GroupId], ownerNames)
		// 已过期的东西也要出现在临期列表里（而且排最前）：用户最需要处理的就是它
		if expiringDays > 0 {
			days := view.GetExpiresInDays()
			if days > int32(expiringDays) {
				continue
			}
		}
		filtered = append(filtered, view)
	}

	// 临期优先，其次按名字
	sort.SliceStable(filtered, func(i, j int) bool {
		if expiringDays > 0 {
			return filtered[i].GetExpiresInDays() < filtered[j].GetExpiresInDays()
		}
		return filtered[i].GetName() < filtered[j].GetName()
	})

	total := int32(len(filtered))
	page, pageSize := req.GetPage(), req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 200
	}
	if page <= 0 {
		page = 1
	}
	start := int(page-1) * int(pageSize)
	if start >= len(filtered) {
		return []*native.InventoryItemView{}, total, nil
	}
	end := start + int(pageSize)
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], total, nil
}

// matchKeyword 关键字命中名字或别名
func matchKeyword(row db.InventoryStockRow, keyword string, aliases []string) bool {
	if keyword == "" {
		return true
	}
	if strings.Contains(row.Name, keyword) || strings.Contains(keyword, row.Name) {
		return true
	}
	for _, alias := range aliases {
		if strings.Contains(alias, keyword) {
			return true
		}
	}
	return false
}

// InventoryGetView 单物品详情：档案 + 批次 + 流水
func InventoryGetView(ctx context.Context, userId string, req *native.InventoryGetReq) (*native.InventoryGetRespData, *models.Err) {
	item, e := InventoryResolveItem(ctx, userId, req.GetId(), req.GetName())
	if e != nil {
		return nil, e
	}

	qty, err := db.InventoryActiveLotSum(*item.Id)
	if err != nil {
		return nil, inventoryErr(err)
	}
	loc := ""
	if item.DefaultLocation != nil {
		loc = *item.DefaultLocation
	}
	baseUnit := ""
	if item.BaseUnit != nil {
		baseUnit = *item.BaseUnit
	}
	category := ""
	if item.CategoryPath != nil {
		category = *item.CategoryPath
	}
	sensitivity := int32(0)
	if item.Sensitivity != nil {
		sensitivity = *item.Sensitivity
	}
	name := ""
	if item.Name != nil {
		name = *item.Name
	}
	zero := qty <= 0.0001
	_, canWrite, canManage, perr := inventoryItemAccessOf(userId, *item.Id)
	if perr != nil {
		return nil, perr
	}
	view := &native.InventoryItemView{
		Id: item.Id, Name: &name, Aliases: aliasList(item.Aliases),
		CategoryPath: &category, BaseUnit: &baseUnit, Sensitivity: &sensitivity,
		DefaultLocation: &loc, Qty: &qty, Zero: &zero,
		GroupId: item.GroupId, OwnerUserId: item.UserId,
		CanWrite: &canWrite, CanManage: &canManage,
	}
	if item.UserId != nil {
		if id, err := strconv.ParseUint(*item.UserId, 10, 32); err == nil {
			if owner, err := db.UserGetById(uint32(id)); err == nil {
				ownerName := derefStr(owner.Nickname)
				if ownerName == "" {
					ownerName = derefStr(owner.Username)
				}
				view.OwnerName = &ownerName
			}
		}
	}

	lots, err := db.InventoryLotListByItem(*item.Id)
	if err != nil {
		return nil, inventoryErr(err)
	}
	data := &native.InventoryGetRespData{Item: view}
	soonest := ""
	var soonestDays int32 = -1
	for _, lot := range lots {
		lotView := lotToView(lot)
		if inStock(lotView.GetStatus()) && qty > 0 && lotView.GetExpiresInDays() >= 0 {
			if soonest == "" || lotView.GetExpiresAt() < soonest {
				soonest = lotView.GetExpiresAt()
				soonestDays = lotView.GetExpiresInDays()
			}
		}
		if inStock(lotView.GetStatus()) {
			view.LotCount = int32Ptr(view.GetLotCount() + 1)
		}
		data.Lots = append(data.Lots, lotView)
	}
	view.SoonestExpiry = &soonest
	view.ExpiresInDays = &soonestDays

	ledger, err := db.InventoryLedgerListByItem(*item.Id, 100)
	if err != nil {
		return nil, inventoryErr(err)
	}
	for _, entry := range ledger {
		data.Ledger = append(data.Ledger, ledgerToView(entry))
	}
	data.Attachments = AgentInventoryAttachments(*item.Id)
	if item.CoverAttachmentId != nil {
		view.CoverAttachmentId = item.CoverAttachmentId
	}
	return data, nil
}

func int32Ptr(v int32) *int32 { return &v }

func lotToView(lot *entity.InventoryLotORM) *native.InventoryLotView {
	view := &native.InventoryLotView{Id: lot.Id}
	if lot.Qty != nil {
		view.Qty = lot.Qty
	}
	if lot.InitialQty != nil {
		view.InitialQty = lot.InitialQty
	}
	if lot.Unit != nil {
		view.Unit = lot.Unit
	}
	if lot.LocationPath != nil {
		view.LocationPath = lot.LocationPath
	}
	if lot.ExpiresAt != nil {
		view.ExpiresAt = lot.ExpiresAt
		days := dayDiff(*lot.ExpiresAt)
		view.ExpiresInDays = &days
	}
	if lot.Status != nil {
		view.Status = lot.Status
	}
	if lot.AcquiredAt != nil {
		view.AcquiredAt = lot.AcquiredAt
	}
	if lot.Note != nil {
		view.Note = lot.Note
	}
	if lot.ReceiptId != nil {
		view.ReceiptId = lot.ReceiptId
	}
	return view
}

func ledgerToView(entry *entity.InventoryLedgerORM) *native.InventoryLedgerView {
	view := &native.InventoryLedgerView{Id: entry.Id}
	if entry.Action != nil {
		view.Action = entry.Action
	}
	if entry.Delta != nil {
		view.Delta = entry.Delta
	}
	if entry.Unit != nil {
		view.Unit = entry.Unit
	}
	if entry.Actor != nil {
		view.Actor = entry.Actor
	}
	if entry.OccurredAt != nil {
		view.OccurredAt = entry.OccurredAt
	}
	if entry.Note != nil {
		view.Note = entry.Note
	}
	return view
}

// InventoryCreateItem 新建物品（数量 > 0 时同时建一个批次并记流水）
func InventoryCreateItem(ctx context.Context, userId string, req *native.InventoryCreateReq) (*native.InventoryCreateRespData, *models.Err) {
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, &models.Err{E: errors.New("物品名不能为空"), C: native.RespCode_PARAMS_ERROR}
	}
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	if scope.IsGroup() {
		access, aerr := mustGroupFor(userId, scope.GroupId)
		if aerr != nil {
			return nil, aerr
		}
		if !access.CanWrite() {
			return nil, &models.Err{E: errors.New("你在群组里是只读权限，不能新建共享物品"), C: native.RespCode_PERMISSION_DENIED}
		}
	}
	if _, err := db.InventoryItemGetByNameScoped(scope, name); err == nil {
		return nil, &models.Err{E: fmt.Errorf("「%s」已经在库存里了", name), C: native.RespCode_PARAMS_ERROR}
	}

	baseUnit := strings.TrimSpace(req.GetBaseUnit())
	if baseUnit == "" {
		baseUnit = "件"
	}
	aliases := aliasJSON(req.GetAliases())
	category := strings.TrimSpace(req.GetCategoryPath())
	if category == "" {
		category = inferInventoryCategory(name)
	}
	location := strings.TrimSpace(req.GetLocationPath())
	sensitivity := req.GetSensitivity()
	row := &entity.InventoryItemORM{
		UserId: &userId, Name: &name, Aliases: &aliases, CategoryPath: &category,
		BaseUnit: &baseUnit, Sensitivity: &sensitivity,
	}
	if scope.IsGroup() {
		groupId := scope.GroupId
		row.GroupId = &groupId
	}
	if location != "" {
		row.DefaultLocation = &location
	}
	if err := db.InventoryItemCreate(row); err != nil {
		return nil, inventoryErr(err)
	}
	// AI 一轮对话里的小票图：挂到物品上，第一张当封面
	attachImagesToNewInventoryItem(ctx, *row.Id)

	data := &native.InventoryCreateRespData{ItemId: row.Id}
	qty := req.GetQty()
	if qty <= 0 {
		return data, nil
	}

	unit := strings.TrimSpace(req.GetUnit())
	if unit == "" {
		unit = baseUnit
	}
	acquiredAt := strings.TrimSpace(req.GetAcquiredAt())
	if acquiredAt == "" {
		acquiredAt = time.Now().Format("2006-01-02")
	}
	var expiresAt *string
	if v := strings.TrimSpace(req.GetExpiresAt()); v != "" {
		expiresAt = &v
	}
	lot := &entity.InventoryLotORM{
		UserId: &userId, ItemId: row.Id, Qty: &qty, InitialQty: &qty,
		Unit: &unit, Status: strPtrValue("active"), AcquiredAt: &acquiredAt,
		ExpiresAt: expiresAt,
	}
	if location != "" {
		lot.LocationPath = &location
	}
	if note := strings.TrimSpace(req.GetNote()); note != "" {
		lot.Note = &note
	}
	if err := db.InventoryLotCreate(lot); err != nil {
		return nil, inventoryErr(err)
	}
	if e := appendLedger(userId, *row.Id, *lot.Id, qty, unit, "purchase", "user", acquiredAt, req.GetNote()); e != nil {
		return nil, e
	}
	data.LotId = lot.Id
	return data, nil
}

// appendLedger 写一条库存流水（库存的唯一事实来源）
func appendLedger(userId string, itemId, lotId uint32, delta float64, unit, action, actor, occurredAt, note string) *models.Err {
	if occurredAt == "" {
		occurredAt = time.Now().Format("2006-01-02")
	}
	entry := &entity.InventoryLedgerORM{
		UserId: &userId, ItemId: &itemId, Delta: &delta, Unit: &unit,
		Action: &action, Actor: &actor, OccurredAt: &occurredAt,
	}
	if lotId > 0 {
		entry.LotId = &lotId
	}
	if note != "" {
		entry.Note = &note
	}
	if err := db.InventoryLedgerAppend(entry); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// InventoryUpdateItem 修改档案（不动数量；改名会与已有物品去重）
func InventoryUpdateItem(ctx context.Context, userId string, req *native.InventoryUpdateReq) *models.Err {
	id := req.GetId()
	if id == 0 {
		return &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}
	item, _, canManage, e := inventoryItemAccessOf(userId, id)
	if e != nil {
		return e
	}
	if !canManage {
		return &models.Err{E: errors.New("只有物品创建者可以改资料"), C: native.RespCode_PERMISSION_DENIED}
	}
	fields := map[string]any{}
	if name := strings.TrimSpace(req.GetName()); name != "" {
		sameScope := db.PrivateScope(userId)
		if groupIdOfInventoryItem(item) > 0 {
			sameScope = db.GroupScope(groupIdOfInventoryItem(item))
		}
		if other, err := db.InventoryItemGetByNameScoped(sameScope, name); err == nil && other.Id != nil && *other.Id != id {
			return &models.Err{E: fmt.Errorf("「%s」已经在库存里了", name), C: native.RespCode_PARAMS_ERROR}
		}
		fields["name"] = name
	}
	if len(req.GetAliases()) > 0 {
		fields["aliases"] = aliasJSON(req.GetAliases())
	}
	if category := strings.TrimSpace(req.GetCategoryPath()); category != "" {
		fields["category_path"] = category
	}
	if baseUnit := strings.TrimSpace(req.GetBaseUnit()); baseUnit != "" {
		fields["base_unit"] = baseUnit
	}
	if req.Sensitivity != nil {
		fields["sensitivity"] = req.GetSensitivity()
	}
	if location := strings.TrimSpace(req.GetDefaultLocation()); location != "" {
		fields["default_location"] = location
	}
	if err := db.InventoryItemUpdate(id, userId, fields); err != nil {
		return inventoryErr(err)
	}
	if e := inventoryItemUpdateScope(userId, item, req); e != nil {
		return e
	}
	return nil
}

// groupIdOfInventoryItem 物品的群组 ID（0 = 私有）
func groupIdOfInventoryItem(item *entity.InventoryItemORM) uint32 {
	if item == nil || item.GroupId == nil {
		return 0
	}
	return *item.GroupId
}

// inventoryItemUpdateScope 切换物品归属（仅创建者；共享需要群组写权限）
func inventoryItemUpdateScope(userId string, item *entity.InventoryItemORM, req *native.InventoryUpdateReq) *models.Err {
	if req.Scope == nil || req.GetScope() == native.DataScope_DATA_SCOPE_UNSPECIFIED {
		return nil
	}
	current := groupIdOfInventoryItem(item)
	switch req.GetScope() {
	case native.DataScope_DATA_SCOPE_PRIVATE:
		if current == 0 {
			return nil
		}
		if err := db.InventoryItemSetGroup(*item.Id, 0); err != nil {
			return inventoryErr(err)
		}
	case native.DataScope_DATA_SCOPE_GROUP:
		access, e := mustGroupFor(userId, req.GetGroupId())
		if e != nil {
			return e
		}
		if !access.CanWrite() {
			return &models.Err{E: errors.New("你在群组里是只读权限"), C: native.RespCode_PERMISSION_DENIED}
		}
		if current == access.GroupId {
			return nil
		}
		if err := db.InventoryItemSetGroup(*item.Id, access.GroupId); err != nil {
			return inventoryErr(err)
		}
	default:
		return &models.Err{E: errors.New("归属只能选私有或群组共享"), C: native.RespCode_PARAMS_ERROR}
	}
	return nil
}

// InventoryDeleteItem 删除物品及其批次、流水（硬删除，与项目其它业务表一致）
func InventoryDeleteItem(ctx context.Context, userId string, req *native.InventoryDeleteReq) *models.Err {
	if req.GetId() == 0 {
		return &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}
	_, _, canManage, e := inventoryItemAccessOf(userId, req.GetId())
	if e != nil {
		return e
	}
	if !canManage {
		return &models.Err{E: errors.New("只有物品创建者可以删除"), C: native.RespCode_PERMISSION_DENIED}
	}
	if err := db.InventoryLotDeleteByItem(req.GetId()); err != nil {
		return inventoryErr(err)
	}
	if err := db.InventoryLedgerDeleteByItem(req.GetId()); err != nil {
		return inventoryErr(err)
	}
	if err := db.InventoryItemDelete(req.GetId(), userId); err != nil {
		return inventoryErr(err)
	}
	return nil
}

// InventoryExpiringView 临期列表（给 App / Web 页的展示结构）
func InventoryExpiringView(ctx context.Context, userId string, req *native.InventoryExpiringReq) ([]*native.InventoryItemView, *models.Err) {
	days := req.GetDays()
	if days <= 0 {
		days = 7
	}
	rows, _, e := InventoryListView(ctx, userId, &native.InventoryListReq{
		Page: int32Ptr(1), PageSize: int32Ptr(200), ExpiringDays: &days, OnlyAvailable: boolPtr(true),
		Scope: req.Scope,
	})
	return rows, e
}

// InventoryAdjust 盘点：把总量改成实际值，差额走 FIFO 消耗或补一个批次。
func InventoryAdjust(ctx context.Context, userId string, req *native.InventoryAdjustReq) (*native.InventoryAdjustRespData, *models.Err) {
	item, e := InventoryResolveItem(ctx, userId, req.GetItemId(), req.GetName())
	if e != nil {
		return nil, e
	}
	if item, e = requireItemWrite(userId, *item.Id); e != nil {
		return nil, e
	}
	if req.GetActualQty() < 0 {
		return nil, &models.Err{E: errors.New("实际数量不能为负"), C: native.RespCode_PARAMS_ERROR}
	}

	before, err := db.InventoryActiveLotSum(*item.Id)
	if err != nil {
		return nil, inventoryErr(err)
	}
	after := req.GetActualQty()
	delta := after - before
	if absFloat(delta) <= 0.0001 {
		return &native.InventoryAdjustRespData{
			ItemId: item.Id, Name: item.Name, Before: &before, After: &after,
			Delta: floatPtr(0), Unit: item.BaseUnit,
		}, nil
	}

	unit := ""
	if item.BaseUnit != nil {
		unit = *item.BaseUnit
	}
	var applyErr *models.Err
	if delta < 0 {
		applyErr = shrinkLots(derefStr(item.UserId), *item.Id, -delta, unit, req.GetReason())
	} else {
		applyErr = growLot(derefStr(item.UserId), item, delta, unit, req.GetReason())
	}
	if applyErr != nil {
		return nil, applyErr
	}
	return &native.InventoryAdjustRespData{
		ItemId: item.Id, Name: item.Name, Before: &before, After: &after,
		Delta: &delta, Unit: item.BaseUnit,
	}, nil
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func floatPtr(v float64) *float64 { return &v }

// shrinkLots 盘点少了：按先进先出扣批次，逐批记 adjust 流水
func shrinkLots(userId string, itemId uint32, amount float64, unit, reason string) *models.Err {
	lots, err := db.InventoryActiveLots(itemId)
	if err != nil {
		return inventoryErr(err)
	}
	remaining := amount
	today := time.Now().Format("2006-01-02")
	for _, lot := range lots {
		if remaining <= 0.0001 {
			break
		}
		available := lotQty(lot)
		take := available
		if take > remaining {
			take = remaining
		}
		left := available - take
		status := "active"
		if left <= 0.0001 {
			left = 0
			status = "consumed"
		}
		if err := db.InventoryLotSetQty(*lot.Id, left, status); err != nil {
			return inventoryErr(err)
		}
		delta := -take
		if e := appendLedger(userId, itemId, *lot.Id, delta, unit, "adjust", "user", today, reason); e != nil {
			return e
		}
		remaining -= take
	}
	return nil
}

// growLot 盘点多了：加到最新批次；没有可用批次就补一个「盘点补录」批次
func growLot(userId string, item *entity.InventoryItemORM, amount float64, unit, reason string) *models.Err {
	today := time.Now().Format("2006-01-02")
	if lot, err := db.InventoryLatestActiveLot(*item.Id); err == nil {
		now := lotQty(lot) + amount
		if err := db.InventoryLotSetQty(*lot.Id, now, "active"); err != nil {
			return inventoryErr(err)
		}
		return appendLedger(userId, *item.Id, *lot.Id, amount, unit, "adjust", "user", today, reason)
	}

	lot := &entity.InventoryLotORM{
		UserId: &userId, ItemId: item.Id, Qty: &amount, InitialQty: &amount,
		Unit: &unit, Status: strPtrValue("active"), AcquiredAt: &today,
	}
	if item.DefaultLocation != nil && *item.DefaultLocation != "" {
		lot.LocationPath = item.DefaultLocation
	}
	if err := db.InventoryLotCreate(lot); err != nil {
		return inventoryErr(err)
	}
	return appendLedger(userId, *item.Id, *lot.Id, amount, unit, "adjust", "user", today, reason)
}

// InventoryChangeLotState 批次状态流转：借出/归还/丢弃/送人/退役/在用/待洗
//
// 进入「不在家」的状态时同时把余量清零并记一笔负流水；借出只改状态、不动数量，
// 归还时回到 active 就又能被消耗。
func InventoryChangeLotState(ctx context.Context, userId string, req *native.InventoryLotStateReq) (*native.InventoryLotStateRespData, *models.Err) {
	state := strings.TrimSpace(req.GetState())
	if !lotStates[state] {
		return nil, &models.Err{E: fmt.Errorf("不认识的状态：%s", state), C: native.RespCode_PARAMS_ERROR}
	}
	item, e := InventoryResolveItem(ctx, userId, req.GetItemId(), req.GetName())
	if e != nil {
		return nil, e
	}
	if item, e = requireItemWrite(userId, *item.Id); e != nil {
		return nil, e
	}
	lot, e := pickLot(derefStr(item.UserId), *item.Id, req.GetLotId())
	if e != nil {
		return nil, e
	}
	if state == "active" && lotQty(lot) <= 0.0001 && terminalStates[lotStatus(lot)] {
		return nil, &models.Err{E: errors.New("这个批次已经用完了，归还/重新启用请新建一批"), C: native.RespCode_PARAMS_ERROR}
	}

	qty := lotQty(lot)
	if terminalStates[state] {
		if err := db.InventoryLotSetQty(*lot.Id, 0, state); err != nil {
			return nil, inventoryErr(err)
		}
		unit := ""
		if lot.Unit != nil {
			unit = *lot.Unit
		}
		if qty > 0 {
			if e := appendLedger(derefStr(item.UserId), *item.Id, *lot.Id, -qty, unit, state, "user",
				time.Now().Format("2006-01-02"), req.GetNote()); e != nil {
				return nil, e
			}
		}
	} else if err := db.InventoryLotSetStatus(*lot.Id, state, req.GetNote()); err != nil {
		return nil, inventoryErr(err)
	}

	unit := ""
	if lot.Unit != nil {
		unit = *lot.Unit
	} else if item.BaseUnit != nil {
		unit = *item.BaseUnit
	}
	return &native.InventoryLotStateRespData{
		ItemId: item.Id, Name: item.Name, LotId: lot.Id, State: &state, Qty: &qty, Unit: &unit,
	}, nil
}

func lotStatus(lot *entity.InventoryLotORM) string {
	if lot == nil || lot.Status == nil {
		return ""
	}
	return *lot.Status
}

// inStock 该状态的批次是否算「还在家里」（与 db 层聚合 SQL 的状态集合保持一致）
func inStock(status string) bool {
	for _, s := range inStockStatuses {
		if s == status {
			return true
		}
	}
	return false
}
