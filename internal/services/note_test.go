package services

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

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
	if _, total, e := NoteNotebookListView(ctx, user, &native.NoteNotebookListReq{}); e != nil || total != 3 {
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

func TestNoteBuiltinTodoNotebook(t *testing.T) {
	ctx, user := setupNoteTest(t)
	list, _, e := NoteNotebookListView(ctx, user, &native.NoteNotebookListReq{})
	if e != nil {
		t.Fatal(e)
	}
	var builtin *native.NoteNotebookView
	for _, nb := range list {
		if nb.GetBuiltin() && nb.GetDefaultKind() == "todo" {
			builtin = nb
			break
		}
	}
	if builtin == nil || builtin.GetName() != "待办" {
		t.Fatalf("builtin notebook = %v", builtin)
	}

	entryID, e := NoteEntryCreate(ctx, user, &native.NoteEntryCreateReq{
		NotebookId: builtin.Id,
		Kind:       sptr("text"),
		Payload:    sptr(`{"text":"08.12 妈妈生日\n牛奶"}`),
	})
	if e != nil {
		t.Fatalf("create auto todo: %v", e)
	}
	entries, _, e := NoteEntryListView(ctx, user, &native.NoteEntryListReq{NotebookId: builtin.Id})
	if e != nil || len(entries) != 1 || entries[0].GetKind() != "todo" {
		t.Fatalf("auto todo entries = %v err=%v", entries, e)
	}
	var payload struct {
		Items []struct {
			Title string `json:"title"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(entries[0].GetPayload()), &payload); err != nil || len(payload.Items) != 2 {
		t.Fatalf("auto todo payload = %s err=%v", entries[0].GetPayload(), err)
	}
	if _, e := NoteEntryCreate(ctx, user, &native.NoteEntryCreateReq{
		NotebookId: builtin.Id,
		Kind:       sptr("table"),
		Payload:    sptr(`{"columns":[],"rows":[]}`),
	}); e == nil {
		t.Fatal("非待办类型不应能写进内置待办本")
	}
	if e := NoteNotebookDelete(ctx, user, &native.NoteNotebookDeleteReq{Id: builtin.Id}); e == nil {
		t.Fatal("内置待办本不应能删除")
	}
	if e := NoteNotebookUpdate(ctx, user, &native.NoteNotebookUpdateReq{
		Id:    builtin.Id,
		Scope: scopePtr(native.DataScope_DATA_SCOPE_PRIVATE),
	}); e == nil {
		t.Fatal("内置待办本不应能更改共享范围")
	}
	_ = entryID
}

func TestEnsureBuiltinTodoNotebookTakesOverExistingTodo(t *testing.T) {
	if _, err := db.NewTestDB("note_takeover_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	u := &entity.UserORM{Username: sptr("legacy"), Nickname: sptr("Legacy"), PasswordHash: sptr("x")}
	if err := db.GetDB().Create(u).Error; err != nil {
		t.Fatal(err)
	}
	userId := strconv.FormatUint(uint64(*u.Id), 10)
	ctx := context.Background()
	todoID, e := NoteNotebookCreate(ctx, userId, &native.NoteNotebookCreateReq{Name: sptr("TODO")})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if err := db.EnsureBuiltinNoteNotebookForUser(userId); err != nil {
			t.Fatalf("ensure builtin %d: %v", i, err)
		}
	}
	list, total, e := NoteNotebookListView(ctx, userId, &native.NoteNotebookListReq{})
	if e != nil || total != 2 || len(list) != 2 {
		t.Fatalf("list total=%d len=%d err=%v", total, len(list), e)
	}
	var todo *native.NoteNotebookView
	for _, nb := range list {
		if nb.GetId() == todoID {
			todo = nb
		}
	}
	if todo == nil || !todo.GetBuiltin() || todo.GetDefaultKind() != "todo" {
		t.Fatalf("takeover notebook = %v", list)
	}
}

func TestNoteBuiltinNotesNotebook(t *testing.T) {
	ctx, user := setupNoteTest(t)
	list, _, e := NoteNotebookListView(ctx, user, &native.NoteNotebookListReq{})
	if e != nil {
		t.Fatal(e)
	}
	var notes *native.NoteNotebookView
	for _, nb := range list {
		if nb.GetBuiltin() && nb.GetDefaultKind() == "" {
			notes = nb
			break
		}
	}
	if notes == nil || notes.GetName() != "随手记" {
		t.Fatalf("builtin notes notebook = %v", notes)
	}
	if list[0].GetId() != notes.GetId() {
		t.Fatalf("随手记本应排在第一位: %v", list)
	}

	// 内置随手记本支持所有记录类型
	for _, tc := range []struct{ kind, payload string }{
		{"text", `{"text":"今天去公园"}`},
		{"todo", `{"items":[{"id":"i1","title":"买牛奶"}]}`},
		{"table", `{"columns":[],"rows":[]}`},
	} {
		if _, e := NoteEntryCreate(ctx, user, &native.NoteEntryCreateReq{
			NotebookId: notes.Id, Kind: sptr(tc.kind), Payload: sptr(tc.payload),
		}); e != nil {
			t.Fatalf("create %s entry: %v", tc.kind, e)
		}
	}
	if e := NoteNotebookDelete(ctx, user, &native.NoteNotebookDeleteReq{Id: notes.Id}); e == nil {
		t.Fatal("内置随手记本不应能删除")
	}
	if e := NoteNotebookUpdate(ctx, user, &native.NoteNotebookUpdateReq{
		Id:    notes.Id,
		Scope: scopePtr(native.DataScope_DATA_SCOPE_PRIVATE),
	}); e == nil {
		t.Fatal("内置随手记本不应能更改共享范围")
	}
}

func TestEnsureBuiltinNotesNotebookTakesOverExisting(t *testing.T) {
	if _, err := db.NewTestDB("note_notes_takeover_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	u := &entity.UserORM{Username: sptr("legacy2"), Nickname: sptr("Legacy"), PasswordHash: sptr("x")}
	if err := db.GetDB().Create(u).Error; err != nil {
		t.Fatal(err)
	}
	userId := strconv.FormatUint(uint64(*u.Id), 10)
	ctx := context.Background()
	notesID, e := NoteNotebookCreate(ctx, userId, &native.NoteNotebookCreateReq{Name: sptr("随手记")})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if err := db.EnsureBuiltinNoteNotebookForUser(userId); err != nil {
			t.Fatalf("ensure builtin %d: %v", i, err)
		}
	}
	list, total, e := NoteNotebookListView(ctx, userId, &native.NoteNotebookListReq{})
	if e != nil || total != 2 || len(list) != 2 {
		t.Fatalf("list total=%d len=%d err=%v", total, len(list), e)
	}
	var notes *native.NoteNotebookView
	for _, nb := range list {
		if nb.GetId() == notesID {
			notes = nb
		}
	}
	if notes == nil || !notes.GetBuiltin() || notes.GetDefaultKind() != "" || notes.GetName() != "随手记" {
		t.Fatalf("takeover notebook = %v", list)
	}
}

func TestNoteReminderDateMath(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	d, ok := nextNoteReminderDate(now, 8, 12, true)
	if !ok || d.Format("2006-01-02") != "2027-08-12" {
		t.Fatalf("yearly next = %v ok=%v", d, ok)
	}
	d, ok = nextNoteReminderDate(now, 8, 12, false)
	if !ok || d.Format("2006-01-02") != "2026-08-12" {
		t.Fatalf("one-off = %v ok=%v", d, ok)
	}
	d, ok = nextNoteReminderDate(now, 2, 29, true)
	if !ok || d.Format("2006-01-02") != "2028-02-29" {
		t.Fatalf("leap yearly = %v ok=%v", d, ok)
	}
	if _, _, ok := parseNoteReminderDate("08.12妈妈生日"); !ok {
		t.Fatal("应接受紧接中文的 mm.dd")
	}
	if _, _, ok := parseNoteReminderDate("08.12.2026 生日"); ok {
		t.Fatal("不应接受点号年份")
	}
	if _, _, ok := parseNoteReminderDate("8.12 生日"); ok {
		t.Fatal("应严格使用两位月份")
	}
}

func TestNoteReminderList(t *testing.T) {
	ctx, user := setupNoteTest(t)
	nbList, _, e := NoteNotebookListView(ctx, user, &native.NoteNotebookListReq{})
	if e != nil {
		t.Fatal(e)
	}
	var todoNB *native.NoteNotebookView
	for _, nb := range nbList {
		if nb.GetBuiltin() && nb.GetDefaultKind() == "todo" {
			todoNB = nb
			break
		}
	}
	if todoNB == nil {
		t.Fatal("missing builtin todo notebook")
	}
	payload := `{"items":[
		{"id":"a","title":"08.12 妈妈生日","yearly":true},
		{"id":"b","title":"08.13 已完成的每年提醒","yearly":true,"done":true},
		{"id":"c","title":"12.31 跨年"},
		{"id":"d","title":"01.01 已完成","done":true},
		{"id":"e","title":"没有日期"}
	]}`
	if _, e := NoteEntryCreate(ctx, user, &native.NoteEntryCreateReq{
		NotebookId: todoNB.Id, Kind: sptr("todo"), Payload: sptr(payload),
	}); e != nil {
		t.Fatal(e)
	}
	reminders, total, e := NoteReminderListView(ctx, user, &native.NoteReminderListReq{
		Scope: native.DataScope_DATA_SCOPE_ALL.Enum(),
	})
	if e != nil || total != 3 || len(reminders) != 3 {
		t.Fatalf("reminders total=%d len=%d err=%v", total, len(reminders), e)
	}
	byID := map[string]*native.NoteReminder{}
	for _, r := range reminders {
		byID[r.GetItemId()] = r
	}
	if byID["c"] == nil || byID["c"].GetYearly() || byID["c"].GetNotebookName() != "待办" || byID["c"].GetOwnerName() != "Alice" {
		t.Fatalf("one-off reminder = %v", byID["c"])
	}
	if byID["b"] == nil || !byID["b"].GetYearly() {
		t.Fatalf("yearly done reminder should stay: %v", byID["b"])
	}
	if byID["d"] != nil || byID["e"] != nil {
		t.Fatalf("done one-off / undated item should be skipped: %v %v", byID["d"], byID["e"])
	}
	if byID["a"] == nil {
		t.Fatal("missing yearly reminder")
	}
	want, _ := nextNoteReminderDate(time.Now(), 8, 12, true)
	d, _ := time.ParseInLocation("2006-01-02", byID["a"].GetDueDate(), time.Local)
	if !want.Equal(d) {
		t.Fatalf("yearly due = %s, want %s", byID["a"].GetDueDate(), want.Format("2006-01-02"))
	}
}
