package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

const (
	defaultNotePageSize = 50
	maxNotePayloadBytes = 512 * 1024
)

// ===== 日记本 =====

// NoteNotebookListView 当前用户可见的日记本
func NoteNotebookListView(ctx context.Context, userId string, req *native.NoteNotebookListReq) ([]*native.NoteNotebookView, int32, *models.Err) {
	page, pageSize := normalizePage(req.GetPage(), req.GetPageSize())
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return nil, 0, e
	}
	rows, total, err := db.NoteNotebookList(scope, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	views, e := buildNoteNotebookViews(userId, rows)
	if e != nil {
		return nil, 0, e
	}
	return views, int32(total), nil
}

// NoteNotebookCreate 新建日记本
func NoteNotebookCreate(ctx context.Context, userId string, req *native.NoteNotebookCreateReq) (uint32, *models.Err) {
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return 0, noteParamErr("日记本名称不能为空")
	}
	groupID, e := resolveNoteShareTarget(userId, req.GetScope(), req.GetGroupId())
	if e != nil {
		return 0, e
	}
	row := &entity.NoteNotebookORM{
		UserId:    strPtrValue(userId),
		GroupId:   &groupID,
		Name:      strPtrValue(name),
		SortOrder: req.SortOrder,
	}
	if req.AvatarAttachmentId != nil {
		row.AvatarAttachmentId = req.AvatarAttachmentId
	}
	if err := db.NoteNotebookCreate(row); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return derefUint32(row.Id), nil
}

