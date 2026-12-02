package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/utils"
)

// ============================================================
// 往来：事项（发生） / 结算（资金流动） / 核销明细
//
// 核心规则
//   - 往来型账户（DEAL，先用后付类）余额可为负，余额变动即欠款增减：
//     支出 -> 欠款增加 -> 生成 DealEntry(应付)；转入/收入 -> 欠款减少 -> 生成 DealSettlement
//   - 普通账户上的往来事项：应收 -> 支出交易，应付 -> 收入交易，均不计入收支统计
//   - 往来型账户上的发生交易是真实消费 -> 计入收支统计
//   - 所有结算交易不计入收支统计；利息/手续费单独一笔且计入统计
//   - 结算单的关联只存在 deal 侧（deal_entries.transaction_id /
//     deal_settlements.principal_transaction_id），交易侧不冗余存储
// ============================================================

func errParams(msg string) *models.Err {
	return &models.Err{E: errors.New(msg), C: native.RespCode_PARAMS_ERROR}
}

func errNotFound(msg string) *models.Err {
	return &models.Err{E: errors.New(msg), C: native.RespCode_NOT_FOUND}
}

func errDB(err error) *models.Err {
	return &models.Err{E: err, C: native.RespCode_DB_ERROR}
}

func parseDateOrNow(s string) time.Time {
	if s != "" {
		if t, err := utils.ParseFlexibleDate(s); err == nil {
			return t
		}
	}
	return time.Now()
}

func parseOptionalDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	if t, err := utils.ParseFlexibleDate(s); err == nil {
		return &t
	}
	return nil
}

func servicesInt32Ptr(v int32) *int32 { return &v }
func servicesInt64Ptr(v int64) *int64 { return &v }
func servicesBoolPtr(v bool) *bool    { return &v }

// accountTypeOf 读取账户类型，账户不存在返回错误
func accountTypeOf(userId string, accountId uint32) (native.AccountType, *string, *models.Err) {
	acc, err := db.AssetAccountGetById(accountId, userId)
	if err != nil {
		return native.AccountType_ACCOUNT_TYPE_UNSPECIFIED, nil, errNotFound("asset account not found")
	}
	t := native.AccountType_NORMAL
	if acc.AccountType != nil {
		t = native.AccountType(*acc.AccountType)
	}
	return t, acc.Name, nil
}

// occurrenceTxType 往来事项「发生」时的交易类型
//
//	普通账户 + 应收（出借/垫付）-> 支出（钱出去）
//	普通账户 + 应付（借入）    -> 收入（钱进来）
//	往来型账户（先用后付）      -> 支出（欠款增加，钱没出但账要记）
func occurrenceTxType(accountType native.AccountType, direction native.DealDirection) native.TransactionType {
	if accountType == native.AccountType_DEAL {
		return native.TransactionType_EXPENSE
	}
	if direction == native.DealDirection_RECEIVABLE {
		return native.TransactionType_EXPENSE
	}
	return native.TransactionType_INCOME
}

// settlementTxType 结算「本金」的交易类型
func settlementTxType(direction native.DealDirection) native.TransactionType {
	if direction == native.DealDirection_RECEIVABLE {
		return native.TransactionType_INCOME // 收回欠款
	}
	return native.TransactionType_EXPENSE // 偿还欠款
}

// createDealTransactionTx 在指定事务里建一笔交易，返回建好的 ORM（调用方可能要补镜像）
func createDealTransactionTx(tx *gorm.DB, userId string, txType native.TransactionType, amount int64,
	accountId, transferAccountId, categoryId uint32, recordDate time.Time, note *string, exclude bool) (*entity.TransactionORM, error) {

	t := &entity.TransactionORM{
		Amount:           &amount,
		Type:             servicesInt32Ptr(int32(txType)),
		AssetAccountId:   &accountId,
		UserId:           &userId,
		RecordDate:       &recordDate,
		Note:             note,
		ExcludeFromStats: &exclude,
	}
	if transferAccountId > 0 {
		t.TransferAccountId = &transferAccountId
	}
	if categoryId > 0 {
		t.CategoryId = &categoryId
	}
	if err := db.TransactionCreateTx(tx, t, nil); err != nil {
		return nil, err
	}
	return t, nil
}

// ---------- 往来事项 ----------

func DealEntryCreate(ctx context.Context, userId string, req *native.DealEntryCreateReq) (uint32, *models.Err) {
	if req.Amount == nil || req.GetAmount() <= 0 {
		return 0, errParams("amount is required and must be positive")
	}
	if req.Direction == nil || req.GetDirection() == native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		return 0, errParams("direction is required")
	}
	if req.AssetAccountId == nil || req.GetAssetAccountId() == 0 {
		return 0, errParams("asset_account_id is required")
	}

	accountType, accountName, e := accountTypeOf(userId, req.GetAssetAccountId())
	if e != nil {
		return 0, e
	}
	if accountType == native.AccountType_DEAL && req.GetDirection() != native.DealDirection_PAYABLE {
		return 0, errParams("往来型账户（先用后付）只能是应付")
	}

	kind := req.GetKind()
	if kind == native.DealKind_DEAL_KIND_UNSPECIFIED {
		kind = native.DealKind_OTHER
	}
	direction := req.GetDirection()
	recordDate := parseDateOrNow(req.GetRecordDate())

	entry := &entity.DealEntryORM{
		Direction:      servicesInt32Ptr(int32(direction)),
		Kind:           servicesInt32Ptr(int32(kind)),
		Counterparty:   req.Counterparty,
		Amount:         req.Amount,
		AssetAccountId: req.AssetAccountId,
		RecordDate:     &recordDate,
		DueDate:        parseOptionalDate(req.GetDueDate()),
		Note:           req.Note,
		UserId:         &userId,
	}
	if entry.Counterparty == nil || *entry.Counterparty == "" {
		entry.Counterparty = accountName
	}

	txType := occurrenceTxType(accountType, direction)
	exclude := accountType != native.AccountType_DEAL

	err := db.GetDB().Transaction(func(tx *gorm.DB) error {
		tr, err := createDealTransactionTx(tx, userId, txType, req.GetAmount(),
			req.GetAssetAccountId(), 0, req.GetCategoryId(), recordDate, req.Note, exclude)
		if err != nil {
			return err
		}
		entry.TransactionId = tr.Id
		return db.DealEntryCreateTx(tx, entry)
	})
	if err != nil {
		return 0, errDB(err)
	}
	// 创建往来会顺手记一笔交易：本轮的支付截图/小票要挂到那笔交易上，
	// 否则用户在流水详情里看不到图（排错记录 4.30）
	if entry.TransactionId != nil {
		attachToTransaction(ctx, *entry.TransactionId)
	}
	return *entry.Id, nil
}

