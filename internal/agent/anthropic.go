package agent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/mcp"
)

// anthropicClient Anthropic Messages API（/messages）客户端。
type anthropicClient struct {
	cfg  Config
	http *http.Client
}

func newAnthropicClient(cfg Config) *anthropicClient {
	return &anthropicClient{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *anthropicClient) MaxRounds() int { return c.cfg.MaxRounds }

// anthropicBlock 内容块
type anthropicBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	// tool_use
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
	// tool_result
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
	// image
	Source *anthropicImageSource `json:"source,omitempty"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicMessage struct {
	Role    string           `json:"role"`
	Content []anthropicBlock `json:"content"`
}

func (c *anthropicClient) Complete(ctx context.Context, messages []Message, tools []*mcp.Tool) (*Message, error) {
	system, converted := convertAnthropicMessages(messages)

	body := map[string]any{
		"model":       c.cfg.Model,
		"max_tokens":  4096,
		"temperature": 0.2,
		"messages":    converted,
	}
	if system != "" {
		body["system"] = system
	}
	if len(tools) > 0 {
		defs := make([]any, 0, len(tools))
		for _, tool := range tools {
			defs = append(defs, map[string]any{
				"name":         tool.Name,
				"description":  tool.Description,
				"input_schema": tool.Schema,
			})
		}
		body["tools"] = defs
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.cfg.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	applyRequestHeaders(req, c.cfg)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用模型失败: %w", err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("模型返回 %d: %s", resp.StatusCode, truncate(string(payload), 300))
	}

	var parsed struct {
		Content []anthropicBlock `json:"content"`
		Error   *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, fmt.Errorf("解析模型响应失败: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, fmt.Errorf("模型报错: %s", parsed.Error.Message)
	}

	reply := &Message{Role: "assistant"}
	var textParts []string
	for _, block := range parsed.Content {
		switch block.Type {
		case "text":
			if block.Text != "" {
				textParts = append(textParts, block.Text)
			}
		case "tool_use":
			args := "{}"
			if len(block.Input) > 0 {
				args = string(block.Input)
			}
			reply.ToolCalls = append(reply.ToolCalls, ToolCall{
				ID:   block.ID,
				Type: "function",
				Function: FunctionCall{
					Name:      block.Name,
					Arguments: args,
				},
			})
		}
	}
	reply.Content = strings.Join(textParts, "\n")
	return reply, nil
}

// convertAnthropicMessages 把统一消息转成 Anthropic 的 system + messages。
func convertAnthropicMessages(messages []Message) (string, []anthropicMessage) {
	var systemParts []string
	out := make([]anthropicMessage, 0, len(messages))

	appendMessage := func(role string, blocks []anthropicBlock) {
		if len(blocks) == 0 {
			return
		}
		// Anthropic 允许同角色连续，但合并后更稳（tool_result 必须紧跟 assistant）
		if len(out) > 0 && out[len(out)-1].Role == role {
			out[len(out)-1].Content = append(out[len(out)-1].Content, blocks...)
			return
		}
		out = append(out, anthropicMessage{Role: role, Content: blocks})
	}

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			if text := contentText(msg.Content); text != "" {
				systemParts = append(systemParts, text)
			}
		case "user":
			appendMessage("user", anthropicUserBlocks(msg.Content))
		case "assistant":
			blocks := make([]anthropicBlock, 0, 1+len(msg.ToolCalls))
			if text := contentText(msg.Content); text != "" {
				blocks = append(blocks, anthropicBlock{Type: "text", Text: text})
			}
			for _, call := range msg.ToolCalls {
				input := json.RawMessage(call.Function.Arguments)
				if !json.Valid(input) {
					input = json.RawMessage("{}")
				}
				blocks = append(blocks, anthropicBlock{
					Type:  "tool_use",
					ID:    call.ID,
					Name:  call.Function.Name,
					Input: input,
				})
			}
			appendMessage("assistant", blocks)
		case "tool":
			if msg.ToolCallID == "" {
				continue
			}
			appendMessage("user", []anthropicBlock{{
				Type:      "tool_result",
				ToolUseID: msg.ToolCallID,
				Content:   contentText(msg.Content),
			}})
		}
	}
	return strings.Join(systemParts, "\n"), out
}

// anthropicUserBlocks 用户消息 → 文本 + 图片块
func anthropicUserBlocks(content any) []anthropicBlock {
	switch value := content.(type) {
	case string:
		if value == "" {
			return nil
		}
		return []anthropicBlock{{Type: "text", Text: value}}
	case []ContentPart:
		blocks := make([]anthropicBlock, 0, len(value))
		for _, part := range value {
			if part.Type == "text" && part.Text != "" {
				blocks = append(blocks, anthropicBlock{Type: "text", Text: part.Text})
				continue
			}
			if part.Type == "image_url" && part.ImageURL != nil {
				mediaType, data, ok := parseDataURL(part.ImageURL.URL)
				if ok {
					blocks = append(blocks, anthropicBlock{
						Type: "image",
						Source: &anthropicImageSource{
							Type: "base64", MediaType: mediaType, Data: data,
						},
					})
				}
			}
		}
		return blocks
	default:
		text := contentText(content)
		if text == "" {
			return nil
		}
		return []anthropicBlock{{Type: "text", Text: text}}
	}
}

// parseDataURL 解析 data:<mime>;base64,<data>
func parseDataURL(raw string) (string, string, bool) {
	if !strings.HasPrefix(raw, "data:") {
		return "", "", false
	}
	rest := strings.TrimPrefix(raw, "data:")
	comma := strings.IndexByte(rest, ',')
	if comma < 0 {
		return "", "", false
	}
	header := rest[:comma]
	if !strings.Contains(header, "base64") {
		return "", "", false
	}
	mediaType := strings.TrimSuffix(header, ";base64")
	mediaType = strings.TrimSuffix(mediaType, ";BASE64")
	if mediaType == "" {
		mediaType = "image/jpeg"
	}
	if _, err := base64.StdEncoding.DecodeString(rest[comma+1:]); err != nil {
		return "", "", false
	}
	return mediaType, rest[comma+1:], true
}