// NoteNotebookUpdate 改名 / 排序 / 切换共享归属
func NoteNotebookUpdate(ctx context.Context, userId string, req *native.NoteNotebookUpdateReq) *models.Err {
	nb, e := loadNoteNotebook(req.GetId())
	if e != nil {
		return e
	}
	_, canWrite, canManage, aerr := noteNotebookAccess(userId, nb)
	if aerr != nil {
		return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	if !canWrite {
		return noteDeniedErr("你没有权限修改这个日记本")
	}
	updates := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(req.GetName())
		if name == "" {
			return noteParamErr("日记本名称不能为空")
		}
		updates["name"] = name
	}
	if req.SortOrder != nil {
		updates["sort_order"] = req.GetSortOrder()
	}
	if req.AvatarAttachmentId != nil {
		updates["avatar_attachment_id"] = req.GetAvatarAttachmentId()
	}
	if req.Scope != nil {
		if !canManage {
			return noteDeniedErr("只有日记本创建者可以修改共享归属")
		}
		if derefBool(nb.Builtin) {
			return noteParamErr("内置待办日记本不能更改共享范围")
		}
		groupID, e := resolveNoteShareTarget(userId, req.GetScope(), req.GetGroupId())
		if e != nil {
			return e
		}
		updates["group_id"] = groupID
	}
	if len(updates) == 0 {
		return nil
	}
	if err := db.NoteNotebookUpdate(req.GetId(), updates); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// NoteNotebookDelete 删除日记本（软删除；记录随本子隐藏）
func NoteNotebookDelete(ctx context.Context, userId string, req *native.NoteNotebookDeleteReq) *models.Err {
	nb, e := loadNoteNotebook(req.GetId())
	if e != nil {
		return e
	}
	_, _, canManage, aerr := noteNotebookAccess(userId, nb)
	if aerr != nil {
		return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	if !canManage {
		return noteDeniedErr("只有日记本创建者可以删除这个日记本")
	}
	if derefBool(nb.Builtin) {
		return noteParamErr("内置待办日记本不能删除")
	}
	if nb.DeletedAt != nil {
		return nil
	}
	if err := db.NoteNotebookUpdate(req.GetId(), map[string]any{"deleted_at": time.Now()}); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// ===== 记录 =====

// NoteEntryListView 记录列表（含跨本搜索、日历区间、回收站）
func NoteEntryListView(ctx context.Context, userId string, req *native.NoteEntryListReq) ([]*native.NoteEntryView, int32, *models.Err) {
	page, pageSize := normalizePage(req.GetPage(), req.GetPageSize())
	scope, notebookID, e := resolveNoteEntryScope(userId, req)
	if e != nil {
		return nil, 0, e
	}
	filter := db.NoteEntryFilter{
		Scope:      scope,
		NotebookId: notebookID,
		Keyword:    strings.TrimSpace(req.GetKeyword()),
		Deleted:    req.GetDeleted(),
		Page:       page,
		PageSize:   pageSize,
	}
	if req.RangeStart != nil {
		t := req.RangeStart.AsTime()
		filter.RangeStart = &t
	}
	if req.RangeEnd != nil {
		t := req.RangeEnd.AsTime()
		filter.RangeEnd = &t
	}
	rows, total, err := db.NoteEntryList(filter)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	views, e := buildNoteEntryViews(userId, rows)
	if e != nil {
		return nil, 0, e
	}
	return views, int32(total), nil
}

// NoteEntryCreate 新建记录
func NoteEntryCreate(ctx context.Context, userId string, req *native.NoteEntryCreateReq) (uint32, *models.Err) {
	nb, e := loadNoteNotebook(req.GetNotebookId())
	if e != nil {
		return 0, e
	}
	if _, canWrite, _, aerr := noteNotebookAccess(userId, nb); aerr != nil {
		return 0, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	} else if !canWrite {
		return 0, noteDeniedErr("你没有权限往这个日记本里写记录")
	}
	kind := strings.TrimSpace(req.GetKind())
	if kind == "" {
		return 0, noteParamErr("记录类型不能为空")
	}
	payload := req.GetPayload()
	kind, payload, e = normalizeNoteEntryKindForNotebook(nb, kind, payload)
	if e != nil {
		return 0, e
	}
	if len(payload) > maxNotePayloadBytes {
		return 0, noteParamErr("记录内容太长")
	}
	if req.GetReplyToEntryId() > 0 {
		if e := checkNoteReplyTarget(req.GetReplyToEntryId(), req.GetNotebookId()); e != nil {
			return 0, e
		}
	}
	if e := validateNoteAttachments(userId, nb, req.GetAttachmentIds()); e != nil {
		return 0, e
	}
	row := &entity.NoteEntryORM{
		UserId:         strPtrValue(userId),
		NotebookId:     req.NotebookId,
		Kind:           strPtrValue(kind),
		Payload:        strPtrValue(payload),
		ReplyToEntryId: req.ReplyToEntryId,
		DisplayAt:      timestampTime(req.DisplayAt),
		ExternalSource: req.ExternalSource,
		ExternalId:     req.ExternalId,
	}
	if err := db.NoteEntryCreate(row); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if len(req.GetAttachmentIds()) > 0 {
		if err := db.NoteEntryReplaceAttachments(derefUint32(row.Id), req.GetAttachmentIds()); err != nil {
			return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
	}
	return derefUint32(row.Id), nil
}

// NoteEntryUpdate 编辑记录（含乐观锁）
func NoteEntryUpdate(ctx context.Context, userId string, req *native.NoteEntryUpdateReq) *models.Err {
	entry, nb, e := loadNoteEntryWithNotebook(req.GetId())
	if e != nil {
		return e
	}
	if entry.DeletedAt != nil {
		return noteParamErr("记录在回收站里，不能编辑")
	}
	_, canWrite, _, aerr := noteNotebookAccess(userId, nb)
	if aerr != nil {
		return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	if !canWrite {
		return noteDeniedErr("你没有权限修改这条记录")
	}
	if req.ExpectedUpdatedAt != nil && !sameNoteTime(entry.UpdatedAt, req.ExpectedUpdatedAt.AsTime()) {
		return &models.Err{E: errors.New("这条记录已被其他设备修改，请刷新后再试"), C: native.RespCode_PARAMS_ERROR}
	}
	targetNotebookID := derefUint32(entry.NotebookId)
	if req.NotebookId != nil && req.GetNotebookId() != targetNotebookID {
		target, e := loadNoteNotebook(req.GetNotebookId())
		if e != nil {
			return e
		}
		if _, w, _, aerr := noteNotebookAccess(userId, target); aerr != nil {
			return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
		} else if !w {
			return noteDeniedErr("你没有权限写入目标日记本")
		}
		targetNotebookID = req.GetNotebookId()
	}
	updates := map[string]any{}
	if req.NotebookId != nil {
		updates["notebook_id"] = targetNotebookID
	}
	if req.Kind != nil {
		kind := strings.TrimSpace(req.GetKind())
		if kind == "" {
			return noteParamErr("记录类型不能为空")
		}
		updates["kind"] = kind
	}
	if req.Payload != nil {
		if len(req.GetPayload()) > maxNotePayloadBytes {
			return noteParamErr("记录内容太长")
		}
		updates["payload"] = req.GetPayload()
	}
	if req.ReplyToEntryId != nil {
		if req.GetReplyToEntryId() > 0 {
			if e := checkNoteReplyTarget(req.GetReplyToEntryId(), targetNotebookID); e != nil {
				return e
			}
		}
		updates["reply_to_entry_id"] = req.GetReplyToEntryId()
	}
	if req.ResetDisplayAt != nil && req.GetResetDisplayAt() {
		updates["display_at"] = nil
	} else if req.DisplayAt != nil {
		t := req.DisplayAt.AsTime()
		updates["display_at"] = t
	}
	if len(req.GetAttachmentIds()) > 0 {
		nbTarget, e := loadNoteNotebook(targetNotebookID)
		if e != nil {
			return e
		}
		if e := validateNoteAttachments(userId, nbTarget, req.GetAttachmentIds()); e != nil {
			return e
		}
		if err := db.NoteEntryReplaceAttachments(req.GetId(), req.GetAttachmentIds()); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
	}
	if len(updates) == 0 {
		return nil
	}
	if err := db.NoteEntryUpdate(req.GetId(), updates); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// NoteEntryDelete 移入回收站
func NoteEntryDelete(ctx context.Context, userId string, req *native.NoteEntryDeleteReq) *models.Err {
	entry, nb, e := loadNoteEntryWithNotebook(req.GetId())
	if e != nil {
		return e
	}
	if _, canWrite, _, aerr := noteNotebookAccess(userId, nb); aerr != nil {
		return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	} else if !canWrite {
		return noteDeniedErr("你没有权限删除这条记录")
	}
	if entry.DeletedAt != nil {
		return nil
	}
	if err := db.NoteEntryDelete(req.GetId()); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// NoteEntryRestore 从回收站恢复
func NoteEntryRestore(ctx context.Context, userId string, req *native.NoteEntryRestoreReq) *models.Err {
	entry, nb, e := loadNoteEntryWithNotebook(req.GetId())
	if e != nil {
		return e
	}
	if _, canWrite, _, aerr := noteNotebookAccess(userId, nb); aerr != nil {
		return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	} else if !canWrite {
		return noteDeniedErr("你没有权限恢复这条记录")
	}
	if entry.DeletedAt == nil {
		return nil
	}
	if err := db.NoteEntryRestore(req.GetId()); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// NoteEntryPurge 彻底删除
func NoteEntryPurge(ctx context.Context, userId string, req *native.NoteEntryPurgeReq) *models.Err {
	entry, nb, e := loadNoteEntryWithNotebook(req.GetId())
	if e != nil {
		return e
	}
	if _, canWrite, _, aerr := noteNotebookAccess(userId, nb); aerr != nil {
		return &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	} else if !canWrite {
		return noteDeniedErr("你没有权限彻底删除这条记录")
	}
	if entry.DeletedAt == nil {
		return noteParamErr("只能彻底删除回收站里的记录")
	}
	if err := db.NoteEntryPurge(req.GetId()); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// ===== 内部辅助 =====

func normalizePage(page, pageSize int32) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultNotePageSize
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return int(page), int(pageSize)
}

func noteParamErr(msg string) *models.Err {
	return &models.Err{E: errors.New(msg), C: native.RespCode_PARAMS_ERROR}
}

func noteDeniedErr(msg string) *models.Err {
	return &models.Err{E: errors.New(msg), C: native.RespCode_PERMISSION_DENIED}
}

func loadNoteNotebook(id uint32) (*entity.NoteNotebookORM, *models.Err) {
	if id == 0 {
		return nil, noteParamErr("缺少日记本 id")
	}
	row, err := db.NoteNotebookGet(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("日记本不存在"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if row.DeletedAt != nil {
		return nil, &models.Err{E: errors.New("日记本已删除"), C: native.RespCode_NOT_FOUND}
	}
	return row, nil
}

func loadNoteEntryWithNotebook(id uint32) (*entity.NoteEntryORM, *entity.NoteNotebookORM, *models.Err) {
	if id == 0 {
		return nil, nil, noteParamErr("缺少记录 id")
	}
	entry, err := db.NoteEntryGet(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, &models.Err{E: errors.New("记录不存在"), C: native.RespCode_NOT_FOUND}
		}
		return nil, nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	nb, e := loadNoteNotebook(derefUint32(entry.NotebookId))
	if e != nil {
		return nil, nil, e
	}
	return entry, nb, nil
}

// noteNotebookAccess 返回 (可读, 可写, 可管理, error)
func noteNotebookAccess(userId string, nb *entity.NoteNotebookORM) (bool, bool, bool, error) {
	if nb == nil {
		return false, false, false, nil
	}
	owner := derefStr(nb.UserId)
	groupID := derefUint32(nb.GroupId)
	if groupID == 0 {
		mine := owner == userId
		return mine, mine, mine, nil
	}
	access, err := GroupAccessFor(userId, groupID)
	if err != nil || access == nil {
		return false, false, false, err
	}
	canWrite := access.CanWrite()
	canManage := owner == userId || access.IsOwner()
	return true, canWrite, canManage, nil
}

func resolveNoteShareTarget(userId string, scope native.DataScope, groupId uint32) (uint32, *models.Err) {
	switch scope {
	case native.DataScope_DATA_SCOPE_UNSPECIFIED, native.DataScope_DATA_SCOPE_PRIVATE:
		return 0, nil
	case native.DataScope_DATA_SCOPE_GROUP:
		if groupId == 0 {
			return 0, noteParamErr("共享到群组需要指定群组")
		}
		if e := requireGroupWriteAccess(userId, groupId, "共享日记本"); e != nil {
			return 0, e
		}
		return groupId, nil
	default:
		return 0, noteParamErr("日记本不支持这个共享范围")
	}
}

func resolveNoteEntryScope(userId string, req *native.NoteEntryListReq) (db.DataScope, uint32, *models.Err) {
	if req.GetNotebookId() > 0 {
		nb, e := loadNoteNotebook(req.GetNotebookId())
		if e != nil {
			return db.DataScope{}, 0, e
		}
		canRead, _, _, aerr := noteNotebookAccess(userId, nb)
		if aerr != nil {
			return db.DataScope{}, 0, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
		}
		if !canRead {
			return db.DataScope{}, 0, noteDeniedErr("你无权查看这个日记本")
		}
		// 已知本子可见：按本子 id 过滤，作用域放开到本人 + 全部群组即可，
		// 这样私密本和共享本走同一条查询路径。
		accesses, err := GroupAccessesOf(userId)
		if err != nil {
			return db.DataScope{}, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		ids := make([]uint32, 0, len(accesses))
		for _, a := range accesses {
			ids = append(ids, a.GroupId)
		}
		return db.AllScope(userId, ids...), req.GetNotebookId(), nil
	}
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return db.DataScope{}, 0, e
	}
	return scope, 0, nil
}

func checkNoteReplyTarget(target, notebookID uint32) *models.Err {
	targetEntry, targetNB, e := loadNoteEntryWithNotebook(target)
	if e != nil {
		return e
	}
	if derefUint32(targetEntry.NotebookId) != notebookID {
		return noteParamErr("只能引用同一个日记本里的记录")
	}
	_ = targetNB
	return nil
}

func validateNoteAttachments(userId string, nb *entity.NoteNotebookORM, ids []uint32) *models.Err {
	if len(ids) == 0 {
		return nil
	}
	groupID := derefUint32(nb.GroupId)
	seen := make(map[uint32]bool, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		row, err := db.AttachmentGetByIdAny(id)
		if err != nil {
			return noteParamErr("附件不存在")
		}
		if derefStr(row.UserId) == userId {
			continue
		}
		if groupID > 0 {
			ok, verr := db.AttachmentVisibleInGroup(id, groupID)
			if verr != nil {
				return &models.Err{E: verr, C: native.RespCode_DB_ERROR}
			}
			if ok {
				continue
			}
		}
		return noteDeniedErr("不能引用他人的附件")
	}
	return nil
}

func buildNoteNotebookViews(userId string, rows []entity.NoteNotebookORM) ([]*native.NoteNotebookView, *models.Err) {
	if len(rows) == 0 {
		return []*native.NoteNotebookView{}, nil
	}
	ids := make([]uint32, 0, len(rows))
	for i := range rows {
		ids = append(ids, derefUint32(rows[i].Id))
	}
	counts, err := db.NoteNotebookCountEntries(ids)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	ownerNames, e := noteOwnerNames(rowsOwnerIDs(rows))
	if e != nil {
		return nil, e
	}
	views := make([]*native.NoteNotebookView, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		canRead, canWrite, canManage, aerr := noteNotebookAccess(userId, row)
		if aerr != nil {
			return nil, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
		}
		if !canRead {
			continue
		}
		id := derefUint32(row.Id)
		count := int32(counts[id])
		view := &native.NoteNotebookView{
			Id:                 row.Id,
			Name:               row.Name,
			SortOrder:          row.SortOrder,
			GroupId:            row.GroupId,
			OwnerUserId:        row.UserId,
			AvatarAttachmentId: row.AvatarAttachmentId,
			EntryCount:         &count,
			CanWrite:           &canWrite,
			CanManage:          &canManage,
			DefaultKind:        row.DefaultKind,
			Builtin:            row.Builtin,
		}
		if name := ownerNames[derefStr(row.UserId)]; name != "" {
			view.OwnerName = strPtrValue(name)
		}
		if row.CreatedAt != nil {
			view.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.UpdatedAt != nil {
			view.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		views = append(views, view)
	}
	return views, nil
}

func buildNoteEntryViews(userId string, rows []entity.NoteEntryORM) ([]*native.NoteEntryView, *models.Err) {
	if len(rows) == 0 {
		return []*native.NoteEntryView{}, nil
	}
	entryIDs := make([]uint32, 0, len(rows))
	notebookIDs := make([]uint32, 0, len(rows))
	ownerIDs := make([]string, 0, len(rows))
	seenNB := map[uint32]bool{}
	for i := range rows {
		entryIDs = append(entryIDs, derefUint32(rows[i].Id))
		nbID := derefUint32(rows[i].NotebookId)
		if !seenNB[nbID] {
			seenNB[nbID] = true
			notebookIDs = append(notebookIDs, nbID)
		}
		ownerIDs = append(ownerIDs, derefStr(rows[i].UserId))
	}
	notebooks, err := db.NoteNotebookListByIds(notebookIDs)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	nbByID := make(map[uint32]*entity.NoteNotebookORM, len(notebooks))
	for i := range notebooks {
		nbByID[derefUint32(notebooks[i].Id)] = &notebooks[i]
	}
	canWriteByNB := make(map[uint32]bool, len(notebooks))
	for i := range notebooks {
		_, w, _, aerr := noteNotebookAccess(userId, &notebooks[i])
		if aerr != nil {
			return nil, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
		}
		canWriteByNB[derefUint32(notebooks[i].Id)] = w
	}
	ownerNames, e := noteOwnerNames(ownerIDs)
	if e != nil {
		return nil, e
	}
	attachIDsByEntry, err := db.NoteEntryAttachmentIDsBatch(entryIDs)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	allAttachIDs := make([]uint32, 0)
	for _, ids := range attachIDsByEntry {
		allAttachIDs = append(allAttachIDs, ids...)
	}
	attachRows, err := db.AttachmentListByIds(allAttachIDs)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	attachByID := make(map[uint32]*entity.AttachmentORM, len(attachRows))
	for _, row := range attachRows {
		attachByID[derefUint32(row.Id)] = row
	}
	views := make([]*native.NoteEntryView, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		nbID := derefUint32(row.NotebookId)
		view := &native.NoteEntryView{
			Id:             row.Id,
			NotebookId:     row.NotebookId,
			Kind:           row.Kind,
			Payload:        row.Payload,
			ReplyToEntryId: row.ReplyToEntryId,
			DeletedAt:      timestampOf(row.DeletedAt),
			OwnerUserId:    row.UserId,
			CanWrite:       boolPtr(canWriteByNB[nbID]),
			ExternalSource: row.ExternalSource,
			ExternalId:     row.ExternalId,
		}
		if name := ownerNames[derefStr(row.UserId)]; name != "" {
			view.OwnerName = strPtrValue(name)
		}
		if row.CreatedAt != nil {
			view.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.DisplayAt != nil {
			view.DisplayAt = timestamppb.New(*row.DisplayAt)
		}
		if row.UpdatedAt != nil {
			view.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		for _, aid := range attachIDsByEntry[derefUint32(row.Id)] {
			if a := attachByID[aid]; a != nil {
				view.Attachments = append(view.Attachments, attachmentViewOf(a))
			}
		}
		views = append(views, view)
	}
	return views, nil
}

func attachmentViewOf(row *entity.AttachmentORM) *native.AttachmentView {
	view := &native.AttachmentView{
		Id:     row.Id,
		Mime:   row.Mime,
		Size:   row.Size,
		Width:  row.Width,
		Height: row.Height,
	}
	if row.CreatedAt != nil {
		view.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	return view
}

func rowsOwnerIDs(rows []entity.NoteNotebookORM) []string {
	out := make([]string, 0, len(rows))
	for i := range rows {
		out = append(out, derefStr(rows[i].UserId))
	}
	return out
}

func noteOwnerNames(userIDs []string) (map[string]string, *models.Err) {
	out := make(map[string]string, len(userIDs))
	ids := make([]uint32, 0, len(userIDs))
	seen := map[uint32]bool{}
	for _, raw := range userIDs {
		if raw == "" || out[raw] != "" {
			continue
		}
		id, err := strconv.ParseUint(raw, 10, 32)
		if err != nil || seen[uint32(id)] {
			continue
		}
		seen[uint32(id)] = true
		ids = append(ids, uint32(id))
	}
	if len(ids) == 0 {
		return out, nil
	}
	users, err := db.UsersByIds(ids)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	for _, u := range users {
		key := strconv.FormatUint(uint64(derefUint32(u.Id)), 10)
		name := derefStr(u.Nickname)
		if strings.TrimSpace(name) == "" {
			name = derefStr(u.Username)
		}
		out[key] = name
	}
	return out, nil
}

func sameNoteTime(a *time.Time, b time.Time) bool {
	if a == nil {
		return false
	}
	// Postgres 的时间精度到微秒，SQLite 到纳秒；统一截到微秒再比较，
	// 既不让不同数据库的舍入误报冲突，也不会把一次真实的并发修改当成相等。
	return a.Truncate(time.Microsecond).Equal(b.Truncate(time.Microsecond))
}

func timestampTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}