func DealEntryList(ctx context.Context, userId string, req *native.DealEntryListReq) (*native.DealEntryListRespData, *models.Err) {
	page, pageSize := dealPageParams(req.Page, req.PageSize, 50)

	f, e := dealEntryFilterFrom(req.Direction, req.Status, req.Kind,
		req.AssetAccountId, req.DateFrom, req.DateTo, req.GetIncludeSettled())
	if e != nil {
		return nil, e
	}
	if req.EntryId != nil && *req.EntryId > 0 {
		f.EntryId = req.EntryId
		// 按 id 取单条时不该被「默认排除已结清」挡住
		f.IncludeSettled = true
	}

	list, total, err := db.DealEntryList(userId, f, page, pageSize)
	if err != nil {
		return nil, errDB(err)
	}

	items, err := buildDealEntryItems(userId, list)
	if err != nil {
		return nil, errDB(err)
	}

	total32 := int32(total)
	return &native.DealEntryListRespData{List: items, Total: &total32}, nil
}

// DealEntryGroupList 往来页折叠视图：按「往来账户 + 方向 + 场景」聚合
func DealEntryGroupList(ctx context.Context, userId string, req *native.DealEntryGroupListReq) (*native.DealEntryGroupListRespData, *models.Err) {
	f, e := dealEntryFilterFrom(req.Direction, nil, nil,
		req.AssetAccountId, req.DateFrom, req.DateTo, req.GetIncludeSettled())
	if e != nil {
		return nil, e
	}

	rows, err := db.DealEntryGroupList(userId, f)
	if err != nil {
		return nil, errDB(err)
	}

	// 只有一条的分组直接带上明细，前端不用再发一次请求
	singleIds := make([]uint32, 0, len(rows))
	for _, r := range rows {
		if r.Count == 1 && r.SingleEntryId != nil {
			singleIds = append(singleIds, *r.SingleEntryId)
		}
	}
	singles := map[uint32]*native.DealEntryItem{}
	if len(singleIds) > 0 {
		singleList, err := db.DealEntryListByIds(userId, singleIds)
		if err != nil {
			return nil, errDB(err)
		}
		items, err := buildDealEntryItems(userId, singleList)
		if err != nil {
			return nil, errDB(err)
		}
		for _, it := range items {
			singles[it.GetId()] = it
		}
	}

	accountNames := map[uint32]string{}
	list := make([]*native.DealEntryGroup, 0, len(rows))
	for _, r := range rows {
		g := &native.DealEntryGroup{
			AssetAccountId: r.AssetAccountId,
			Direction:      (*native.DealDirection)(r.Direction),
			Count:          servicesInt32Ptr(int32(r.Count)),
			OpenCount:      servicesInt32Ptr(int32(r.OpenCount)),
			TotalAmount:    servicesInt64Ptr(r.TotalAmount),
			TotalRemaining: servicesInt64Ptr(r.TotalRemaining),
			EarliestDate:   formatDatePtr(r.EarliestDate.T),
			LatestDate:     formatDatePtr(r.LatestDate.T),
		}
		// 组内只有一种场景时才回填场景，混合场景留空由前端只显示账户名
		if r.KindCount == 1 {
			g.Kind = (*native.DealKind)(r.Kind)
		}
		if r.AssetAccountId != nil && *r.AssetAccountId > 0 {
			name, ok := accountNames[*r.AssetAccountId]
			if !ok {
				if acc, err := db.AssetAccountGetById(*r.AssetAccountId, userId); err == nil && acc.Name != nil {
					name = *acc.Name
				}
				accountNames[*r.AssetAccountId] = name
			}
			if name != "" {
				g.AssetAccountName = &name
			}
		}
		if r.Count == 1 && r.SingleEntryId != nil {
			g.Single = singles[*r.SingleEntryId]
		}
		list = append(list, g)
	}

	total32 := int32(len(list))
	return &native.DealEntryGroupListRespData{List: list, Total: &total32}, nil
}

// dealEntryFilterFrom 把 proto 参数转成 db 层筛选条件
func dealEntryFilterFrom(direction *native.DealDirection, status *native.DealStatus, kind *native.DealKind,
	accountId *uint32, dateFrom, dateTo *string, includeSettled bool) (db.DealEntryFilter, *models.Err) {

	f := db.DealEntryFilter{IncludeSettled: includeSettled}
	if direction != nil && *direction != native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		f.Direction = direction
	}
	if status != nil && *status != native.DealStatus_DEAL_STATUS_UNSPECIFIED {
		f.Status = status
	}
	if kind != nil && *kind != native.DealKind_DEAL_KIND_UNSPECIFIED {
		f.Kind = kind
	}
	if accountId != nil && *accountId > 0 {
		f.AssetAccountId = accountId
	}
	if from, e := parseOptionalDateStrict(dateFrom, "date_from"); e != nil {
		return f, e
	} else {
		f.DateFrom = from
	}
	if to, e := parseOptionalDateStrict(dateTo, "date_to"); e != nil {
		return f, e
	} else {
		f.DateTo = to
	}
	if f.DateFrom != nil && f.DateTo != nil && f.DateTo.Before(*f.DateFrom) {
		return f, errParams("date_to 不能早于 date_from")
	}
	return f, nil
}

// buildDealEntryItems 把 ORM 列表转成带核销进度/状态/账龄的展示项
func buildDealEntryItems(userId string, list []*entity.DealEntryORM) ([]*native.DealEntryItem, error) {
	ids := make([]uint32, 0, len(list))
	for _, e := range list {
		ids = append(ids, *e.Id)
	}
	sums, err := db.DealAllocationSumByEntries(ids)
	if err != nil {
		return nil, err
	}

	// 账户名缓存，避免逐条查询
	accountNames := make(map[uint32]string)
	now := time.Now()
	items := make([]*native.DealEntryItem, 0, len(list))
	for _, e := range list {
		sum := sums[*e.Id]
		amount := int64(0)
		if e.Amount != nil {
			amount = *e.Amount
		}
		remaining := amount - sum.Amount - sum.WriteOff
		if remaining < 0 {
			remaining = 0
		}
		item := &native.DealEntryItem{
			Id:             e.Id,
			Direction:      (*native.DealDirection)(e.Direction),
			Kind:           (*native.DealKind)(e.Kind),
			Counterparty:   e.Counterparty,
			Amount:         e.Amount,
			AssetAccountId: e.AssetAccountId,
			RecordDate:     formatDatePtr(e.RecordDate),
			DueDate:        formatDatePtr(e.DueDate),
			Note:           e.Note,
			Allocated:      servicesInt64Ptr(sum.Amount),
			WriteOffTotal:  servicesInt64Ptr(sum.WriteOff),
			Remaining:      servicesInt64Ptr(remaining),
			Status:         servicesDealStatus(amount, remaining).Enum(),
			TransactionId:  e.TransactionId,
		}
		if e.AssetAccountId != nil && *e.AssetAccountId > 0 {
			name, ok := accountNames[*e.AssetAccountId]
			if !ok {
				if acc, err := db.AssetAccountGetById(*e.AssetAccountId, userId); err == nil && acc.Name != nil {
					name = *acc.Name
				}
				accountNames[*e.AssetAccountId] = name
			}
			if name != "" {
				item.AssetAccountName = &name
			}
		}
		if e.RecordDate != nil {
			days := int32(now.Sub(*e.RecordDate).Hours() / 24)
			if days < 0 {
				days = 0
			}
			item.DaysOpen = &days
		}
		items = append(items, item)
	}
	return items, nil
}

