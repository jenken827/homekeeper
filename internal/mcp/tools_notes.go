package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func noteStrPtr(v string) *string { return &v }

// noteEntrySummary 给模型看的简短摘要（payload 仍是 JSON，模型需要细节可以再读）
func noteEntrySummary(kind, payload string) string {
	var m map[string]any
	_ = json.Unmarshal([]byte(payload), &m)
	switch kind {
	case "text":
		if s, ok := m["text"].(string); ok {
			return s
		}
	case "todo":
		var parts []string
		if title, ok := m["title"].(string); ok && title != "" {
			parts = append(parts, title)
		}
		if items, ok := m["items"].([]any); ok {
			for _, raw := range items {
				if item, ok := raw.(map[string]any); ok {
					if title, ok := item["title"].(string); ok {
						mark := "○"
						if done, _ := item["done"].(bool); done {
							mark = "✓"
						}
						parts = append(parts, mark+" "+title)
					}
				}
			}
		}
		return strings.Join(parts, "；")
	case "table":
		if title, ok := m["title"].(string); ok && title != "" {
			return title
		}
		return "表格"
	case "image", "audio", "file":
		if caption, ok := m["caption"].(string); ok && caption != "" {
			return caption
		}
		if name, ok := m["name"].(string); ok && name != "" {
			return name
		}
		return "[" + kind + "]"
	}
	return "[" + kind + "]"
}

func resolveNoteNotebook(ctx context.Context, userId, spec string, preferBuiltinTodo bool) (*native.NoteNotebookView, error) {
	list, _, e := services.NoteNotebookListView(ctx, userId, &native.NoteNotebookListReq{
		Scope:    native.DataScope_DATA_SCOPE_ALL.Enum(),
		Page:     ptrInt32(1),
		PageSize: ptrInt32(200),
	})
	if e != nil {
		return nil, e.E
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("还没有随手记日记本，请先在 App 的「记录」里新建一个")
	}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		if preferBuiltinTodo {
			for _, nb := range list {
				if nb.GetBuiltin() && nb.GetDefaultKind() == "todo" {
					return nb, nil
				}
			}
		}
		normal := make([]*native.NoteNotebookView, 0, len(list))
		for _, nb := range list {
			if !nb.GetBuiltin() {
				normal = append(normal, nb)
			}
		}
		if len(normal) == 1 {
			return normal[0], nil
		}
		if len(list) == 1 && !list[0].GetBuiltin() {
			return list[0], nil
		}
		names := make([]string, 0, len(list))
		for _, nb := range list {
			names = append(names, nb.GetName())
		}
		return nil, fmt.Errorf("有多个日记本，请指定 notebook（可选：%s）", strings.Join(names, "、"))
	}
	if id, err := strconv.ParseUint(spec, 10, 32); err == nil {
		for _, nb := range list {
			if nb.GetId() == uint32(id) {
				return nb, nil
			}
		}
	}
	for _, nb := range list {
		if nb.GetName() == spec {
			return nb, nil
		}
	}
	names := make([]string, 0, len(list))
	for _, nb := range list {
		names = append(names, nb.GetName())
	}
	return nil, fmt.Errorf("找不到日记本「%s」，现有日记本：%s", spec, strings.Join(names, "、"))
}

