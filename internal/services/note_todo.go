package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

const noteKindTodo = "todo"

// normalizeNoteEntryKindForNotebook 让带 default_kind 的日记本自动决定记录类型。
// 目前只有内置待办本：旧客户端发来的 text 会被转换成一条待办，其他类型直接拒绝。
func normalizeNoteEntryKindForNotebook(nb *entity.NoteNotebookORM, kind, payload string) (string, string, *models.Err) {
	defaultKind := strings.TrimSpace(derefStr(nb.DefaultKind))
	if defaultKind == "" || kind == defaultKind {
		return kind, payload, nil
	}
	if defaultKind == noteKindTodo && kind == "text" {
		converted, e := textPayloadToTodoPayload(payload)
		if e != nil {
			return "", "", e
		}
		return noteKindTodo, converted, nil
	}
	return "", "", noteParamErr("这个日记本只能记录待办")
}

func textPayloadToTodoPayload(payload string) (string, *models.Err) {
	var body struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(payload), &body); err != nil {
		return "", noteParamErr("记录内容格式不正确")
	}
	stamp := time.Now().UnixMicro()
	items := make([]map[string]any, 0)
	for i, line := range strings.Split(body.Text, "\n") {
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
		return "", noteParamErr("待办内容不能为空")
	}
	b, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		return "", &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
	}
	return string(b), nil
}