// dealPageParams 统一分页参数兜底
func dealPageParams(page, pageSize *int32, def int) (int, int) {
	p, ps := 1, def
	if page != nil && pageSize != nil {
		p = int(*page)
		ps = int(*pageSize)
	}
	if p <= 0 {
		p = 1
	}
	if ps <= 0 || ps > 200 {
		ps = def
	}
	return p, ps
}

// parseOptionalDateStrict 解析可选的 YYYY-MM-DD；空串视为不传
func parseOptionalDateStrict(s *string, field string) (*time.Time, *models.Err) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation("2006-01-02", *s, time.Local)
	if err != nil {
		return nil, errParams(field + " 必须是 YYYY-MM-DD")
	}
	return &t, nil
}

func DealEntryUpdate(ctx context.Context, userId string, req *native.DealEntryUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return errParams("id is required")
	}
	entry, err := db.DealEntryGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errNotFound("deal entry not found")
		}
		return errDB(err)
	}

	// 合并新值
	amount := int64(0)
	if entry.Amount != nil {
		amount = *entry.Amount
	}
	if req.Amount != nil {
		if req.GetAmount() <= 0 {
			return errParams("amount must be positive")
		}
		amount = req.GetAmount()
	}
	accountId := uint32(0)
	if entry.AssetAccountId != nil {
		accountId = *entry.AssetAccountId
	}
	if req.AssetAccountId != nil && req.GetAssetAccountId() > 0 {
		accountId = req.GetAssetAccountId()
	}
	recordDate := time.Now()
	if entry.RecordDate != nil {
		recordDate = *entry.RecordDate
	}
	if req.GetRecordDate() != "" {
		recordDate = parseDateOrNow(req.GetRecordDate())
	}
	note := entry.Note
	if req.Note != nil {
		note = req.Note
	}

	accountType, accountName, e := accountTypeOf(userId, accountId)
	if e != nil {
		return e
	}
	// 改动后的金额不能小于已核销
	sums, err := db.DealAllocationSumByEntries([]uint32{*entry.Id})
	if err != nil {
		return errDB(err)
	}
	settled := sums[*entry.Id].Amount + sums[*entry.Id].WriteOff
	if amount < settled {
		return errParams("金额不能小于已核销合计（含减免）")
	}
	// 已核销的事项不能换往来账户：结算单记的是「冲抵哪个往来账户」，
	// 换了账户会让核销关系挂到另一本账上（表现为「自己核销自己」这类怪现象）。
	if settled > 0 && entry.AssetAccountId != nil && accountId != *entry.AssetAccountId {
		return errParams("该事项已被结算核销，不能更换往来账户；如需调整请删除后重建")
	}

	updates := &entity.DealEntryORM{
		Id:             entry.Id,
		Amount:         &amount,
		AssetAccountId: &accountId,
		RecordDate:     &recordDate,
		Note:           note,
	}
	if req.Kind != nil && *req.Kind != native.DealKind_DEAL_KIND_UNSPECIFIED {
		updates.Kind = (*int32)(req.Kind)
	}
	if req.Counterparty != nil {
		updates.Counterparty = req.Counterparty
	}
	if req.GetDueDate() != "" {
		updates.DueDate = parseOptionalDate(req.GetDueDate())
	}

	txType := occurrenceTxType(accountType, native.DealDirection(*entry.Direction))
	exclude := accountType != native.AccountType_DEAL

	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.DealEntryUpdateTx(tx, updates); err != nil {
			return err
		}
		// 同步发生交易
		if entry.TransactionId != nil && *entry.TransactionId > 0 {
			ref := &entity.TransactionORM{
				Id:               entry.TransactionId,
				Amount:           &amount,
				Type:             servicesInt32Ptr(int32(txType)),
				AssetAccountId:   &accountId,
				RecordDate:       &recordDate,
				Note:             note,
				ExcludeFromStats: &exclude,
			}
			if req.CategoryId != nil && req.GetCategoryId() > 0 {
				ref.CategoryId = req.CategoryId
			}
			return db.TransactionUpdateTx(tx, ref, nil)
		}
		return nil
	})
	if err != nil {
		return errDB(err)
	}
	_ = accountName
	return nil
}

func DealEntryDelete(ctx context.Context, userId string, req *native.DealEntryDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return errParams("id is required")
	}
	entry, err := db.DealEntryGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errNotFound("deal entry not found")
		}
		return errDB(err)
	}
	// 已被结算核销的事项也可以删：先把它的核销明细摘掉（结算单变成「有未匹配」），
	// 删完再对受影响的结算单重跑一次 FIFO。
	//
	// 早期实现是硬拒绝（「请先删除对应的结算记录」），逼得用户为了改一笔错账
	// 去撤销整张结算单——连里面那笔真实转账也一起删了，很容易再错一次。
	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		settlementIds, err := db.DealAllocationSettlementIdsByEntryTx(tx, *entry.Id)
		if err != nil {
			return err
		}
		if err := db.DealAllocationDeleteByEntryTx(tx, *entry.Id, userId); err != nil {
			return err
		}
		if entry.TransactionId != nil && *entry.TransactionId > 0 {
			if err := db.TransactionDeleteTx(tx, *entry.TransactionId, userId); err != nil {
				return err
			}
		}
		if err := db.DealEntryDeleteTx(tx, *entry.Id, userId); err != nil {
			return err
		}
		return reallocateSettlementsByIds(tx, userId, settlementIds)
	})
	if err != nil {
		return errDB(err)
	}
	return nil
}

// reallocateSettlementsByIds 按发生日期升序重跑若干结算单的 FIFO 核销
//
// 删掉一条已核销的事项后调用：该事项原本占用的核销额度要还给别的未结清事项。
// 含利息/手续费的结算单不自动重算（会破坏「核销本金 + fee = 结算金额」），
// 保持「有未匹配」状态由用户手动处理，不阻断删除本身。
func reallocateSettlementsByIds(tx *gorm.DB, userId string, ids []uint32) error {
	list, err := db.DealSettlementListByIdsTx(tx, ids)
	if err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.RecordDate == nil || b.RecordDate == nil {
			return false
		}
		if a.RecordDate.Equal(*b.RecordDate) {
			return *a.Id < *b.Id
		}
		return a.RecordDate.Before(*b.RecordDate)
	})
	for _, s := range list {
		if s.Fee != nil && *s.Fee != 0 {
			continue
		}
		if err := reallocateSettlementTx(tx, userId, s); err != nil {
			return err
		}
	}
	return nil
}

// ---------- 结算 ----------

