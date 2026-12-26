package db

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// TransactionAttachment 流水 ↔ 附件（一笔流水可以有多张图：小票、支付截图）
type TransactionAttachment struct {
	TransactionId uint32 `gorm:"primaryKey"`
	AttachmentId  uint32 `gorm:"primaryKey"`
}

// TableName 指定表名
func (TransactionAttachment) TableName() string { return "transaction_attachments" }

// InventoryItemAttachment 物品 ↔ 附件（详情页多图）
type InventoryItemAttachment struct {
	ItemId       uint32 `gorm:"primaryKey"`
	AttachmentId uint32 `gorm:"primaryKey"`
}

// TableName 指定表名
func (InventoryItemAttachment) TableName() string { return "inventory_item_attachments" }

// ReceiptAttachment 单据 ↔ 附件（小票原图；入库时再抄给物品）
type ReceiptAttachment struct {
	ReceiptId    uint32 `gorm:"primaryKey"`
	AttachmentId uint32 `gorm:"primaryKey"`
}

// TableName 指定表名
func (ReceiptAttachment) TableName() string { return "receipt_attachments" }

// AgentMessageAttachment 对话消息 ↔ 附件
type AgentMessageAttachment struct {
	MessageId    uint32 `gorm:"primaryKey"`
	AttachmentId uint32 `gorm:"primaryKey"`
	Position     int32
}

// TableName 指定表名
func (AgentMessageAttachment) TableName() string { return "agent_message_attachments" }

// AttachmentCreate 落一条附件元信息
func AttachmentCreate(row *entity.AttachmentORM) error {
	return db.Create(row).Error
}

