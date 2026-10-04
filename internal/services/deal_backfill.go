package services

import (
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

// BackfillDealMirrors 为「已经是往来型账户」的历史交易补建往来镜像（幂等）
//
// 为什么需要：双向镜像只在交易被**新建/编辑**时触发，所以把某个账户改成往来型之后，
// 它此前已有的交易不会产生往来事项——往来页显示的欠款会远小于真实值
// （实测：招商信用卡 171 笔历史消费 ¥6,017.40，往来页只有 13 条手工建的事项 ¥121.29）。
//
// 做法：按发生日期顺序**回放**所有涉及往来型账户的交易，让历史还款的 FIFO 核销结果
// 与当时真实情况一致（而不是把 5 月的还款冲抵到 8 月的消费上）。
// 已有镜像的交易直接跳过，所以重复启动不会重复建账。
func BackfillDealMirrors() {
	accountIds, err := db.DealAccountIds()
	if err != nil {
		llog.L().Warnf("backfill deal mirrors: query deal accounts: %v", err)
		return
	}
	if len(accountIds) == 0 {
		return
	}

	// 候选交易：账户本身是往来型（消费/退款/取现），或转账目标是往来型（还款）
	var txs []*native.TransactionORM
	if err := db.GetDB().
		Where("asset_account_id IN ? OR transfer_account_id IN ?", accountIds, accountIds).
		Order("record_date ASC, id ASC").
		Find(&txs).Error; err != nil {
		llog.L().Warnf("backfill deal mirrors: query transactions: %v", err)
		return
	}

	created, skipped, failed := 0, 0, 0
	for _, t := range txs {
		if t.Id == nil {
			continue
		}
		// 用「该交易需要的镜像是否都在」判断，而不是「有没有镜像」：
		// 往来型账户之间的转账需要两侧，老数据可能只镜像了一侧，只看有无会漏补。
		userId := ""
		if t.UserId != nil {
			userId = *t.UserId
		}
		complete, err := dealMirrorCompleteTx(db.GetDB(), userId, t)
		if err != nil {
			llog.L().Warnf("backfill deal mirrors: check transaction %d: %v", *t.Id, err)
			failed++
			continue
		}
		if complete {
			skipped++
			continue
		}
		err = db.GetDB().Transaction(func(tx *gorm.DB) error {
			return syncDealMirrorOnTransactionTx(tx, t, "create")
		})
		if err != nil {
			llog.L().Warnf("backfill deal mirror for transaction %d: %v", *t.Id, err)
			failed++
			continue
		}
		created++
	}

	if created > 0 || failed > 0 {
		llog.L().Infof("backfilled %d deal mirrors from historical transactions (skipped %d, failed %d)",
			created, skipped, failed)
	}

	if created > 0 {
		reallocateMirrorSettlements()
	}
}

// reallocateMirrorSettlements 补建出事项后，把此前「没核销完」的镜像结算单按发生日期顺序重跑 FIFO
//
// 场景：先用信用卡还了先用后付，早期实现只在先用后付侧建了结算单、信用卡侧漏记欠款，
// 于是那笔还款有一部分核销不掉。补上漏记的事项后重跑，账就对上了。
// 按 record_date 升序重放，保证后面的结算单看到的是前面已经核销完的状态。
func reallocateMirrorSettlements() {
	var settlements []*native.DealSettlementORM
	if err := db.GetDB().
		Where("principal_transaction_id IS NOT NULL AND principal_transaction_id > 0").
		Order("record_date ASC, id ASC").
		Find(&settlements).Error; err != nil {
		llog.L().Warnf("backfill deal mirrors: query mirror settlements: %v", err)
		return
	}

	reallocated := 0
	for _, s := range settlements {
		if s.Id == nil || s.UserId == nil || *s.UserId == "" {
			continue
		}
		err := db.GetDB().Transaction(func(tx *gorm.DB) error {
			return reallocateSettlementTx(tx, *s.UserId, s)
		})
		if err != nil {
			// 含利息/手续费的结算单不自动重算，跳过即可
			llog.L().Warnf("backfill deal mirrors: reallocate settlement %d: %v", *s.Id, err)
			continue
		}
		reallocated++
	}
	if reallocated > 0 {
		llog.L().Infof("reallocated %d mirror settlements after backfill", reallocated)
	}
}

// ReallocateBrokenMirrorSettlements 自愈：把「核销对不上」的镜像结算单重跑一遍
//
// 针对的是历史损坏——比如范围依据缺失时把核销明细算没了（排错记录 §4.15）。
// 补好 deal_account_id 之后重启即可自动恢复，不需要人工去编辑某笔交易来触发。
// 已经对得上的结算单一律跳过，所以正常启动是零开销。
func ReallocateBrokenMirrorSettlements() {
	var settlements []*native.DealSettlementORM
	if err := db.GetDB().
		Where("principal_transaction_id IS NOT NULL AND principal_transaction_id > 0").
		Order("record_date ASC, id ASC").
		Find(&settlements).Error; err != nil {
		llog.L().Warnf("self-heal: query mirror settlements: %v", err)
		return
	}

	fixed := 0
	for _, s := range settlements {
		if s.Id == nil || s.Amount == nil || *s.Amount <= 0 || s.UserId == nil || *s.UserId == "" {
			continue
		}
		if s.Fee != nil && *s.Fee != 0 {
			continue // 含利息/手续费的不自动重算
		}
		var got int64
		if err := db.GetDB().Model(&native.DealAllocationORM{}).
			Where("settlement_id = ?", *s.Id).
			Select("COALESCE(SUM(amount),0)").Scan(&got).Error; err != nil {
			llog.L().Warnf("self-heal: sum allocations of settlement %d: %v", *s.Id, err)
			continue
		}
		if got == *s.Amount {
			continue
		}
		err := db.GetDB().Transaction(func(tx *gorm.DB) error {
			return reallocateSettlementTx(tx, *s.UserId, s)
		})
		if err != nil {
			llog.L().Warnf("self-heal: reallocate settlement %d: %v", *s.Id, err)
			continue
		}
		fixed++
		llog.L().Infof("self-healed settlement #%d (%d/%d 已核销)", *s.Id, got, *s.Amount)
	}
	if fixed > 0 {
		llog.L().Infof("self-healed %d mirror settlements", fixed)
	}
}
