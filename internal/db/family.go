package db

import (
	"errors"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// FamilyCreate 创建家庭，并在同一事务里把创建者登记为 OWNER
func FamilyCreate(f *entity.FamilyORM, owner *entity.FamilyMemberORM) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(f).Error; err != nil {
			return err
		}
		owner.FamilyId = f.Id
		return tx.Create(owner).Error
	})
}

// FamilyGetById 按 ID 取家庭
func FamilyGetById(id uint32) (*entity.FamilyORM, error) {
	var f entity.FamilyORM
	if err := db.Where("id = ?", id).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

// FamilyGetByOwner 取某人创建的家庭
func FamilyGetByOwner(userId string) (*entity.FamilyORM, error) {
	var f entity.FamilyORM
	if err := db.Where("owner_user_id = ?", userId).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

// FamilyUpdateName 改家庭名
func FamilyUpdateName(id uint32, name string) error {
	return db.Model(&entity.FamilyORM{}).Where("id = ?", id).Update("name", name).Error
}

// FamilyMemberGet 取某人在某家庭里的成员行
func FamilyMemberGet(familyId uint32, userId string) (*entity.FamilyMemberORM, error) {
	var m entity.FamilyMemberORM
	if err := db.Where("family_id = ? AND user_id = ?", familyId, userId).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// FamilyMemberGetByUser 取某人所在的家庭（一个用户同时只属于一个家庭）
func FamilyMemberGetByUser(userId string) (*entity.FamilyMemberORM, error) {
	var m entity.FamilyMemberORM
	if err := db.Where("user_id = ?", userId).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// FamilyMembers 家庭全部成员
func FamilyMembers(familyId uint32) ([]*entity.FamilyMemberORM, error) {
	var rows []*entity.FamilyMemberORM
	if err := db.Where("family_id = ?", familyId).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// FamilyMemberCreate 加成员
func FamilyMemberCreate(m *entity.FamilyMemberORM) error {
	return db.Create(m).Error
}

// FamilyMemberUpdatePermission 改成员权限
func FamilyMemberUpdatePermission(id uint32, permission int32) error {
	return db.Model(&entity.FamilyMemberORM{}).Where("id = ?", id).
		Update("permission", permission).Error
}

// FamilyMemberDelete 移除成员
func FamilyMemberDelete(id uint32) error {
	return db.Delete(&entity.FamilyMemberORM{}, id).Error
}

// FamilyMemberDeleteByUser 按用户移除成员（删账号时用）
func FamilyMemberDeleteByUser(userId string) error {
	return db.Where("user_id = ?", userId).Delete(&entity.FamilyMemberORM{}).Error
}

// FamilyDissolve 解散家庭：共享数据回到各创建者的私有数据
//
// 别人的记账流水不会凭空消失——先按账户创建者改挂 user_id，再取消共享，
// 否则会出现「账户私有了、流水还挂在别人名下」的孤儿数据。
func FamilyDissolve(familyId uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			UPDATE transactions SET user_id = (
				SELECT a.user_id FROM asset_accounts a
				WHERE a.id = transactions.asset_account_id AND a.family_id = ?
			)
			WHERE asset_account_id IN (SELECT id FROM asset_accounts WHERE family_id = ?)
		`, familyId, familyId).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.AssetAccountORM{}).Where("family_id = ?", familyId).
			Update("family_id", 0).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.InventoryItemORM{}).Where("family_id = ?", familyId).
			Update("family_id", 0).Error; err != nil {
			return err
		}
		if err := tx.Where("family_id = ?", familyId).Delete(&entity.FamilyMemberORM{}).Error; err != nil {
			return err
		}
		return tx.Delete(&entity.FamilyORM{}, familyId).Error
	})
}

// FamilyUserIds 家庭成员的用户 ID（统计缓存/通知用）
func FamilyUserIds(familyId uint32) ([]string, error) {
	var ids []string
	err := db.Model(&entity.FamilyMemberORM{}).Where("family_id = ?", familyId).
		Pluck("user_id", &ids).Error
	return ids, err
}

// FamilyTransferOwner 把家庭创建者转给另一个成员
func FamilyTransferOwner(familyId uint32, newOwnerUserId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		owner := int32(native.FamilyRole_FAMILY_ROLE_OWNER)
		write := int32(native.FamilyPermission_FAMILY_PERMISSION_WRITE)
		if err := tx.Model(&entity.FamilyORM{}).Where("id = ?", familyId).
			Update("owner_user_id", newOwnerUserId).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.FamilyMemberORM{}).
			Where("family_id = ? AND user_id = ?", familyId, newOwnerUserId).
			Updates(map[string]any{"role": owner, "permission": write}).Error; err != nil {
			return err
		}
		return nil
	})
}

// FamilyHandleUserDelete 删账号前处理家庭关系
//
// 创建者删号：家庭里还有别人就把创建者转给最早加入的成员，只剩自己才解散；
// 普通成员：直接移除成员行。
func FamilyHandleUserDelete(userId string) error {
	m, err := FamilyMemberGetByUser(userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if m.FamilyId == nil || *m.FamilyId == 0 {
		return nil
	}
	f, err := FamilyGetById(*m.FamilyId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return FamilyMemberDeleteByUser(userId)
		}
		return err
	}
	if f.OwnerUserId == nil || *f.OwnerUserId != userId {
		return FamilyMemberDeleteByUser(userId)
	}
	members, err := FamilyMembers(*f.Id)
	if err != nil {
		return err
	}
	for _, other := range members {
		if other.UserId == nil || *other.UserId == userId {
			continue
		}
		if err := FamilyTransferOwner(*f.Id, *other.UserId); err != nil {
			return err
		}
		return FamilyMemberDeleteByUser(userId)
	}
	return FamilyDissolve(*f.Id)
}
