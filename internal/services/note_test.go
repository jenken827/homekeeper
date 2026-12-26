package services

import (
	"context"
	"strconv"
	"testing"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func setupNoteTest(t *testing.T) (context.Context, string) {
	t.Helper()
	if _, err := db.NewTestDB("note_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	globals.DataDir = t.TempDir()
	u := &entity.UserORM{Username: sptr("alice"), Nickname: sptr("Alice"), PasswordHash: sptr("x")}
	if err := db.UserCreate(u); err != nil {
		t.Fatal(err)
	}
	return context.Background(), strconv.FormatUint(uint64(*u.Id), 10)
}

func TestNoteLifecycle(t *testing.T) {
	ctx, user := setupNoteTest(t)

	nbID, e := NoteNotebookCreate(ctx, user, &native.NoteNotebookCreateReq{Name: sptr("日常")})
	if e != nil {
		t.Fatalf("create notebook: %v", e)
	}
	if _, total, e := NoteNotebookListView(ctx, user, &native.NoteNotebookListReq{}); e != nil || total != 1 {
		t.Fatalf("notebook list: total=%d err=%v", total, e)
	}

	// 附件（任意文件）挂到记录上
	fileData := []byte("hello note file")
	attID, e := AttachmentSaveFile(ctx, user, fileData, "text/plain", "note")
	if e != nil {
		t.Fatalf("save file: %v", e)
	}
	entryID, e := NoteEntryCreate(ctx, user, &native.NoteEntryCreateReq{
		NotebookId:    u32ptr(nbID),
		Kind:          sptr("text"),
		Payload:       sptr(`{"text":"今天去公园"}`),
		AttachmentIds: []uint32{attID},
	})
	if e != nil {
		t.Fatalf("create entry: %v", e)
	}

	list, total, e := NoteEntryListView(ctx, user, &native.NoteEntryListReq{NotebookId: u32ptr(nbID)})
	if e != nil || total != 1 || len(list) != 1 {
		t.Fatalf("list: total=%d len=%d err=%v", total, len(list), e)
	}
	if list[0].UpdatedAt == nil || list[0].CreatedAt == nil {
		t.Fatalf("entry view missing timestamps: %v", list[0])
	}
	if len(list[0].GetAttachments()) != 1 || list[0].GetAttachments()[0].GetMime() != "text/plain" {
		t.Fatalf("attachments not returned: %v", list[0].GetAttachments())
	}
	if _, mime, e := AttachmentLoad(ctx, user, attID, false); e != nil || mime != "text/plain" {
		t.Fatalf("load generic attachment: mime=%s err=%v", mime, e)
	}

	// 搜索
	_, total, e = NoteEntryListView(ctx, user, &native.NoteEntryListReq{Keyword: sptr("公园")})
	if e != nil || total != 1 {
		t.Fatalf("search: total=%d err=%v", total, e)
	}

	// 编辑（带乐观锁）
	if e := NoteEntryUpdate(ctx, user, &native.NoteEntryUpdateReq{
		Id:                u32ptr(entryID),
		Payload:           sptr(`{"text":"今天去河边"}`),
		ExpectedUpdatedAt: list[0].UpdatedAt,
	}); e != nil {
		t.Fatalf("update: %v", e)
	}
	// 用旧时间戳再更新应当冲突
	if e := NoteEntryUpdate(ctx, user, &native.NoteEntryUpdateReq{
		Id:                u32ptr(entryID),
		Payload:           sptr(`{"text":"覆盖"}`),
		ExpectedUpdatedAt: list[0].UpdatedAt,
	}); e == nil {
		t.Fatal("旧 updated_at 应当触发冲突")
	}

	// 删除 -> 回收站 -> 恢复 -> 再删 -> 彻底删
	if e := NoteEntryDelete(ctx, user, &native.NoteEntryDeleteReq{Id: u32ptr(entryID)}); e != nil {
		t.Fatalf("delete: %v", e)
	}
	if _, total, e := NoteEntryListView(ctx, user, &native.NoteEntryListReq{NotebookId: u32ptr(nbID)}); e != nil || total != 0 {
		t.Fatalf("active list after delete: total=%d err=%v", total, e)
	}
	trash := true
	if _, total, e := NoteEntryListView(ctx, user, &native.NoteEntryListReq{NotebookId: u32ptr(nbID), Deleted: &trash}); e != nil || total != 1 {
		t.Fatalf("trash list: total=%d err=%v", total, e)
	}
	if e := NoteEntryRestore(ctx, user, &native.NoteEntryRestoreReq{Id: u32ptr(entryID)}); e != nil {
		t.Fatalf("restore: %v", e)
	}
	if e := NoteEntryDelete(ctx, user, &native.NoteEntryDeleteReq{Id: u32ptr(entryID)}); e != nil {
		t.Fatalf("delete again: %v", e)
	}
	if e := NoteEntryPurge(ctx, user, &native.NoteEntryPurgeReq{Id: u32ptr(entryID)}); e != nil {
		t.Fatalf("purge: %v", e)
	}
	if _, _, e := loadNoteEntryWithNotebook(entryID); e == nil {
		t.Fatal("彻底删除后不应还能加载")
	}
}

func TestNoteNotebookShare(t *testing.T) {
	ctx, alice := setupNoteTest(t)
	bobUser := &entity.UserORM{Username: sptr("bob"), Nickname: sptr("Bob"), PasswordHash: sptr("x")}
	if err := db.UserCreate(bobUser); err != nil {
		t.Fatal(err)
	}
	bob := strconv.FormatUint(uint64(*bobUser.Id), 10)
	carolUser := &entity.UserORM{Username: sptr("carol"), Nickname: sptr("Carol"), PasswordHash: sptr("x")}
	if err := db.UserCreate(carolUser); err != nil {
		t.Fatal(err)
	}
	carol := strconv.FormatUint(uint64(*carolUser.Id), 10)

	view, e := GroupCreate(ctx, alice, &native.GroupCreateReq{Name: sptr("家")})
	if e != nil {
		t.Fatal(e)
	}
	groupID := view.GetGroups()[0].GetId()
	if e := GroupAddMember(ctx, alice, &native.GroupAddMemberReq{GroupId: u32ptr(groupID), Username: sptr("bob"), Permission: permPtr(native.GroupPermission_GROUP_PERMISSION_WRITE)}); e != nil {
		t.Fatal(e)
	}
	if e := GroupAddMember(ctx, alice, &native.GroupAddMemberReq{GroupId: u32ptr(groupID), Username: sptr("carol"), Permission: permPtr(native.GroupPermission_GROUP_PERMISSION_READ)}); e != nil {
		t.Fatal(e)
	}

	nbID, e := NoteNotebookCreate(ctx, alice, &native.NoteNotebookCreateReq{
		Name: sptr("家庭共享"), Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP), GroupId: u32ptr(groupID),
	})
	if e != nil {
		t.Fatalf("share notebook: %v", e)
	}
	entryID, e := NoteEntryCreate(ctx, alice, &native.NoteEntryCreateReq{
		NotebookId: u32ptr(nbID), Kind: sptr("text"), Payload: sptr(`{"text":"今晚吃什么"}`),
	})
	if e != nil {
		t.Fatalf("alice create: %v", e)
	}
	// bob 可写，能读也能写
	if _, total, e := NoteEntryListView(ctx, bob, &native.NoteEntryListReq{NotebookId: u32ptr(nbID)}); e != nil || total != 1 {
		t.Fatalf("bob list: total=%d err=%v", total, e)
	}
	if _, e := NoteEntryCreate(ctx, bob, &native.NoteEntryCreateReq{
		NotebookId: u32ptr(nbID), Kind: sptr("text"), Payload: sptr(`{"text":"吃火锅"}`),
	}); e != nil {
		t.Fatalf("bob write: %v", e)
	}
	// carol 只读：能看，不能写
	if _, total, e := NoteEntryListView(ctx, carol, &native.NoteEntryListReq{NotebookId: u32ptr(nbID)}); e != nil || total != 2 {
		t.Fatalf("carol list: total=%d err=%v", total, e)
	}
	if _, e := NoteEntryCreate(ctx, carol, &native.NoteEntryCreateReq{
		NotebookId: u32ptr(nbID), Kind: sptr("text"), Payload: sptr(`{"text":"只读不能写"}`),
	}); e == nil {
		t.Fatal("只读成员不应能新建记录")
	}
	// 非成员看不到
	if _, total, e := NoteEntryListView(ctx, "999", &native.NoteEntryListReq{NotebookId: u32ptr(nbID)}); e == nil || total != 0 {
		t.Fatalf("non-member should be denied: total=%d err=%v", total, e)
	}
	// bob 不能删除日记本，只有创建者可以
	if e := NoteNotebookDelete(ctx, bob, &native.NoteNotebookDeleteReq{Id: u32ptr(nbID)}); e == nil {
		t.Fatal("群组成员不应能删除别人创建的日记本")
	}
	if e := NoteEntryDelete(ctx, alice, &native.NoteEntryDeleteReq{Id: u32ptr(entryID)}); e != nil {
		t.Fatalf("alice delete: %v", e)
	}
}

func TestNoteEntryRejectsForeignAttachment(t *testing.T) {
	ctx, alice := setupNoteTest(t)
	bobUser := &entity.UserORM{Username: sptr("bob2"), Nickname: sptr("Bob"), PasswordHash: sptr("x")}
	if err := db.UserCreate(bobUser); err != nil {
		t.Fatal(err)
	}
	bob := strconv.FormatUint(uint64(*bobUser.Id), 10)
	nbID, e := NoteNotebookCreate(ctx, alice, &native.NoteNotebookCreateReq{Name: sptr("私密")})
	if e != nil {
		t.Fatal(e)
	}
	attID, e := AttachmentSaveFile(ctx, bob, []byte("bob file"), "text/plain", "note")
	if e != nil {
		t.Fatal(e)
	}
	if _, e := NoteEntryCreate(ctx, alice, &native.NoteEntryCreateReq{
		NotebookId: u32ptr(nbID), Kind: sptr("text"), Payload: sptr(`{}`), AttachmentIds: []uint32{attID},
	}); e == nil {
		t.Fatal("不应允许引用别人的附件")
	}
}