// allocationInput 一条核销输入
type allocationInput struct {
	EntryId  uint32
	Amount   int64
	WriteOff int64
}

// settlementInput 建结算单的参数（RPC 与自动镜像共用）
type settlementInput struct {
	Direction             native.DealDirection
	Amount                int64
	Fee                   int64
	AccountId             uint32
	TransferAccountId     uint32
	RecordDate            time.Time
	Note                  *string
	Allocations           []allocationInput
	CategoryId            uint32             // 自动生成的本金/利息交易的分类
	AutoFifo              bool               // 未指定核销时按发生日期自动分配
	FifoScope             db.DealEntryFilter // 自动核销的圈定范围（账户/日期/单条）
	AsOf                  *time.Time         // 历史回放：只冲抵发生日期不晚于该时刻的事项
	ExistingPrincipalTxId uint32             // 已有本金交易（流水页镜像场景）
	RequireFullyAllocated bool               // RPC 场景要求金额全部核销
}

func DealSettlementCreate(ctx context.Context, userId string, req *native.DealSettlementCreateReq) *models.Err {
	if req.Direction == nil || req.GetDirection() == native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		return errParams("direction is required")
	}
	if req.Amount == nil || req.GetAmount() <= 0 {
		return errParams("amount is required and must be positive")
	}
	if req.AssetAccountId == nil || req.GetAssetAccountId() == 0 {
		return errParams("asset_account_id is required")
	}
	if req.GetFee() < 0 {
		return errParams("fee must not be negative")
	}
	if _, _, e := accountTypeOf(userId, req.GetAssetAccountId()); e != nil {
		return e
	}
	// 资金账户不能就是被冲抵的那个往来账户——「自己核销自己」没有任何意义，
	// 而且会造出一张资金账户与被冲抵账户相同的结算单。
	if req.TransferAccountId != nil && *req.TransferAccountId > 0 &&
		*req.TransferAccountId == req.GetAssetAccountId() {
		return errParams("结算账户与被冲抵的往来账户不能是同一个账户")
	}

	in := settlementInput{
		Direction:             req.GetDirection(),
		Amount:                req.GetAmount(),
		Fee:                   req.GetFee(),
		AccountId:             req.GetAssetAccountId(),
		TransferAccountId:     req.GetTransferAccountId(),
		RecordDate:            parseDateOrNow(req.GetRecordDate()),
		Note:                  req.Note,
		CategoryId:            req.GetCategoryId(),
		RequireFullyAllocated: true,
	}

	if req.GetAutoFifo() {
		// 自动核销：圈定范围后按发生日期从早到晚分配，前端不需要逐条填写
		scope, e := fifoScopeFrom(req.GetScope(), req.GetDirection())
		if e != nil {
			return e
		}
		in.AutoFifo = true
		in.FifoScope = scope
	} else {
		for _, a := range req.Allocations {
			if a.EntryId == nil || *a.EntryId == 0 {
				return errParams("allocation.entry_id is required")
			}
			in.Allocations = append(in.Allocations, allocationInput{
				EntryId:  a.GetEntryId(),
				Amount:   a.GetAmount(),
				WriteOff: a.GetWriteOff(),
			})
		}
	}

	err := db.GetDB().Transaction(func(tx *gorm.DB) error {
		_, err := createSettlementTx(tx, userId, in)
		return err
	})
	if err != nil {
		return errDB(err)
	}
	return nil
}

// fifoScopeFrom 把 proto 的 scope 转成 db 层筛选条件（自动核销必须圈定范围）
func fifoScopeFrom(s *native.DealSettleScope, direction native.DealDirection) (db.DealEntryFilter, *models.Err) {
	f := db.DealEntryFilter{Direction: &direction}
	if s == nil {
		return f, errParams("auto_fifo 需要指定 scope（往来账户，或单条 entry_id）")
	}
	if s.EntryId != nil && *s.EntryId > 0 {
		f.EntryId = s.EntryId
		return f, nil
	}
	if s.AssetAccountId == nil || *s.AssetAccountId == 0 {
		return f, errParams("auto_fifo 需要指定 scope.asset_account_id 或 scope.entry_id")
	}
	f.AssetAccountId = s.AssetAccountId
	if from, e := parseOptionalDateStrict(s.DateFrom, "scope.date_from"); e != nil {
		return f, e
	} else {
		f.DateFrom = from
	}
	if to, e := parseOptionalDateStrict(s.DateTo, "scope.date_to"); e != nil {
		return f, e
	} else {
		f.DateTo = to
	}
	if f.DateFrom != nil && f.DateTo != nil && f.DateTo.Before(*f.DateFrom) {
		return f, errParams("scope.date_to 不能早于 scope.date_from")
	}
	return f, nil
}

