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
