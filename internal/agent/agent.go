package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/mcp"
)

// Config 模型接入配置（OpenAI 兼容 /chat/completions）
type Config struct {
	// BaseURL 形如 https://api.example.com/v1（不带 /chat/completions）
	BaseURL string
	// APIKey 模型服务的密钥
	APIKey string
	// Model 模型名
	Model string
	// MaxRounds 最多几轮工具调用（防死循环）
	MaxRounds int
	// Timeout 单轮请求超时
	Timeout time.Duration
}

func (c Config) normalized() Config {
	if c.MaxRounds <= 0 {
		c.MaxRounds = 4
	}
	if c.Timeout <= 0 {
		c.Timeout = 60 * time.Second
	}
	return c
}

// Message OpenAI 兼容的消息子集
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall 模型发起的一次工具调用
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall 工具名与参数（参数是 JSON 字符串）
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Client 最小可用的 OpenAI 兼容客户端
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient 构造客户端
func NewClient(cfg Config) *Client {
	cfg = cfg.normalized()
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

// Complete 跑一轮对话
func (c *Client) Complete(ctx context.Context, messages []Message, tools []*mcp.Tool) (*Message, error) {
	body := map[string]any{
		"model":       c.cfg.Model,
		"messages":    messages,
		"temperature": 0.2,
	}
	if len(tools) > 0 {
		defs := make([]any, 0, len(tools))
		for _, tool := range tools {
			defs = append(defs, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        tool.Name,
					"description": tool.Description,
					"parameters":  tool.Schema,
				},
			})
		}
		body["tools"] = defs
		body["tool_choice"] = "auto"
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用模型失败: %w", err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("模型返回 %d: %s", resp.StatusCode, truncate(string(payload), 300))
	}

	var parsed struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, fmt.Errorf("解析模型响应失败: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, fmt.Errorf("模型报错: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("模型没有返回 choices")
	}
	msg := parsed.Choices[0].Message
	if msg.Role == "" {
		msg.Role = "assistant"
	}
	return &msg, nil
}

// RunResult 一次对话的结果
type RunResult struct {
	// Reply 最终回给用户的话
	Reply string `json:"reply"`
	// Steps 中间调用了哪些工具（前端展示"它查了什么"）
	Steps []Step `json:"steps"`
}

// Step 一次工具调用
type Step struct {
	Tool    string `json:"tool"`
	Summary string `json:"summary,omitempty"`
	IsError bool   `json:"is_error,omitempty"`
}

const systemPrompt = `你是家庭生活管家，帮用户记录和管理家里的物品与开支。

规则：
- 一律用中文回答，简短直接，不要寒暄。
- 用户说了买/用掉/放哪/快过期了，直接调工具，不要先反问细节。
- 金额一律用**元**（不是分）。
- 分类、账户、位置按名字匹配；工具返回"匹配到多个"或"没找到"时，把候选列给用户让他选，不要自己编一个。
- 只陈述工具返回的事实，不要编造库存或金额。
- 工具调用完，用一句话说清结果（例如"已记：挂面 2 包，放厨房柜子 A"）。`

// Run 跑一轮完整对话（模型 ↔ 工具循环）
func Run(ctx context.Context, client *Client, tools []*mcp.Tool, principal *mcp.Principal, settings mcp.Settings, userText string) (*RunResult, error) {
	byName := make(map[string]*mcp.Tool, len(tools))
	for _, tool := range tools {
		byName[tool.Name] = tool
	}

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userText},
	}
	result := &RunResult{Steps: []Step{}}

	for round := 0; round < client.cfg.MaxRounds; round++ {
		reply, err := client.Complete(ctx, messages, tools)
		if err != nil {
			return nil, err
		}
		messages = append(messages, *reply)

		if len(reply.ToolCalls) == 0 {
			result.Reply = strings.TrimSpace(reply.Content)
			if result.Reply == "" {
				result.Reply = "（模型没有返回内容）"
			}
			return result, nil
		}

		for _, call := range reply.ToolCalls {
			output, step := execTool(ctx, byName, principal, settings, call)
			result.Steps = append(result.Steps, step)
			messages = append(messages, Message{
				Role:       "tool",
				ToolCallID: call.ID,
				Content:    output,
			})
		}
	}

	result.Reply = "（工具调用轮次用尽，换个说法再试一次）"
	return result, nil
}

// execTool 执行一次工具调用，返回给模型的文本 + 给前端看的 step
func execTool(ctx context.Context, byName map[string]*mcp.Tool, principal *mcp.Principal, settings mcp.Settings, call ToolCall) (string, Step) {
	tool, ok := byName[call.Function.Name]
	if !ok {
		return fmt.Sprintf("没有名为 %s 的工具", call.Function.Name), Step{Tool: call.Function.Name, IsError: true}
	}

	var args map[string]any
	if strings.TrimSpace(call.Function.Arguments) != "" {
		if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
			return "参数不是合法 JSON: " + err.Error(), Step{Tool: tool.Name, IsError: true}
		}
	}

	out, err := tool.Handler(ctx, &mcp.Call{Args: args, Principal: principal, Settings: settings})
	if err != nil {
		return "工具执行出错: " + err.Error(), Step{Tool: tool.Name, IsError: true}
	}

	step := Step{Tool: tool.Name, IsError: out.IsError}
	if summary, ok := summaryOf(out.Structured); ok {
		step.Summary = summary
	}
	return renderResult(out), step
}

// summaryOf 从结构化结果里取 human_summary
func summaryOf(structured any) (string, bool) {
	m, ok := structured.(map[string]any)
	if !ok {
		return "", false
	}
	s, ok := m["human_summary"].(string)
	return s, ok
}

// renderResult 工具结果 → 给模型的文本
func renderResult(out *mcp.Result) string {
	if out.Structured != nil {
		if raw, err := json.Marshal(out.Structured); err == nil {
			return truncate(string(raw), 8000)
		}
	}
	for _, block := range out.Content {
		if block.Text != "" {
			return truncate(block.Text, 8000)
		}
	}
	return "（工具没有返回内容）"
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "…（已截断）"
}