// createSettlementTx 建结算单 + 本金/利息交易 + 核销明细（在指定事务内）
func createSettlementTx(tx *gorm.DB, userId string, in settlementInput) (*entity.DealSettlementORM, error) {
	allocations := in.Allocations
	if in.AutoFifo {
		scope := in.FifoScope
		if scope.Direction == nil {
			d := in.Direction
			scope.Direction = &d
		}
		// 历史回放时只允许冲抵「发生日期不晚于本次结算」的事项，
		// 否则 5 月的还款会去冲抵 8 月的消费。
		if in.AsOf != nil {
			scope.AsOf = in.AsOf
		}
		var err error
		allocations, err = fifoAllocateTx(tx, userId, scope, in.Amount)
		if err != nil {
			return nil, err
		}
		if in.RequireFullyAllocated {
			var got int64
			for _, a := range allocations {
				got += a.Amount
			}
			if got+in.Fee != in.Amount {
				return nil, fmt.Errorf("本次最多可核销 ¥%.2f（范围内未结清余额不足），请调整金额或核销范围",
					float64(got+in.Fee)/100)
			}
		}
	}

	var allocated int64
	for _, a := range allocations {
		if a.Amount < 0 || a.WriteOff < 0 {
			return nil, errors.New("核销金额不能为负")
		}
		allocated += a.Amount
	}
	if allocated+in.Fee > in.Amount {
		return nil, errors.New("核销本金 + 利息不能超过结算金额")
	}
	if in.RequireFullyAllocated && allocated+in.Fee != in.Amount {
		return nil, errors.New("结算金额必须全部核销（核销本金 + 利息 = 结算金额）")
	}

	// 逐条校验事项归属、方向与可核销余额
	for _, a := range allocations {
		entry, err := db.DealEntryGetByIdTx(tx, a.EntryId)
		if err != nil {
			return nil, errors.New("核销的往来事项不存在")
		}
		if entry.UserId == nil || *entry.UserId != userId {
			return nil, errors.New("核销的往来事项不属于当前用户")
		}
		if entry.Direction == nil || native.DealDirection(*entry.Direction) != in.Direction {
			return nil, errors.New("结算方向与往来事项方向不一致")
		}
		amount := int64(0)
		if entry.Amount != nil {
			amount = *entry.Amount
		}
		sum, err := db.DealAllocationSumTx(tx, a.EntryId)
		if err != nil {
			return nil, err
		}
		if a.Amount+a.WriteOff > amount-sum.Amount-sum.WriteOff {
			return nil, errors.New("核销金额超过该往来事项的剩余未结金额")
		}
	}

	direction := in.Direction
	settlement := &entity.DealSettlementORM{
		Direction:      servicesInt32Ptr(int32(direction)),
		Amount:         &in.Amount,
		Fee:            servicesInt64Ptr(in.Fee),
		AssetAccountId: &in.AccountId,
		RecordDate:     &in.RecordDate,
		Note:           in.Note,
		UserId:         &userId,
	}
	if in.TransferAccountId > 0 {
		settlement.TransferAccountId = &in.TransferAccountId
	}
	// 记下「冲的是哪个往来账户的账」：重跑核销时必须靠它圈定范围，
	// 只按资金账户猜会把核销额度算到别的账上（见 排错记录 §4.15）。
	if acc := dealAccountOfAllocations(tx, allocations, in); acc > 0 {
		settlement.DealAccountId = &acc
	}
	if err := db.DealSettlementCreateTx(tx, settlement); err != nil {
		return nil, err
	}

	// 本金交易
	if in.ExistingPrincipalTxId > 0 {
		if err := tx.Model(&entity.TransactionORM{}).Where("id = ?", in.ExistingPrincipalTxId).
			Update("exclude_from_stats", true).Error; err != nil {
			return nil, err
		}
		settlement.PrincipalTransactionId = &in.ExistingPrincipalTxId
	} else if allocated > 0 {
		txId, err := createPrincipalTransactionTx(tx, userId, in, allocated)
		if err != nil {
			return nil, err
		}
		settlement.PrincipalTransactionId = txId
	}
	if settlement.PrincipalTransactionId != nil {
		if err := tx.Model(&entity.DealSettlementORM{}).Where("id = ?", *settlement.Id).
			Update("principal_transaction_id", *settlement.PrincipalTransactionId).Error; err != nil {
			return nil, err
		}
	}

	// 利息/手续费：单独一笔，计入收支统计
	if in.Fee > 0 {
		feeType := settlementTxType(direction)
		feeTx, err := createDealTransactionTx(tx, userId, feeType, in.Fee,
			in.AccountId, 0, in.CategoryId, in.RecordDate, servicesStrPtr("往来利息/手续费"), false)
		if err != nil {
			return nil, err
		}
		settlement.FeeTransactionId = feeTx.Id
		if err := tx.Model(&entity.DealSettlementORM{}).Where("id = ?", *settlement.Id).
			Update("fee_transaction_id", *feeTx.Id).Error; err != nil {
			return nil, err
		}
	}

	// 核销明细
	for _, a := range allocations {
		allocation := &entity.DealAllocationORM{
			SettlementId: settlement.Id,
			EntryId:      &a.EntryId,
			Amount:       &a.Amount,
			WriteOff:     &a.WriteOff,
			UserId:       &userId,
		}
		if err := db.DealAllocationCreateTx(tx, allocation); err != nil {
			return nil, err
		}
	}
	return settlement, nil
}

// createPrincipalTransactionTx 建结算单的本金交易，返回交易 id
//
// 转账式结算（如用信用卡还先用后付）生成的是**转账**；分类对它没有意义，
// 所以不写分类（利息/手续费那笔才是收支流水）。
func createPrincipalTransactionTx(tx *gorm.DB, userId string, in settlementInput,
	allocated int64) (*uint32, error) {

	if in.TransferAccountId > 0 {
		tr, err := createDealTransactionTx(tx, userId, native.TransactionType_TRANSFER, allocated,
			in.AccountId, in.TransferAccountId, 0, in.RecordDate, in.Note, true)
		if err != nil {
			return nil, err
		}
		// 资金账户本身也是往来型账户（信用卡还先用后付）时，它这侧也要记欠款：
		// 结算单只覆盖了被冲抵账户那一侧（见 排错记录 §4.17）。
		if err := createFundingEntryMirrorTx(tx, userId, tr); err != nil {
			return nil, err
		}
		return tr.Id, nil
	}
	tr, err := createDealTransactionTx(tx, userId, settlementTxType(in.Direction), allocated,
		in.AccountId, 0, in.CategoryId, in.RecordDate, in.Note, true)
	if err != nil {
		return nil, err
	}
	return tr.Id, nil
}