// AttachmentGetBySha 取该用户已存在的同内容附件（去重）
func AttachmentGetBySha(userId, sha string) (*entity.AttachmentORM, error) {
	var row entity.AttachmentORM
	err := db.Where("user_id = ? AND sha256 = ?", userId, sha).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// AttachmentUpdatePfmRef 回填/刷新 PFM 指针（补传成功后调用）
//
// 用 map 更新：结构体 Updates 会跳过空串，而这里恰恰需要把空串写回去以外的场景，
// map 语义更明确。
func AttachmentUpdatePfmRef(id uint32, fileID, blake3, state string, syncedAt time.Time) error {
	updates := map[string]any{
		"pfm_file_id":   fileID,
		"pfm_blake3":    blake3,
		"pfm_state":     state,
		"pfm_synced_at": syncedAt,
	}
	return db.Model(&entity.AttachmentORM{}).Where("id = ?", id).Updates(updates).Error
}

// AttachmentGetById 按 ID 取附件（校验归属）
func AttachmentGetById(id uint32, userId string) (*entity.AttachmentORM, error) {
	var row entity.AttachmentORM
	err := db.Where("id = ? AND user_id = ?", id, userId).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// AttachmentIDsOfConversationSince 某段对话在 since 之后收到过的图片
func AttachmentIDsOfConversationSince(conversationId uint32, since time.Time) ([]uint32, error) {
	var ids []uint32
	err := db.Table("agent_message_attachments AS ama").
		Joins("JOIN agent_messages AS m ON m.id = ama.message_id").
		Where("m.conversation_id = ? AND m.created_at >= ?", conversationId, since).
		Distinct().Order("ama.attachment_id").Pluck("ama.attachment_id", &ids).Error
	return ids, err
}

// AttachmentIDsLinked 已挂到流水/物品/单据上的图片（用来找"还没归属"的图）
func AttachmentIDsLinked(ids []uint32) (map[uint32]bool, error) {
	linked := make(map[uint32]bool, len(ids))
	if len(ids) == 0 {
		return linked, nil
	}
	tables := []string{"transaction_attachments", "inventory_item_attachments", "receipt_attachments", "note_entry_attachments"}
	for _, table := range tables {
		var found []uint32
		if err := db.Table(table).Where("attachment_id IN ?", ids).
			Pluck("attachment_id", &found).Error; err != nil {
			return nil, err
		}
		for _, id := range found {
			linked[id] = true
		}
	}
	return linked, nil
}

// AttachmentListAll 列出所有附件（只给启动时的缩略图补建用）
func AttachmentListAll() ([]*entity.AttachmentORM, error) {
	var rows []*entity.AttachmentORM
	err := db.Model(&entity.AttachmentORM{}).Find(&rows).Error
	return rows, err
}

// AttachmentGetByIdAny 按 ID 取附件（不校验归属；可见性由调用方判断）
func AttachmentGetByIdAny(id uint32) (*entity.AttachmentORM, error) {
	var row entity.AttachmentORM
	if err := db.Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// AttachmentVisibleInGroup 附件是否挂在指定群组可见的数据上
//
// 物品图片看物品的 group_id；流水图片看转出/转入账户是否属于该群组。
// 群组成员读共享数据里的图片走这里，不复制附件行。
func AttachmentVisibleInGroup(attachmentId, groupId uint32) (bool, error) {
	if groupId == 0 {
		return false, nil
	}
	var n int64
	if err := db.Table("inventory_item_attachments ia").
		Joins("JOIN inventory_items i ON i.id = ia.item_id").
		Where("ia.attachment_id = ? AND i.group_id = ?", attachmentId, groupId).
		Count(&n).Error; err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	if err := db.Table("transaction_attachments ta").
		Joins("JOIN transactions t ON t.id = ta.transaction_id").
		Joins("JOIN asset_accounts a ON a.id = t.asset_account_id OR a.id = t.transfer_account_id").
		Where("ta.attachment_id = ? AND a.group_id = ?", attachmentId, groupId).
		Count(&n).Error; err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// 随手记：附件挂在哪条记录上，就看那条记录的日记本是否属于该群组
	if err := db.Table("note_entry_attachments nea").
		Joins("JOIN note_entries e ON e.id = nea.entry_id").
		Joins("JOIN note_notebooks nb ON nb.id = e.notebook_id").
		Where("nea.attachment_id = ? AND nb.group_id = ? AND e.deleted_at IS NULL AND nb.deleted_at IS NULL", attachmentId, groupId).
		Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

// AttachmentListByIds 批量取（保持传入顺序，缺失的跳过）
func AttachmentListByIds(ids []uint32) ([]*entity.AttachmentORM, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []*entity.AttachmentORM
	if err := db.Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	byId := make(map[uint32]*entity.AttachmentORM, len(rows))
	for _, row := range rows {
		if row.Id != nil {
			byId[*row.Id] = row
		}
	}
	out := make([]*entity.AttachmentORM, 0, len(ids))
	for _, id := range ids {
		if row, ok := byId[id]; ok {
			out = append(out, row)
		}
	}
	return out, nil
}

// AttachmentIDsOfTransaction 某笔流水的图片（按附件 id 升序）
func AttachmentIDsOfTransaction(transactionId uint32) ([]uint32, error) {
	return attachmentIDsOf("transaction_attachments", "transaction_id", transactionId)
}

// AttachmentIDsOfInventoryItem 某个物品的图片
func AttachmentIDsOfInventoryItem(itemId uint32) ([]uint32, error) {
	return attachmentIDsOf("inventory_item_attachments", "item_id", itemId)
}

// AttachmentIDsOfReceipt 某张单据的图片
func AttachmentIDsOfReceipt(receiptId uint32) ([]uint32, error) {
	return attachmentIDsOf("receipt_attachments", "receipt_id", receiptId)
}

// AttachmentIDsOfMessage 某条消息的图片（按发送顺序）
func AttachmentIDsOfMessage(messageId uint32) ([]uint32, error) {
	var rows []AgentMessageAttachment
	if err := db.Where("message_id = ?", messageId).Order("position ASC, attachment_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]uint32, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.AttachmentId)
	}
	return ids, nil
}

func attachmentIDsOf(table, column string, id uint32) ([]uint32, error) {
	type row struct {
		AttachmentId uint32
	}
	var rows []row
	if err := db.Table(table).Select("attachment_id").
		Where(column+" = ?", id).Order("attachment_id ASC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]uint32, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.AttachmentId)
	}
	return ids, nil
}

// TransactionAttach 把附件挂到流水上（已存在的跳过）
func TransactionAttach(transactionId uint32, attachmentIds []uint32) error {
	return attachAll("transaction_attachments", "transaction_id", transactionId, attachmentIds)
}

// ReceiptAttach 把附件挂到单据上（已存在的跳过）
func ReceiptAttach(receiptId uint32, attachmentIds []uint32) error {
	return attachAll("receipt_attachments", "receipt_id", receiptId, attachmentIds)
}

// InventoryItemAttach 把附件挂到物品上（已存在的跳过）
func InventoryItemAttach(itemId uint32, attachmentIds []uint32) error {
	return attachAll("inventory_item_attachments", "item_id", itemId, attachmentIds)
}

// AgentMessageAttach 把附件按顺序挂到消息上
func AgentMessageAttach(messageId uint32, attachmentIds []uint32) error {
	if len(attachmentIds) == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for i, id := range attachmentIds {
			row := AgentMessageAttachment{MessageId: messageId, AttachmentId: id, Position: int32(i)}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// InventoryItemSetCover 设封面（0 = 清空）
func InventoryItemSetCover(itemId uint32, attachmentId *uint32) error {
	return db.Model(&entity.InventoryItemORM{}).Where("id = ?", itemId).
		Update("cover_attachment_id", attachmentId).Error
}

func attachAll(table, column string, id uint32, attachmentIds []uint32) error {
	if len(attachmentIds) == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, aid := range attachmentIds {
			row := map[string]any{column: id, "attachment_id": aid}
			if err := tx.Table(table).Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// AttachmentListLocalForMigration 列出该用户还没进 PFM 的附件（按 id 升序，便于断点重跑）
//
// 「没进 PFM」= pfm_state 为空 / local / pending 且本地还有副本。stored 的行跳过。
func AttachmentListLocalForMigration(userId string, afterID uint32, limit int) ([]*entity.AttachmentORM, error) {
	var rows []*entity.AttachmentORM
	q := db.Where("user_id = ? AND id > ?", userId, afterID).
		Where("(pfm_state IS NULL OR pfm_state = '' OR pfm_state IN ?)", []string{"local", "pending"}).
		Where("storage_path IS NOT NULL AND storage_path <> ''").
		Order("id ASC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// AttachmentClearLocalPath 清掉本地副本指针（迁移并删除本地文件后调用）
func AttachmentClearLocalPath(id uint32) error {
	return db.Model(&entity.AttachmentORM{}).Where("id = ?", id).
		Update("storage_path", nil).Error
}

// AttachmentListStoredWithLocalCopy 列出「已进 PFM 但本地还留着副本」的附件
//
// 迁移时没删本地副本的行（pfm_state=stored 且 storage_path 非空），用于事后腾空间。
func AttachmentListStoredWithLocalCopy(userId string, afterID uint32, limit int) ([]*entity.AttachmentORM, error) {
	var rows []*entity.AttachmentORM
	q := db.Where("user_id = ? AND id > ? AND pfm_state = ?", userId, afterID, "stored").
		Where("storage_path IS NOT NULL AND storage_path <> ''").
		Order("id ASC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