func toolNoteSearch() *Tool {
	return &Tool{
		Name:     "note_search",
		Title:    "搜索随手记",
		ReadOnly: true,
		Description: "按关键词搜索随手记（日记本里的文字/待办/表格等记录）。用户问「我之前记过什么」「那次旅行写的」「查一下随手记」时调用。" +
			"不传 notebook 就搜全部可达的日记本；返回记录 id、所属日记本、kind、摘要和原始 payload。" +
			"注意：随手记可能包含隐私，只在用户明确要查的时候搜，不要把无关的私密内容列出来。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"keyword":{"type":"string","description":"搜索关键词；空串表示列最近记录"},
				"notebook":{"type":"string","description":"可选：日记本名称或 id；不传=全部日记本"},
				"limit":{"type":"integer","description":"最多返回多少条，默认 20，最大 50"}
			}
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := strconv.FormatUint(uint64(call.Principal.UserID), 10)
			limit := call.IntOr("limit", 20, 50)
			notebookSpec := call.StrOr("notebook", "")
			notebookID := uint32(0)
			if notebookSpec != "" {
				nb, err := resolveNoteNotebook(ctx, userId, notebookSpec, false)
				if err != nil {
					return errorf("%v", err), nil
				}
				notebookID = nb.GetId()
			}
			list, total, e := services.NoteEntryListView(ctx, userId, &native.NoteEntryListReq{
				NotebookId: ptrUint32(notebookID),
				Keyword:    noteStrPtr(call.StrOr("keyword", "")),
				Scope:      native.DataScope_DATA_SCOPE_ALL.Enum(),
				Page:       ptrInt32(1),
				PageSize:   ptrInt32(int32(limit)),
			})
			if e != nil {
				return errorf("%s", e.E.Error()), nil
			}
			entries := make([]map[string]any, 0, len(list))
			for _, item := range list {
				when := ""
				if item.GetDisplayAt() != nil {
					when = item.GetDisplayAt().AsTime().Format(time.RFC3339)
				} else if item.GetCreatedAt() != nil {
					when = item.GetCreatedAt().AsTime().Format(time.RFC3339)
				}
				entries = append(entries, map[string]any{
					"entry_id":    item.GetId(),
					"notebook_id": item.GetNotebookId(),
					"kind":        item.GetKind(),
					"summary":     noteEntrySummary(item.GetKind(), item.GetPayload()),
					"payload":     item.GetPayload(),
					"time":        when,
				})
			}
			return jsonResult(map[string]any{
				"ok":      true,
				"total":   total,
				"entries": entries,
			}), nil
		},
	}
}

func toolNoteCreate() *Tool {
	return &Tool{
		Name:     "note_create",
		Title:    "新建随手记记录",
		ReadOnly: false,
		Description: "在随手记里新建一条记录。用户说「记一下……」「帮我写个日记」「记到随手记」时调用。" +
			"kind=text 时 text 是正文；kind=todo 时 text 每行是一条待办（服务端拆成 items）。" +
			"notebook 省略时：kind=todo 优先用内置待办本；其他情况只有一个普通日记本就用它，多个必须让用户指定。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"notebook":{"type":"string","description":"日记本名称或 id；省略=只有一个日记本时用它"},
				"kind":{"type":"string","enum":["text","todo"],"description":"缺省 text"},
				"text":{"type":"string","description":"kind=text 的正文；kind=todo 时每行一条待办"},
				"title":{"type":"string","description":"可选：待办清单标题"}
			},
			"required":["text"]
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := strconv.FormatUint(uint64(call.Principal.UserID), 10)
			text := strings.TrimSpace(call.StrOr("text", ""))
			if text == "" {
				return errorf("text 不能为空"), nil
			}
			kind := call.StrOr("kind", "text")
			var payload string
			switch kind {
			case "text":
				b, _ := json.Marshal(map[string]any{"text": text})
				payload = string(b)
			case "todo":
				items := make([]map[string]any, 0)
				stamp := time.Now().UnixMicro()
				for i, line := range strings.Split(text, "\n") {
					line = strings.TrimSpace(line)
					if line == "" {
						continue
					}
					items = append(items, map[string]any{
						"id":    fmt.Sprintf("i_%x_%d", stamp, i),
						"title": line,
						"done":  false,
					})
				}
				if len(items) == 0 {
					return errorf("todo 至少需要一条内容"), nil
				}
				body := map[string]any{"items": items}
				if title := strings.TrimSpace(call.StrOr("title", "")); title != "" {
					body["title"] = title
				}
				b, _ := json.Marshal(body)
				payload = string(b)
			default:
				return errorf("不支持的 kind：%s（只支持 text / todo）", kind), nil
			}
			nb, err := resolveNoteNotebook(ctx, userId, call.StrOr("notebook", ""), kind == "todo")
			if err != nil {
				return errorf("%v", err), nil
			}
			id, e := services.NoteEntryCreate(ctx, userId, &native.NoteEntryCreateReq{
				NotebookId: ptrUint32(nb.GetId()),
				Kind:       noteStrPtr(kind),
				Payload:    noteStrPtr(payload),
			})
			if e != nil {
				return errorf("%s", e.E.Error()), nil
			}
			summary := noteEntrySummary(kind, payload)
			return jsonResult(map[string]any{
				"ok":            true,
				"entry_id":      id,
				"notebook_id":   nb.GetId(),
				"human_summary": fmt.Sprintf("已记到「%s」：%s", nb.GetName(), summary),
			}), nil
		},
	}
}