// createFundingEntryMirrorTx 补记「资金账户」这一侧的欠款事项
//
// 只补事项侧，**不能**直接走 syncDealMirrorOnTransactionTx：结算侧正是调用方
// 刚建的那张结算单，再走一遍完整镜像会把它按交易重新核销，含手续费时还会
// 破坏「核销本金 + 手续费 = 结算金额」的约束。
func createFundingEntryMirrorTx(tx *gorm.DB, userId string, t *entity.TransactionORM) error {
	if t.Id == nil {
		return nil
	}
	plan, err := dealMirrorPlanTx(tx, userId, t)
	if err != nil {
		return err
	}
	if !plan.HasEntry {
		return nil
	}
	if _, err := db.DealEntryGetByTransactionIdTx(tx, *t.Id); err == nil {
		return nil // 已有镜像，别重复建
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	amount := int64(0)
	if t.Amount != nil {
		amount = *t.Amount
	}
	if amount <= 0 {
		return nil
	}
	recordDate := time.Now()
	if t.RecordDate != nil {
		recordDate = *t.RecordDate
	}
	return createDealEntryMirrorTx(tx, userId, t, plan, amount, recordDate)
}

// fifoAllocateTx 按发生日期把金额分配到未结清事项（自动核销）
//
// scope 决定候选集，**必须圈定范围**：只按方向取会让「还信用卡」去冲抵
// 同一方向上更早的个人借款（往来页里那笔 ¥50,000 的借入就排在信用卡消费前面）。
func fifoAllocateTx(tx *gorm.DB, userId string, scope db.DealEntryFilter, amount int64) ([]allocationInput, error) {
	entries, err := db.DealEntryListOpenTx(tx, userId, scope)
	if err != nil {
		return nil, err
	}
	left := amount
	var result []allocationInput
	for _, e := range entries {
		if left <= 0 {
			break
		}
		sum, err := db.DealAllocationSumTx(tx, *e.Id)
		if err != nil {
			return nil, err
		}
		entryAmount := int64(0)
		if e.Amount != nil {
			entryAmount = *e.Amount
		}
		remaining := entryAmount - sum.Amount - sum.WriteOff
		if remaining <= 0 {
			continue
		}
		use := remaining
		if use > left {
			use = left
		}
		result = append(result, allocationInput{EntryId: *e.Id, Amount: use})
		left -= use
	}
	return result, nil
}

func DealSettlementList(ctx context.Context, userId string, req *native.DealSettlementListReq) (*native.DealSettlementListRespData, *models.Err) {
	page := 1
	pageSize := 50
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}

	var entryId *uint32
	if req.EntryId != nil && *req.EntryId > 0 {
		entryId = req.EntryId
	}
	var direction *native.DealDirection
	if req.Direction != nil && *req.Direction != native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
		direction = req.Direction
	}

	list, total, err := db.DealSettlementList(userId, entryId, direction, page, pageSize)
	if err != nil {
		return nil, errDB(err)
	}

	ids := make([]uint32, 0, len(list))
	for _, s := range list {
		ids = append(ids, *s.Id)
	}
	allocations, err := db.DealAllocationListBySettlements(ids)
	if err != nil {
		return nil, errDB(err)
	}
	bySettlement := make(map[uint32][]*entity.DealAllocationORM)
	for _, a := range allocations {
		bySettlement[*a.SettlementId] = append(bySettlement[*a.SettlementId], a)
	}

	accountNames := make(map[uint32]string)
	nameOf := func(id uint32) string {
		if id == 0 {
			return ""
		}
		if n, ok := accountNames[id]; ok {
			return n
		}
		n := ""
		if acc, err := db.AssetAccountGetById(id, userId); err == nil && acc.Name != nil {
			n = *acc.Name
		}
		accountNames[id] = n
		return n
	}

	items := make([]*native.DealSettlementItem, 0, len(list))
	for _, s := range list {
		item := &native.DealSettlementItem{
			Id:             s.Id,
			Direction:      (*native.DealDirection)(s.Direction),
			Amount:         s.Amount,
			Fee:            s.Fee,
			AssetAccountId: s.AssetAccountId,
			RecordDate:     formatDatePtr(s.RecordDate),
			Note:           s.Note,
		}
		if s.AssetAccountId != nil {
			if n := nameOf(*s.AssetAccountId); n != "" {
				item.AssetAccountName = &n
			}
		}
		// 被冲抵的往来账户：优先取落库的 deal_account_id，老数据退到转账目标
		if acc := dealAccountOfSettlement(s); acc > 0 {
			item.DealAccountId = &acc
			if n := nameOf(acc); n != "" {
				item.DealAccountName = &n
			}
		}
		if s.TransferAccountId != nil {
			item.TransferAccountId = s.TransferAccountId
			if n := nameOf(*s.TransferAccountId); n != "" {
				item.TransferAccountName = &n
			}
		}
		for _, a := range bySettlement[*s.Id] {
			ai := &native.DealAllocationItem{
				Id:       a.Id,
				EntryId:  a.EntryId,
				Amount:   a.Amount,
				WriteOff: a.WriteOff,
			}
			if a.EntryId != nil {
				if e, err := db.DealEntryGetById(*a.EntryId, userId); err == nil {
					ai.EntryCounterparty = e.Counterparty
				}
			}
			item.Allocations = append(item.Allocations, ai)
		}
		items = append(items, item)
	}

	total32 := int32(total)
	return &native.DealSettlementListRespData{List: items, Total: &total32}, nil
}

func DealSettlementDelete(ctx context.Context, userId string, req *native.DealSettlementDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return errParams("id is required")
	}
	settlement, err := db.DealSettlementGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errNotFound("deal settlement not found")
		}
		return errDB(err)
	}

	err = db.GetDB().Transaction(func(tx *gorm.DB) error {
		if err := db.DealAllocationDeleteBySettlementTx(tx, *settlement.Id); err != nil {
			return err
		}
		for _, txId := range []*uint32{settlement.PrincipalTransactionId, settlement.FeeTransactionId} {
			if txId != nil && *txId > 0 {
				if err := db.TransactionDeleteTx(tx, *txId, userId); err != nil {
					return err
				}
			}
		}
		return db.DealSettlementDeleteTx(tx, *settlement.Id, userId)
	})
	if err != nil {
		return errDB(err)
	}
	return nil
}

func DealSummary(ctx context.Context, userId string) (*native.DealSummaryRespData, *models.Err) {
	receivable, payable, openCount, overdue, err := db.DealSummary(userId, time.Now())
	if err != nil {
		return nil, errDB(err)
	}
	open32 := int32(openCount)
	overdue32 := int32(overdue)
	return &native.DealSummaryRespData{
		TotalReceivable: &receivable,
		TotalPayable:    &payable,
		OpenCount:       &open32,
		OverdueCount:    &overdue32,
	}, nil
}

// ---------- 与交易的双向镜像 ----------

// syncDealMirrorOnTransactionTx 流水页写交易时维护往来镜像（在交易事务内调用）
//
// action: "create" / "update" / "delete"
// 只对往来型账户（DEAL）生效：
//
//	支出（欠款增加） -> 往来事项(应付)
//	转入/收入（欠款减少） -> 结算单 + FIFO 核销
func syncDealMirrorOnTransactionTx(tx *gorm.DB, t *entity.TransactionORM, action string) error {
	if t.Id == nil {
		return nil
	}
	userId := ""
	if t.UserId != nil {
		userId = *t.UserId
	}
	if userId == "" {
		return nil
	}

	// 删除交易 -> 撤掉镜像
	if action == "delete" {
		return removeDealMirrorTx(tx, userId, *t.Id)
	}

	plan, err := dealMirrorPlanTx(tx, userId, t)
	if err != nil {
		return err
	}

	// 已有镜像 -> 原地更新，绝不删重建（删重建会连往来事项/结算一起丢掉）
	entry, eerr := db.DealEntryGetByTransactionIdTx(tx, *t.Id)
	if eerr != nil && !errors.Is(eerr, gorm.ErrRecordNotFound) {
		return eerr
	}
	settlement, serr := db.DealSettlementGetByTransactionIdTx(tx, *t.Id)
	if serr != nil && !errors.Is(serr, gorm.ErrRecordNotFound) {
		return serr
	}

	// 交易方向变了（支出<->收入、或者换了转账目标）等于换了一笔账，明确拒绝而不是悄悄改错
	if entry != nil && !plan.HasEntry && plan.HasSettlement {
		return errors.New("交易方向已变化，会改变往来性质；请删除该交易后重新记账")
	}
	if settlement != nil && !plan.HasSettlement && plan.HasEntry {
		return errors.New("交易方向已变化，会改变往来性质；请删除该交易后重新记账")
	}

	amount := int64(0)
	if t.Amount != nil {
		amount = *t.Amount
	}
	recordDate := time.Now()
	if t.RecordDate != nil {
		recordDate = *t.RecordDate
	}

	// 往来型账户之间的转账两侧都要记：缺哪侧补哪侧，已有的原地更新。
	// 老数据可能只有一侧（早期实现只镜像了转入方），所以这里不能只看「有没有镜像」。
	if entry != nil {
		if err := updateDealEntryMirrorTx(tx, userId, t, entry, amount, recordDate); err != nil {
			return err
		}
	} else if plan.HasEntry {
		if amount <= 0 {
			return nil
		}
		if err := createDealEntryMirrorTx(tx, userId, t, plan, amount, recordDate); err != nil {
			return err
		}
	}

	if settlement != nil {
		return updateDealSettlementMirrorTx(tx, userId, t, settlement, amount, recordDate)
	}
	if plan.HasSettlement {
		if amount <= 0 {
			return nil
		}
		return createDealSettlementMirrorTx(tx, userId, t, plan, amount, recordDate)
	}
	return nil
}

