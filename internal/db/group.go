package db

import (
	"errors"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// GroupCreate 创建群组，并在同一事务里把创建者登记为 OWNER
func GroupCreate(f *entity.GroupORM, owner *entity.GroupMemberORM) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(f).Error; err != nil {
			return err
		}
		owner.GroupId = f.Id
		return tx.Create(owner).Error
	})
}

// GroupGetById 按 ID 取群组
func GroupGetById(id uint32) (*entity.GroupORM, error) {
	var f entity.GroupORM
	if err := db.Where("id = ?", id).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

// GroupGetByOwner 取某人创建的群组
func GroupGetByOwner(userId string) (*entity.GroupORM, error) {
	var f entity.GroupORM
	if err := db.Where("owner_user_id = ?", userId).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

// GroupUpdateName 改群组名
func GroupUpdateName(id uint32, name string) error {
	return db.Model(&entity.GroupORM{}).Where("id = ?", id).Update("name", name).Error
}

// GroupMemberGet 取某人在某群组里的成员行
func GroupMemberGet(groupId uint32, userId string) (*entity.GroupMemberORM, error) {
	var m entity.GroupMemberORM
	if err := db.Where("group_id = ? AND user_id = ?", groupId, userId).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// GroupMemberGetByUser 取某人最早加入的群组（兼容旧调用）
func GroupMemberGetByUser(userId string) (*entity.GroupMemberORM, error) {
	var m entity.GroupMemberORM
	if err := db.Where("user_id = ?", userId).Order("id ASC").First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// GroupMembersByUser 取某人加入的全部群组成员行
func GroupMembersByUser(userId string) ([]*entity.GroupMemberORM, error) {
	var rows []*entity.GroupMemberORM
	if err := db.Where("user_id = ?", userId).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// GroupMembers 群组全部成员
func GroupMembers(groupId uint32) ([]*entity.GroupMemberORM, error) {
	var rows []*entity.GroupMemberORM
	if err := db.Where("group_id = ?", groupId).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// GroupMemberCreate 加成员
func GroupMemberCreate(m *entity.GroupMemberORM) error {
	return db.Create(m).Error
}

// GroupMemberUpdatePermission 改成员权限
func GroupMemberUpdatePermission(id uint32, permission int32) error {
	return db.Model(&entity.GroupMemberORM{}).Where("id = ?", id).
		Update("permission", permission).Error
}

// GroupMemberDelete 移除成员
func GroupMemberDelete(id uint32) error {
	return db.Delete(&entity.GroupMemberORM{}, id).Error
}

// GroupMemberDeleteByUser 按用户移除全部成员行（删账号时用）
func GroupMemberDeleteByUser(userId string) error {
	return db.Where("user_id = ?", userId).Delete(&entity.GroupMemberORM{}).Error
}

// GroupMemberDeleteByUserAndGroup 退出指定群组
func GroupMemberDeleteByUserAndGroup(userId string, groupId uint32) error {
	return db.Where("user_id = ? AND group_id = ?", userId, groupId).Delete(&entity.GroupMemberORM{}).Error
}

// GroupDissolve 解散群组：共享数据回到各创建者的私有数据
//
// 别人的记账流水不会凭空消失——先按账户创建者改挂 user_id，再取消共享，
// 否则会出现「账户私有了、流水还挂在别人名下」的孤儿数据。
func GroupDissolve(groupId uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			UPDATE transactions SET user_id = (
				SELECT a.user_id FROM asset_accounts a
				WHERE a.id = transactions.asset_account_id AND a.group_id = ?
			)
			WHERE asset_account_id IN (SELECT id FROM asset_accounts WHERE group_id = ?)
		`, groupId, groupId).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.AssetAccountORM{}).Where("group_id = ?", groupId).
			Update("group_id", 0).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.InventoryItemORM{}).Where("group_id = ?", groupId).
			Update("group_id", 0).Error; err != nil {
			return err
		}
		if err := tx.Where("group_id = ?", groupId).Delete(&entity.GroupMemberORM{}).Error; err != nil {
			return err
		}
		return tx.Delete(&entity.GroupORM{}, groupId).Error
	})
}

// GroupUserIds 群组成员的用户 ID（统计缓存/通知用）
func GroupUserIds(groupId uint32) ([]string, error) {
	var ids []string
	err := db.Model(&entity.GroupMemberORM{}).Where("group_id = ?", groupId).
		Pluck("user_id", &ids).Error
	return ids, err
}

// GroupTransferOwner 把群组创建者转给另一个成员
func GroupTransferOwner(groupId uint32, newOwnerUserId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		owner := int32(native.GroupRole_GROUP_ROLE_OWNER)
		write := int32(native.GroupPermission_GROUP_PERMISSION_WRITE)
		if err := tx.Model(&entity.GroupORM{}).Where("id = ?", groupId).
			Update("owner_user_id", newOwnerUserId).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.GroupMemberORM{}).
			Where("group_id = ? AND user_id = ?", groupId, newOwnerUserId).
			Updates(map[string]any{"role": owner, "permission": write}).Error; err != nil {
			return err
		}
		return nil
	})
}

// GroupHandleUserDelete 删账号前处理全部群组关系
//
// 创建者删号：群组里还有别人就把创建者转给最早加入的成员，只剩自己才解散；
// 普通成员：只移除这个群组的成员行（其它群组不受影响）。
func GroupHandleUserDelete(userId string) error {
	rows, err := GroupMembersByUser(userId)
	if err != nil {
		return err
	}
	for _, m := range rows {
		if m.GroupId == nil || *m.GroupId == 0 {
			continue
		}
		groupId := *m.GroupId
		f, err := GroupGetById(groupId)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := GroupMemberDelete(derefU32(m.Id)); err != nil {
					return err
				}
				continue
			}
			return err
		}
		if f.OwnerUserId == nil || *f.OwnerUserId != userId {
			if err := GroupMemberDelete(derefU32(m.Id)); err != nil {
				return err
			}
			continue
		}
		members, err := GroupMembers(groupId)
		if err != nil {
			return err
		}
		transferred := false
		for _, other := range members {
			if other.UserId == nil || *other.UserId == userId {
				continue
			}
			if err := GroupTransferOwner(groupId, *other.UserId); err != nil {
				return err
			}
			if err := GroupMemberDelete(derefU32(m.Id)); err != nil {
				return err
			}
			transferred = true
			break
		}
		if !transferred {
			if err := GroupDissolve(groupId); err != nil {
				return err
			}
		}
	}
	return nil
}

func derefU32(v *uint32) uint32 {
	if v == nil {
		return 0
	}
	return *v
}
