// Package archive 把全部 AI 对话写入服务端数据库，作为本地 200 条之外的服务端审计副本。
//
// WebDAV 归档由前端直接完成（含图片压缩、按月分片），服务端不接触网盘凭据。
package archive

import (
	"fmt"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
)

// RecordUser 记录用户消息（图片只记数量，不落原图）。
func RecordUser(userID, sessionID, text string, imageCount int) {
	if userID == "" || sessionID == "" {
		return
	}
	content := text
	if imageCount > 0 {
		if strings.TrimSpace(content) != "" {
			content += "\n\n"
		}
		content += fmt.Sprintf("（含 %d 张图片，原图未归档）", imageCount)
	}
	if _, err := db.AiChatAppend(userID, sessionID, "user", content, "", "", false); err != nil {
		llog.L().WithError(err).Warn("chat history: append user message failed")
	}
}

// RecordAssistant 记录模型回复或错误。
func RecordAssistant(userID, sessionID, text, stepsJSON, routeJSON string, isError bool) {
	if userID == "" || sessionID == "" {
		return
	}
	if _, err := db.AiChatAppend(userID, sessionID, "assistant", text, stepsJSON, routeJSON, isError); err != nil {
		llog.L().WithError(err).Warn("chat history: append assistant message failed")
	}
}