// dealMirrorPlan 一条交易应产生的往来镜像
//
// 两侧可以同时成立：**往来型账户之间的转账**（如用信用卡还先用后付）既让转出账户
// 欠款增加（事项），又让转入账户欠款减少（结算）。早期实现只返回一种，导致
// 信用卡少记了这笔欠款（见 排错记录 §4.13）。
type dealMirrorPlan struct {
	HasEntry          bool
	EntryAccountId    uint32 // 欠款增加的往来账户
	EntryCounterparty string

	HasSettlement      bool
	SettleAccountId    uint32 // 出钱的账户（转账时是转出账户）
	SettleTransferId   uint32 // 被冲抵的往来账户；0 表示就是 SettleAccountId 本身
	SettleCounterparty string
}

// dealMirrorPlanTx 判断交易需要哪些镜像
func dealMirrorPlanTx(tx *gorm.DB, userId string, t *entity.TransactionORM) (dealMirrorPlan, error) {
	var plan dealMirrorPlan

	isDeal := func(accountId uint32) (bool, string) {
		if accountId == 0 {
			return false, ""
		}
		acc, err := db.AssetAccountGetByIdTx(tx, accountId, userId)
		if err != nil {
			return false, ""
		}
		if acc.AccountType != nil && *acc.AccountType == int32(native.AccountType_DEAL) {
			name := ""
			if acc.Name != nil {
				name = *acc.Name
			}
			return true, name
		}
		return false, ""
	}

	txType := native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED
	if t.Type != nil {
		txType = native.TransactionType(*t.Type)
	}
	assetId := uint32(0)
	if t.AssetAccountId != nil {
		assetId = *t.AssetAccountId
	}
	transferId := uint32(0)
	if t.TransferAccountId != nil {
		transferId = *t.TransferAccountId
	}

	assetIsDeal, assetName := isDeal(assetId)
	transferIsDeal, transferName := isDeal(transferId)

	// 转入往来型账户 = 还款（欠款减少），优先判断
	if txType == native.TransactionType_TRANSFER && transferIsDeal {
		plan.HasSettlement = true
		plan.SettleAccountId = assetId
		plan.SettleTransferId = transferId
		plan.SettleCounterparty = transferName
	}

	if assetIsDeal {
		switch txType {
		case native.TransactionType_EXPENSE:
			// 消费：欠款增加
			plan.HasEntry = true
			plan.EntryAccountId = assetId
			plan.EntryCounterparty = assetName
		case native.TransactionType_INCOME:
			// 退款/直接还款：欠款减少，结算账户就是该往来账户本身
			if !plan.HasSettlement {
				plan.HasSettlement = true
				plan.SettleAccountId = assetId
				plan.SettleTransferId = 0
				plan.SettleCounterparty = assetName
			}
		case native.TransactionType_TRANSFER:
			// 从往来型账户转出（取现 / 还另一个往来账户）：欠款增加
			plan.HasEntry = true
			plan.EntryAccountId = assetId
			plan.EntryCounterparty = assetName
		}
	}
	return plan, nil
}

// dealMirrorCompleteTx 该交易需要的镜像是否都已存在（补建用，避免漏补一侧）
func dealMirrorCompleteTx(tx *gorm.DB, userId string, t *entity.TransactionORM) (bool, error) {
	plan, err := dealMirrorPlanTx(tx, userId, t)
	if err != nil {
		return false, err
	}
	if !plan.HasEntry && !plan.HasSettlement {
		return true, nil
	}
	if plan.HasEntry {
		if _, err := db.DealEntryGetByTransactionIdTx(tx, *t.Id); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}
	}
	if plan.HasSettlement {
		if _, err := db.DealSettlementGetByTransactionIdTx(tx, *t.Id); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}
	}
	return true, nil
}

// createDealEntryMirrorTx 建「欠款增加」侧的事项
func createDealEntryMirrorTx(tx *gorm.DB, userId string, t *entity.TransactionORM,
	plan dealMirrorPlan, amount int64, recordDate time.Time) error {

	counterparty := plan.EntryCounterparty
	entry := &entity.DealEntryORM{
		Direction:      servicesInt32Ptr(int32(native.DealDirection_PAYABLE)),
		Kind:           servicesInt32Ptr(int32(native.DealKind_PAY_LATER)),
		Counterparty:   &counterparty,
		Amount:         &amount,
		AssetAccountId: &plan.EntryAccountId,
		TransactionId:  t.Id,
		RecordDate:     &recordDate,
		Note:           t.Note,
		UserId:         &userId,
	}
	return db.DealEntryCreateTx(tx, entry)
}

// createDealSettlementMirrorTx 建「欠款减少」侧的结算单（自动 FIFO 核销）
func createDealSettlementMirrorTx(tx *gorm.DB, userId string, t *entity.TransactionORM,
	plan dealMirrorPlan, amount int64, recordDate time.Time) error {

	// 只冲抵这个往来账户自己的账，别去动别的账户（如个人借款）
	scopeAccount := plan.SettleTransferId
	if scopeAccount == 0 {
		scopeAccount = plan.SettleAccountId
	}
	_, err := createSettlementTx(tx, userId, settlementInput{
		Direction:             native.DealDirection_PAYABLE,
		Amount:                amount,
		Fee:                   0,
		AccountId:             plan.SettleAccountId,
		TransferAccountId:     plan.SettleTransferId,
		RecordDate:            recordDate,
		Note:                  t.Note,
		AutoFifo:              true,
		FifoScope:             db.DealEntryFilter{AssetAccountId: &scopeAccount},
		AsOf:                  &recordDate,
		ExistingPrincipalTxId: *t.Id,
	})
	return err
}

// updateDealEntryMirrorTx 交易被编辑后，原地更新它对应的事项
func updateDealEntryMirrorTx(tx *gorm.DB, userId string, t *entity.TransactionORM,
	entry *entity.DealEntryORM, amount int64, recordDate time.Time) error {

	if amount <= 0 {
		return errors.New("交易金额必须为正")
	}
	sum, err := db.DealAllocationSumTx(tx, *entry.Id)
	if err != nil {
		return err
	}
	if amount < sum.Amount+sum.WriteOff {
		return errors.New("金额不能小于该往来事项的已核销合计（含减免）")
	}
	updates := &entity.DealEntryORM{
		Id:         entry.Id,
		Amount:     &amount,
		RecordDate: &recordDate,
		Note:       t.Note,
	}
	if t.AssetAccountId != nil {
		updates.AssetAccountId = t.AssetAccountId
	}
	return db.DealEntryUpdateTx(tx, updates)
}

