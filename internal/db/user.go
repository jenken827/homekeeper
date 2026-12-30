package db

import (
	"strconv"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// legacyUserIDModels 带 user_id 列的业务表，用于历史数据接管
func legacyUserIDModels() []any {
	return []any{
		&entity.TransactionORM{},
		&entity.AssetAccountORM{},
		&entity.CategoryORM{},
		&entity.TagORM{},
		&entity.RecurringTaskORM{},
		&entity.DealEntryORM{},
		&entity.DealSettlementORM{},
		&entity.DealAllocationORM{},
	}
}

// UserCreate 创建用户，并在同一事务内为该用户生成一份常用分类
//
// 分类不再有「系统预设」，每个用户创建时拿到自己的一份（可自由编辑/删除）。
func UserCreate(u *entity.UserORM) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(u).Error; err != nil {
			return err
		}
		if u.Id == nil {
			return nil
		}
		userId := strconv.FormatUint(uint64(*u.Id), 10)
		if _, err := ensureDefaultCategoriesTx(tx, userId); err != nil {
			return err
		}
		return ensureBuiltinNoteNotebookTx(tx, userId)
	})
}

// UserGetByUsername 按用户名查询用户
func UserGetByUsername(username string) (*entity.UserORM, error) {
	var u entity.UserORM
	if err := db.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// UserGetById 按 ID 查询用户
func UserGetById(id uint32) (*entity.UserORM, error) {
	var u entity.UserORM
	if err := db.Where("id = ?", id).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// UsersByIds 批量查询用户（群组成员展示用，避免 N+1）
func UsersByIds(ids []uint32) ([]*entity.UserORM, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []*entity.UserORM
	if err := db.Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// UserCount 用户总数
func UserCount() (int64, error) {
	var total int64
	if err := db.Model(&entity.UserORM{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// UserUpdatePassword 更新密码哈希，并把 token_version 加一
//
// 递增版本号会让该用户此前签发的所有 token 立即失效（改密码/重置密码后调用）。
func UserUpdatePassword(id uint32, passwordHash string) error {
	return db.Model(&entity.UserORM{}).Where("id = ?", id).
		Updates(map[string]any{
			"password_hash": passwordHash,
			"token_version": gorm.Expr("COALESCE(token_version, 0) + 1"),
		}).Error
}

// UserTokenVersion 读取用户的 token_version（NULL 视为 0）
func UserTokenVersion(id uint32) (uint32, error) {
	var u entity.UserORM
	if err := db.Select("token_version").Where("id = ?", id).First(&u).Error; err != nil {
		return 0, err
	}
	if u.TokenVersion == nil {
		return 0, nil
	}
	return *u.TokenVersion, nil
}

// UserDelete 删除用户（硬删除：users 表不使用软删除，删除后可复用同名用户名）
func UserDelete(id uint32) error {
	return db.Delete(&entity.UserORM{}, id).Error
}

// UserPurgeData 硬删除某用户的全部业务数据（含标签关联表），返回各表删除行数
func UserPurgeData(userId string) (map[string]int64, error) {
	counts := make(map[string]int64)

	err := db.Transaction(func(tx *gorm.DB) error {
		// 关联表没有 user_id，需先按业务主键收集再清理
		var txIds []uint32
		if err := tx.Model(&entity.TransactionORM{}).
			Where("user_id = ?", userId).Pluck("id", &txIds).Error; err != nil {
			return err
		}
		var taskIds []uint32
		if err := tx.Model(&entity.RecurringTaskORM{}).
			Where("user_id = ?", userId).Pluck("id", &taskIds).Error; err != nil {
			return err
		}

		if len(txIds) > 0 {
			res := tx.Where("transaction_id IN ?", txIds).Delete(&TransactionTag{})
			if res.Error != nil {
				return res.Error
			}
			counts["transaction_tags"] = res.RowsAffected
		}
		if len(taskIds) > 0 {
			res := tx.Where("recurring_task_id IN ?", taskIds).Delete(&RecurringTaskTag{})
			if res.Error != nil {
				return res.Error
			}
			counts["recurring_task_tags"] = res.RowsAffected
		}

		// 先删子表（核销明细 -> 结算单/往来事项）再删主表，避免留下悬挂引用
		targets := []struct {
			name  string
			model any
		}{
			{"deal_allocations", &entity.DealAllocationORM{}},
			{"deal_settlements", &entity.DealSettlementORM{}},
			{"deal_entries", &entity.DealEntryORM{}},
			{"transactions", &entity.TransactionORM{}},
			{"recurring_tasks", &entity.RecurringTaskORM{}},
			{"tags", &entity.TagORM{}},
			{"categories", &entity.CategoryORM{}},
			{"asset_accounts", &entity.AssetAccountORM{}},
			{"agent_messages", &entity.AgentMessageORM{}},
			{"agent_conversations", &entity.AgentConversationORM{}},
			{"note_entries", &entity.NoteEntryORM{}},
			{"note_notebooks", &entity.NoteNotebookORM{}},
			{"location_points", &entity.LocationPointORM{}},
			{"attachments", &entity.AttachmentORM{}},
		}
		if err := OIDCIdentityDeleteByUser(tx, userId); err != nil {
			return err
		}
		// 附件是「用户 → 附件 → 关联表」三层，删用户时先把关联行清掉，
		// 否则会留下指向已删附件的悬挂记录。
		for _, link := range []struct {
			table  string
			column string
		}{
			{"agent_message_attachments", "attachment_id"},
			{"receipt_attachments", "attachment_id"},
			{"transaction_attachments", "attachment_id"},
			{"inventory_item_attachments", "attachment_id"},
			{"note_entry_attachments", "attachment_id"},
		} {
			if err := tx.Exec("DELETE FROM "+link.table+" WHERE "+link.column+" IN (SELECT id FROM attachments WHERE user_id = ?)", userId).Error; err != nil {
				return err
			}
		}
		for _, t := range targets {
			res := tx.Where("user_id = ?", userId).Delete(t.model)
			if res.Error != nil {
				return res.Error
			}
			counts[t.name] = res.RowsAffected
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 数据已清空，同步清掉该用户的内存统计缓存
	ClearUserStatsCache(userId)
	return counts, nil
}

// AdoptLegacyData 把历史数据挂到指定用户上
//
// 只处理 user_id 不属于任何现存用户的行，返回被改挂的行数。
func AdoptLegacyData(newUserId uint32) (int64, error) {
	var total int64

	err := db.Transaction(func(tx *gorm.DB) error {
		var ids []uint32
		if err := tx.Model(&entity.UserORM{}).Pluck("id", &ids).Error; err != nil {
			return err
		}
		known := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			known[strconv.FormatUint(uint64(id), 10)] = struct{}{}
		}

		newId := strconv.FormatUint(uint64(newUserId), 10)
		for _, model := range legacyUserIDModels() {
			var legacyIds []string
			if err := tx.Model(model).
				Distinct("user_id").
				Where("user_id <> ''").
				Pluck("user_id", &legacyIds).Error; err != nil {
				return err
			}
			for _, old := range legacyIds {
				if _, ok := known[old]; ok {
					continue
				}
				res := tx.Model(model).
					Where("user_id = ?", old).
					Update("user_id", newId)
				if res.Error != nil {
					return res.Error
				}
				total += res.RowsAffected
			}
		}
		return nil
	})

	return total, err
}
