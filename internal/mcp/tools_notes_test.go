package mcp

import (
	"context"
	"fmt"
	"testing"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func TestNoteCreateAndSearchTools(t *testing.T) {
	call := newTestCall(t, map[string]any{"notebook": "日常", "text": "今天去公园"})
	ctx := context.Background()
	userId := fmt.Sprintf("%d", call.Principal.UserID)
	if _, e := services.NoteNotebookCreate(ctx, userId, &native.NoteNotebookCreateReq{Name: noteStrPtr("日常")}); e != nil {
		t.Fatalf("create notebook: %v", e)
	}
	result, err := toolNoteCreate().Handler(ctx, call)
	if err != nil || result.IsError {
		t.Fatalf("note_create failed: %v %v", err, result.Content)
	}
	payload := result.Structured.(map[string]any)
	if payload["entry_id"] == nil || payload["human_summary"] == "" {
		t.Fatalf("unexpected result: %#v", payload)
	}

	searchCall := &Call{
		Args:      map[string]any{"keyword": "公园"},
		Principal: call.Principal,
		Settings:  call.Settings,
	}
	searchResult, err := toolNoteSearch().Handler(ctx, searchCall)
	if err != nil || searchResult.IsError {
		t.Fatalf("note_search failed: %v %v", err, searchResult.Content)
	}
	sp := searchResult.Structured.(map[string]any)
	if sp["total"] != int32(1) {
		t.Fatalf("total = %v, want 1", sp["total"])
	}
	entries, _ := sp["entries"].([]map[string]any)
	if len(entries) != 1 || entries[0]["summary"] != "今天去公园" {
		t.Fatalf("entries = %#v", sp["entries"])
	}
}

func TestNoteCreateTodo(t *testing.T) {
	call := newTestCall(t, map[string]any{"notebook": "待办本", "kind": "todo", "text": "牛奶\n鸡蛋", "title": "买菜"})
	ctx := context.Background()
	userId := fmt.Sprintf("%d", call.Principal.UserID)
	if _, e := services.NoteNotebookCreate(ctx, userId, &native.NoteNotebookCreateReq{Name: noteStrPtr("待办本")}); e != nil {
		t.Fatalf("create notebook: %v", e)
	}
	result, err := toolNoteCreate().Handler(ctx, call)
	if err != nil || result.IsError {
		t.Fatalf("note_create todo failed: %v %v", err, result.Content)
	}
}

func TestNoteCreateChoosesBuiltinTodo(t *testing.T) {
	call := newTestCall(t, map[string]any{"kind": "text", "text": "今天去公园"})
	ctx := context.Background()
	userId := fmt.Sprintf("%d", call.Principal.UserID)
	if _, e := services.NoteNotebookCreate(ctx, userId, &native.NoteNotebookCreateReq{Name: noteStrPtr("日常")}); e != nil {
		t.Fatalf("create notebook: %v", e)
	}
	list, _, e := services.NoteNotebookListView(ctx, userId, &native.NoteNotebookListReq{
		Scope: native.DataScope_DATA_SCOPE_ALL.Enum(),
	})
	if e != nil {
		t.Fatal(e)
	}
	var builtinID, normalID uint32
	for _, nb := range list {
		if nb.GetBuiltin() && nb.GetDefaultKind() == "todo" {
			builtinID = nb.GetId()
		} else if nb.GetName() == "日常" && !nb.GetBuiltin() {
			normalID = nb.GetId()
		}
	}
	if builtinID == 0 || normalID == 0 {
		t.Fatalf("notebooks = %v", list)
	}

	textCall := newTestCallFrom(call, map[string]any{"kind": "text", "text": "今天去公园"})
	textResult, err := toolNoteCreate().Handler(ctx, textCall)
	if err != nil || textResult.IsError {
		t.Fatalf("text create failed: %v %v", err, textResult.Content)
	}
	if got := textResult.Structured.(map[string]any)["notebook_id"]; got != normalID {
		t.Fatalf("text notebook = %v, want %d", got, normalID)
	}

	todoCall := newTestCallFrom(call, map[string]any{"kind": "todo", "text": "08.12 妈妈生日"})
	todoResult, err := toolNoteCreate().Handler(ctx, todoCall)
	if err != nil || todoResult.IsError {
		t.Fatalf("todo create failed: %v %v", err, todoResult.Content)
	}
	if got := todoResult.Structured.(map[string]any)["notebook_id"]; got != builtinID {
		t.Fatalf("todo notebook = %v, want %d", got, builtinID)
	}
}

func newTestCallFrom(base *Call, args map[string]any) *Call {
	return &Call{
		Args:      args,
		Principal: base.Principal,
		Settings:  base.Settings,
	}
}
