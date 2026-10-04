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
		exists, err := db.DealMirrorExists(*t.Id)
		if err != nil {
			llog.L().Warnf("backfill deal mirrors: check transaction %d: %v", *t.Id, err)
			failed++
			continue
		}
		if exists {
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
}