// updateDealSettlementMirrorTx 交易被编辑后，原地重算它对应的结算单核销
func updateDealSettlementMirrorTx(tx *gorm.DB, userId string, t *entity.TransactionORM,
	settlement *entity.DealSettlementORM, amount int64, recordDate time.Time) error {

	if amount <= 0 {
		return errors.New("交易金额必须为正")
	}
	if err := tx.Model(&entity.DealSettlementORM{}).Where("id = ?", *settlement.Id).
		Updates(map[string]any{
			"amount":      amount,
			"record_date": recordDate,
			"note":        t.Note,
		}).Error; err != nil {
		return err
	}
	settlement.Amount = &amount
	settlement.RecordDate = &recordDate
	return reallocateSettlementTx(tx, userId, settlement)
}

// reallocateSettlementTx 按结算单当前的金额/日期重跑 FIFO 核销（不动金额本身）
//
// 用在两个地方：交易被编辑后原地重算；历史补建后把此前「没核销完」的结算单补齐。
func reallocateSettlementTx(tx *gorm.DB, userId string, settlement *entity.DealSettlementORM) error {
	// 含利息/手续费的不自动重算，避免破坏「核销本金 + fee = 结算金额」
	if settlement.Fee != nil && *settlement.Fee != 0 {
		return errors.New("该结算单含利息/手续费，请在「往来」中调整")
	}
	if settlement.Amount == nil || *settlement.Amount <= 0 || settlement.Id == nil {
		return nil
	}
	// 圈不出被冲抵的往来账户就**不要动**：宁可保留现状，也不能拿资金账户去凑，
	// 否则会把核销额度算到别的账上、让已结清的欠款重新冒出来。
	scopeAcc := settleScopeAccountOf(settlement)
	if scopeAcc == 0 {
		llog.L().Warnf("结算单 #%d 没记录被冲抵的往来账户，跳过重新核销", *settlement.Id)
		return nil
	}
	if err := db.DealAllocationDeleteBySettlementTx(tx, *settlement.Id); err != nil {
		return err
	}
	scope := db.DealEntryFilter{
		Direction:      (*native.DealDirection)(settlement.Direction),
		AssetAccountId: &scopeAcc,
	}
	scope.AsOf = settlement.RecordDate
	allocations, err := fifoAllocateTx(tx, userId, scope, *settlement.Amount)
	if err != nil {
		return err
	}
	for _, a := range allocations {
		allocation := &entity.DealAllocationORM{
			SettlementId: settlement.Id,
			EntryId:      &a.EntryId,
			Amount:       &a.Amount,
			WriteOff:     &a.WriteOff,
			UserId:       &userId,
		}
		if err := db.DealAllocationCreateTx(tx, allocation); err != nil {
			return err
		}
	}
	return nil
}

// removeDealMirrorTx 删除交易对应的往来镜像（两侧都要撤）
func removeDealMirrorTx(tx *gorm.DB, userId string, transactionId uint32) error {
	// 利息/手续费交易属于某张结算单，不能单独删除，否则结算单会留下悬挂引用
	if s, err := db.DealSettlementGetByFeeTransactionIdTx(tx, transactionId); err == nil {
		return fmt.Errorf("这是结算单 #%d 的利息/手续费交易，请在「往来」中删除整张结算单", *s.Id)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if entry, err := db.DealEntryGetByTransactionIdTx(tx, transactionId); err == nil {
		sum, err := db.DealAllocationSumTx(tx, *entry.Id)
		if err != nil {
			return err
		}
		if sum.Amount > 0 || sum.WriteOff > 0 {
			return errors.New("该笔交易对应的往来事项已被结算核销，请先在「往来」中删除结算记录")
		}
		if err := db.DealEntryDeleteTx(tx, *entry.Id, userId); err != nil {
			return err
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if settlement, err := db.DealSettlementGetByTransactionIdTx(tx, transactionId); err == nil {
		if err := db.DealAllocationDeleteBySettlementTx(tx, *settlement.Id); err != nil {
			return err
		}
		if settlement.FeeTransactionId != nil && *settlement.FeeTransactionId > 0 {
			if err := db.TransactionDeleteTx(tx, *settlement.FeeTransactionId, userId); err != nil {
				return err
			}
		}
		if err := db.DealSettlementDeleteTx(tx, *settlement.Id, userId); err != nil {
			return err
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

// ---------- 小工具 ----------

// dealAccountOfSettlement 取结算单对应的「往来账户」
//
// 转账式结算（还信用卡）里往来账户是 transfer_account_id，
// 非转账式（退款/直接还款）就是 asset_account_id 本身。
func dealAccountOfSettlement(s *entity.DealSettlementORM) uint32 {
	if acc := settleScopeAccountOf(s); acc > 0 {
		return acc
	}
	// 仅用于展示时的兜底：老数据可能没记被冲抵账户
	if s.AssetAccountId != nil {
		return *s.AssetAccountId
	}
	return 0
}

// settleScopeAccountOf 重跑核销时用来圈定范围，**不做任何猜测**
//
// 认不出来就返回 0，调用方应当跳过而不是拿资金账户去凑——那正是
// 「编辑一笔流水把已结清的欠款弄活了」的根因（见 排错记录 §4.15）。
func settleScopeAccountOf(s *entity.DealSettlementORM) uint32 {
	if s.DealAccountId != nil && *s.DealAccountId > 0 {
		return *s.DealAccountId
	}
	if s.TransferAccountId != nil && *s.TransferAccountId > 0 {
		return *s.TransferAccountId
	}
	return 0
}

// dealAccountOfAllocations 由核销明细反推「被冲抵的往来账户」
//
// 建结算单时用：显式 scope 优先，其次看这次核销了哪个账户的事项，
// 最后才退到转账目标账户。绝不退到资金账户——那会把范围圈错。
func dealAccountOfAllocations(tx *gorm.DB, allocations []allocationInput, in settlementInput) uint32 {
	if in.FifoScope.EntryId != nil && *in.FifoScope.EntryId > 0 {
		if entry, err := db.DealEntryGetByIdTx(tx, *in.FifoScope.EntryId); err == nil && entry.AssetAccountId != nil {
			return *entry.AssetAccountId
		}
	}
	if in.FifoScope.AssetAccountId != nil && *in.FifoScope.AssetAccountId > 0 {
		return *in.FifoScope.AssetAccountId
	}
	if in.TransferAccountId > 0 {
		return in.TransferAccountId
	}
	for _, a := range allocations {
		if entry, err := db.DealEntryGetByIdTx(tx, a.EntryId); err == nil && entry.AssetAccountId != nil {
			return *entry.AssetAccountId
		}
	}
	return 0
}

func formatDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

func servicesStrPtr(s string) *string { return &s }

func servicesDealStatus(amount, remaining int64) native.DealStatus {
	switch {
	case remaining <= 0:
		return native.DealStatus_SETTLED
	case remaining < amount:
		return native.DealStatus_PARTIAL
	default:
		return native.DealStatus_OPEN
	}
}
