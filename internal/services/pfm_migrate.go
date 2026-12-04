package services

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/pfm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// PfmMigrateStats 一次迁移的统计（可分批跑，按 id 升序断点续传）
type PfmMigrateStats struct {
	Scanned  int // 扫到的待迁移行数
	Uploaded int // 成功进 PFM
	Purged   int // 本地副本被删掉
	Failed   int // 失败（行保持原状，下次重跑继续）
}

// AttachmentMigrateToPfm 把某个用户的本地存量附件搬到 PFM。
//
// 幂等 + 可重入：只处理 pfm_state ∈ {local, pending} 且本地还有副本的行；成功的行立刻回填
// pfm_file_id，重跑不会再传。失败行保持原状（不打扰本地读取），下次继续。
//
// limit > 0 时最多处理这么多行（分批迁移，避免一次性打满 PFM）；
// purgeLocal=true 时在成功入库后删掉本地原图与缩略图（真正省磁盘）。
func AttachmentMigrateToPfm(ctx context.Context, userId string, limit int, purgeLocal, dryRun bool) (PfmMigrateStats, error) {
	var stats PfmMigrateStats
	if !pfm.EnabledFor(userId) {
		return stats, fmt.Errorf("用户 %s 没有绑定 PFM 凭据（检查 config.pfm.enabled 与 pfm.users）", userId)
	}
	const batch = 50
	afterID := uint32(0)
	for {
		rows, err := db.AttachmentListLocalForMigration(userId, afterID, batch)
		if err != nil {
			return stats, fmt.Errorf("查询待迁移附件失败: %w", err)
		}
		if len(rows) == 0 {
			return stats, nil
		}
		if dryRun {
			stats.Scanned += len(rows)
			afterID = derefUint32(rows[len(rows)-1].Id)
			if limit > 0 && stats.Scanned >= limit {
				return stats, nil
			}
			continue
		}
		for _, row := range rows {
			if limit > 0 && stats.Scanned >= limit {
				return stats, nil
			}
			stats.Scanned++
			afterID = derefUint32(row.Id)
			ok, purged := migrateOneAttachment(ctx, row, purgeLocal)
			if !ok {
				stats.Failed++
				continue
			}
			stats.Uploaded++
			if purged {
				stats.Purged++
			}
		}
		if limit > 0 && stats.Scanned >= limit {
			return stats, nil
		}
	}
}

// AttachmentPruneLocal 删掉「已进 PFM」的附件的本地副本（腾空间用）。
//
// 只处理 pfm_state=stored 且 storage_path 非空的行：PFM 那份是唯一可信副本，本地只是迁移时
// 留下的缓存。先删字节再清指针（中间失败只会留孤儿文件，不会丢数据）。
func AttachmentPruneLocal(ctx context.Context, userId string, limit int, dryRun bool) (PfmMigrateStats, error) {
	var stats PfmMigrateStats
	const batch = 50
	afterID := uint32(0)
	for {
		rows, err := db.AttachmentListStoredWithLocalCopy(userId, afterID, batch)
		if err != nil {
			return stats, fmt.Errorf("查询可清理附件失败: %w", err)
		}
		if len(rows) == 0 {
			return stats, nil
		}
		for _, row := range rows {
			if limit > 0 && stats.Scanned >= limit {
				return stats, nil
			}
			stats.Scanned++
			afterID = derefUint32(row.Id)
			if dryRun {
				continue
			}
			rel := derefStr(row.StoragePath)
			_ = os.Remove(filepath.Join(globals.DataDir, rel))
			_ = os.Remove(attachmentThumbPath(rel))
			if err := db.AttachmentClearLocalPath(derefUint32(row.Id)); err != nil {
				llog.L().Warnf("prune local failed: id=%d err=%v", derefUint32(row.Id), err)
				stats.Failed++
				continue
			}
			stats.Purged++
		}
		if limit > 0 && stats.Scanned >= limit {
			return stats, nil
		}
	}
}

// migrateOneAttachment 迁移一条：上传 → 回填指针 → （可选）删本地副本
func migrateOneAttachment(ctx context.Context, row *entity.AttachmentORM, purgeLocal bool) (ok, purged bool) {
	userID := derefStr(row.UserId)
	rel := derefStr(row.StoragePath)
	data, err := os.ReadFile(filepath.Join(globals.DataDir, rel))
	if err != nil || len(data) == 0 {
		llog.L().Warnf("pfm migrate: 读不到本地副本 id=%d rel=%s err=%v", derefUint32(row.Id), rel, err)
		return false, false
	}
	name := attachmentObjectName(derefStr(row.Sha256), derefStr(row.Mime))
	fileID, err := pfm.Upload(ctx, userID, name, data)
	if err != nil {
		llog.L().Warnf("pfm migrate: 上传失败 id=%d err=%v", derefUint32(row.Id), err)
		return false, false
	}
	if err := db.AttachmentUpdatePfmRef(derefUint32(row.Id), fileID, pfm.Hash(data), pfm.StateStored, time.Now()); err != nil {
		llog.L().Warnf("pfm migrate: 回填失败 id=%d err=%v", derefUint32(row.Id), err)
		return false, false
	}
	if !purgeLocal {
		return true, false
	}
	// 先删字节再清指针：中间崩了只是留下孤儿文件，重跑会因 state=stored 跳过
	_ = os.Remove(filepath.Join(globals.DataDir, rel))
	_ = os.Remove(attachmentThumbPath(rel))
	if err := db.AttachmentClearLocalPath(derefUint32(row.Id)); err != nil {
		llog.L().Warnf("pfm migrate: 清本地指针失败 id=%d err=%v", derefUint32(row.Id), err)
	}
	return true, true
}
