package archive

import (
	"encoding/json"
	"fmt"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/db"
)

type stepView struct {
	Tool    string `json:"tool"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	IsError bool   `json:"is_error"`
	IsWrite bool   `json:"is_write"`
}

type routeView struct {
	Intent        string `json:"Intent"`
	IntentModel   string `json:"IntentModel"`
	EntityModel   string `json:"EntityModel"`
	ExecutorModel string `json:"ExecutorModel"`
	FallbackModel string `json:"FallbackModel"`
	AutoModel     bool   `json:"AutoModel"`
}

func renderMarkdown(sessionID string, part int, rows []db.AiChatMessage) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AI 对话记录\n\n")
	fmt.Fprintf(&b, "- 会话：`%s`\n", sessionID)
	fmt.Fprintf(&b, "- 分段：第 %d 部分\n", part)
	if len(rows) > 0 {
		fmt.Fprintf(&b, "- 时间：%s ~ %s\n",
			rows[0].CreatedAt.Format("2006-01-02 15:04:05"),
			rows[len(rows)-1].CreatedAt.Format("2006-01-02 15:04:05"))
	}
	b.WriteString("\n---\n\n")

	for _, row := range rows {
		role := "助手"
		if row.Role == "user" {
			role = "用户"
		}
		fmt.Fprintf(&b, "## %s · %s\n\n", role, row.CreatedAt.Format("2006-01-02 15:04:05"))
		content := strings.TrimSpace(row.Content)
		if content == "" {
			content = "（无文字内容）"
		}
		b.WriteString(content)
		b.WriteString("\n")

		if strings.TrimSpace(row.StepsJSON) != "" && row.StepsJSON != "null" {
			var steps []stepView
			if err := json.Unmarshal([]byte(row.StepsJSON), &steps); err == nil && len(steps) > 0 {
				b.WriteString("\n**工具调用**\n\n")
				for _, step := range steps {
					name := step.Title
					if name == "" {
						name = step.Tool
					}
					mark := "·"
					if step.IsError {
						mark = "⚠"
					} else if step.IsWrite {
						mark = "✎"
					}
					fmt.Fprintf(&b, "- %s %s", mark, name)
					if step.Summary != "" {
						fmt.Fprintf(&b, "：%s", step.Summary)
					}
					b.WriteString("\n")
				}
			}
		}

		if strings.TrimSpace(row.RouteJSON) != "" && row.RouteJSON != "null" {
			var route routeView
			if err := json.Unmarshal([]byte(row.RouteJSON), &route); err == nil && route.AutoModel {
				fmt.Fprintf(&b, "\n> 意图：%s · 执行模型：`%s`\n",
					route.Intent, route.ExecutorModel)
			}
		}
		if row.IsError {
			b.WriteString("\n> ⚠ 本条为错误回执\n")
		}
		b.WriteString("\n---\n\n")
	}
	return b.String()
}
