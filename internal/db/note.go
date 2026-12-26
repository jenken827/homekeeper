package db

import (
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// NoteEntryAttachment 随手记记录 ↔ 附件
type NoteEntryAttachment struct {
	EntryId      uint32 `gorm:"primaryKey"`
	AttachmentId uint32 `gorm:"primaryKey"`
	Position     int32
}

// TableName 指定表名
func (NoteEntryAttachment) TableName() string { return "note_entry_attachments" }

// NoteNotebookCreate 新建日记本
func NoteNotebookCreate(row *entity.NoteNotebookORM) error {
	return db.Create(row).Error
}

// NoteNotebookGet 按 id 取日记本（包含已删除的，权限与状态由服务层判断）
func NoteNotebookGet(id uint32) (*entity.NoteNotebookORM, error) {
	var row entity.NoteNotebookORM
	if err := db.Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// NoteNotebookList 按作用域列日记本（不包含已删除的本子）
func NoteNotebookList(scope DataScope, page, pageSize int) ([]entity.NoteNotebookORM, int64, error) {
	where, args := scope.NoteNotebookWhere("n")
	q := db.Table("note_notebooks AS n").Where("n.deleted_at IS NULL").Where(where, args...)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []entity.NoteNotebookORM
	if err := q.Select("n.*").Order("n.sort_order ASC, n.id ASC").
		Offset((page - 1) * pageSize).Limit(pageSize).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// NoteNotebookUpdate 局部更新日记本
func NoteNotebookUpdate(id uint32, updates map[string]any) error {
	updates["updated_at"] = time.Now()
	return db.Model(&entity.NoteNotebookORM{}).Where("id = ?", id).Updates(updates).Error
}

// NoteNotebookCountEntries 某本未删除的记录数（批量列表用单条查询）
func NoteNotebookCountEntries(ids []uint32) (map[uint32]int64, error) {
	out := make(map[uint32]int64, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	type row struct {
		NotebookId uint32
		Cnt        int64
	}
	var rows []row
	if err := db.Table("note_entries").
		Select("notebook_id, COUNT(*) AS cnt").
		Where("notebook_id IN ? AND deleted_at IS NULL", ids).
		Group("notebook_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.NotebookId] = r.Cnt
	}
	return out, nil
}

// NoteEntryCreate 新建记录
func NoteEntryCreate(row *entity.NoteEntryORM) error {
	return db.Create(row).Error
}

// NoteEntryGet 按 id 取记录（包含已删除的）
func NoteEntryGet(id uint32) (*entity.NoteEntryORM, error) {
	var row entity.NoteEntryORM
	if err := db.Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// NoteEntryFilter 记录列表的过滤条件
type NoteEntryFilter struct {
	Scope      DataScope
	NotebookId uint32
	Kind       string
	Keyword    string
	Deleted    bool
	RangeStart *time.Time
	RangeEnd   *time.Time
	Page       int
	PageSize   int
}

// NoteEntryList 按作用域/日记本/关键词/时间区间列出记录
func NoteEntryList(f NoteEntryFilter) ([]entity.NoteEntryORM, int64, error) {
	where, args := f.Scope.NoteNotebookWhere("n")
	q := db.Table("note_entries AS e").
		Joins("JOIN note_notebooks AS n ON n.id = e.notebook_id").
		Where("n.deleted_at IS NULL").
		Where(where, args...)
	if f.NotebookId > 0 {
		q = q.Where("e.notebook_id = ?", f.NotebookId)
	}
	if f.Kind != "" {
		q = q.Where("e.kind = ?", f.Kind)
	}
	if f.Deleted {
		q = q.Where("e.deleted_at IS NOT NULL")
	} else {
		q = q.Where("e.deleted_at IS NULL")
	}
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		q = q.Where("(e.payload LIKE ? OR e.kind LIKE ?)", like, like)
	}
	if f.RangeStart != nil {
		q = q.Where("COALESCE(e.display_at, e.created_at) >= ?", *f.RangeStart)
	}
	if f.RangeEnd != nil {
		q = q.Where("COALESCE(e.display_at, e.created_at) <= ?", *f.RangeEnd)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []entity.NoteEntryORM
	if err := q.Select("e.*").
		Order("COALESCE(e.display_at, e.created_at) DESC, e.id DESC").
		Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// NoteEntryUpdate 局部更新记录
func NoteEntryUpdate(id uint32, updates map[string]any) error {
	updates["updated_at"] = time.Now()
	return db.Model(&entity.NoteEntryORM{}).Where("id = ?", id).Updates(updates).Error
}

// NoteEntryDelete 软删除（进回收站）
func NoteEntryDelete(id uint32) error {
	now := time.Now()
	return NoteEntryUpdate(id, map[string]any{"deleted_at": now})
}

// NoteEntryRestore 从回收站恢复
func NoteEntryRestore(id uint32) error {
	return db.Model(&entity.NoteEntryORM{}).Where("id = ?", id).
		Updates(map[string]any{"deleted_at": nil}).Error
}

// NoteEntryPurge 彻底删除一条记录及其附件关联
func NoteEntryPurge(id uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("entry_id = ?", id).Delete(&NoteEntryAttachment{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&entity.NoteEntryORM{}).Error
	})
}

// NoteEntryReplaceAttachments 整体替换一条记录的附件关联
func NoteEntryReplaceAttachments(entryId uint32, ids []uint32) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("entry_id = ?", entryId).Delete(&NoteEntryAttachment{}).Error; err != nil {
			return err
		}
		for i, id := range ids {
			link := &NoteEntryAttachment{EntryId: entryId, AttachmentId: id, Position: int32(i)}
			if err := tx.Create(link).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// NoteEntryAttachmentIDs 一条记录的附件 id（保持展示顺序）
func NoteEntryAttachmentIDs(entryId uint32) ([]uint32, error) {
	var rows []NoteEntryAttachment
	if err := db.Where("entry_id = ?", entryId).Order("position ASC, attachment_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]uint32, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.AttachmentId)
	}
	return ids, nil
}

// NoteEntryAttachmentIDsBatch 批量取多条记录的附件 id
func NoteEntryAttachmentIDsBatch(entryIds []uint32) (map[uint32][]uint32, error) {
	out := make(map[uint32][]uint32, len(entryIds))
	if len(entryIds) == 0 {
		return out, nil
	}
	var rows []NoteEntryAttachment
	if err := db.Where("entry_id IN ?", entryIds).
		Order("entry_id ASC, position ASC, attachment_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.EntryId] = append(out[row.EntryId], row.AttachmentId)
	}
	return out, nil
}

// NoteNotebookListByIds 批量取日记本（含已删除的，权限由服务层判断）
func NoteNotebookListByIds(ids []uint32) ([]entity.NoteNotebookORM, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []entity.NoteNotebookORM
	if err := db.Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
