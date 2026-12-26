package db

import (
	"errors"
	"strconv"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

const (
	// NoteKindTodo 待办记录类型
	NoteKindTodo = "todo"
	// BuiltinTodoNotebookName 新用户自动创建的待办日记本名称
	BuiltinTodoNotebookName = "待办"
)

// EnsureBuiltinNoteNotebooks 为所有已有用户补建/标记内置待办日记本。
// 幂等：已有内置待办本时只校正标记，不会重复创建。
func EnsureBuiltinNoteNotebooks() error {
	var users []entity.UserORM
	if err := db.Select("id").Find(&users).Error; err != nil {
		return err
	}
	for i := range users {
		if users[i].Id == nil {
			continue
		}
		userId := strconv.FormatUint(uint64(*users[i].Id), 10)
		if err := EnsureBuiltinNoteNotebookForUser(userId); err != nil {
			return err
		}
	}
	return nil
}

// EnsureBuiltinNoteNotebookForUser 为单个用户确保存在一个内置待办日记本。
// 优先接管用户已有的私有 TODO/待办 日记本，避免新建一个空本子使旧内容失去自动待办能力。
func EnsureBuiltinNoteNotebookForUser(userId string) error {
	return ensureBuiltinNoteNotebookTx(db, userId)
}

func ensureBuiltinNoteNotebookTx(tx *gorm.DB, userId string) error {
	kind := NoteKindTodo
	var row entity.NoteNotebookORM

	err := tx.Where("user_id = ? AND COALESCE(group_id, 0) = 0 AND deleted_at IS NULL", userId).
		Where("default_kind = ?", kind).Order("id ASC").First(&row).Error
	if err == nil {
		if row.Builtin == nil || !*row.Builtin {
			return tx.Model(&entity.NoteNotebookORM{}).Where("id = ?", *row.Id).
				Update("builtin", true).Error
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	err = tx.Where("user_id = ? AND COALESCE(group_id, 0) = 0 AND deleted_at IS NULL", userId).
		Where("LOWER(name) IN ?", []string{"todo", "待办", "待办事项"}).
		Order("id ASC").First(&row).Error
	if err == nil {
		sortOrder := int32(-1)
		return tx.Model(&entity.NoteNotebookORM{}).Where("id = ?", *row.Id).Updates(map[string]any{
			"builtin":      true,
			"default_kind": kind,
			"sort_order":   sortOrder,
		}).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	zero := uint32(0)
	builtin := true
	name := BuiltinTodoNotebookName
	sortOrder := int32(-1)
	row = entity.NoteNotebookORM{
		UserId:      &userId,
		GroupId:     &zero,
		Name:        &name,
		SortOrder:   &sortOrder,
		DefaultKind: &kind,
		Builtin:     &builtin,
	}
	return tx.Create(&row).Error
}
