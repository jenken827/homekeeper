package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/mcp"
)

// geminiClient Google Gemini generateContent 客户端。
type geminiClient struct {
	cfg  Config
	http *http.Client
}

func newGeminiClient(cfg Config) *geminiClient {
	return &geminiClient{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *geminiClient) MaxRounds() int { return c.cfg.MaxRounds }

// geminiPart 内容片段
type geminiPart struct {
	Text string `json:"text,omitempty"`
	// inlineData 图片/音频
	InlineData *geminiInlineData `json:"inlineData,omitempty"`
	// functionCall 模型发起的工具调用
	FunctionCall *geminiFunctionCall `json:"functionCall,omitempty"`
	// functionResponse 工具结果
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

type geminiInlineData struct {
	MIMEType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiFunctionCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args,omitempty"`
}

type geminiFunctionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

func (c *geminiClient) Complete(ctx context.Context, messages []Message, tools []*mcp.Tool) (*Message, error) {
	system, contents := convertGeminiMessages(messages)

	body := map[string]any{
		"contents":         contents,
		"generationConfig": map[string]any{"temperature": 0.2},
	}
	if system != "" {
		body["systemInstruction"] = map[string]any{
			"parts": []geminiPart{{Text: system}},
		}
	}
	if len(tools) > 0 {
		declarations := make([]any, 0, len(tools))
		for _, tool := range tools {
			declaration := map[string]any{
				"name":        tool.Name,
				"description": tool.Description,
			}
			if parameters := sanitizeGeminiSchema(tool.Schema); parameters != nil {
				declaration["parameters"] = parameters
			}
			declarations = append(declarations, declaration)
		}
		body["tools"] = []any{map[string]any{"functionDeclarations": declarations}}
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/models/" + c.cfg.Model + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("x-goog-api-key", c.cfg.APIKey)
	}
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
		Candidates []struct {
			Content struct {
				Parts []geminiPart `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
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
	if len(parsed.Candidates) == 0 {
		return nil, fmt.Errorf("模型没有返回 candidates")
	}

	reply := &Message{Role: "assistant"}
	var textParts []string
	for _, part := range parsed.Candidates[0].Content.Parts {
		if part.Text != "" {
			textParts = append(textParts, part.Text)
		}
		if part.FunctionCall != nil {
			args, _ := json.Marshal(part.FunctionCall.Args)
			reply.ToolCalls = append(reply.ToolCalls, ToolCall{
				ID:   fmt.Sprintf("gemini_call_%d", len(reply.ToolCalls)+1),
				Type: "function",
				Function: FunctionCall{
					Name:      part.FunctionCall.Name,
					Arguments: string(args),
				},
			})
		}
	}
	reply.Content = strings.Join(textParts, "\n")
	return reply, nil
}

// convertGeminiMessages 统一消息 → system + contents。
func convertGeminiMessages(messages []Message) (string, []geminiContent) {
	var systemParts []string
	out := make([]geminiContent, 0, len(messages))
	callNames := make(map[string]string)

	appendContent := func(role string, parts []geminiPart) {
		if len(parts) == 0 {
			return
		}
		if len(out) > 0 && out[len(out)-1].Role == role {
			out[len(out)-1].Parts = append(out[len(out)-1].Parts, parts...)
			return
		}
		out = append(out, geminiContent{Role: role, Parts: parts})
	}

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			if text := contentText(msg.Content); text != "" {
				systemParts = append(systemParts, text)
			}
		case "user":
			appendContent("user", geminiUserParts(msg.Content))
		case "assistant":
			parts := make([]geminiPart, 0, 1+len(msg.ToolCalls))
			if text := contentText(msg.Content); text != "" {
				parts = append(parts, geminiPart{Text: text})
			}
			for _, call := range msg.ToolCalls {
				callNames[call.ID] = call.Function.Name
				args := map[string]any{}
				if strings.TrimSpace(call.Function.Arguments) != "" {
					_ = json.Unmarshal([]byte(call.Function.Arguments), &args)
				}
				parts = append(parts, geminiPart{FunctionCall: &geminiFunctionCall{
					Name: call.Function.Name,
					Args: args,
				}})
			}
			appendContent("model", parts)
		case "tool":
			name := callNames[msg.ToolCallID]
			if name == "" {
				name = "tool"
			}
			appendContent("user", []geminiPart{{FunctionResponse: &geminiFunctionResponse{
				Name: name,
				Response: map[string]any{
					"result": contentText(msg.Content),
				},
			}}})
		}
	}
	return strings.Join(systemParts, "\n"), out
}

// geminiUserParts 用户消息 → 文本 + inlineData
func geminiUserParts(content any) []geminiPart {
	switch value := content.(type) {
	case string:
		if value == "" {
			return nil
		}
		return []geminiPart{{Text: value}}
	case []ContentPart:
		parts := make([]geminiPart, 0, len(value))
		for _, part := range value {
			if part.Type == "text" && part.Text != "" {
				parts = append(parts, geminiPart{Text: part.Text})
				continue
			}
			if part.Type == "image_url" && part.ImageURL != nil {
				mediaType, data, ok := parseDataURL(part.ImageURL.URL)
				if ok {
					parts = append(parts, geminiPart{InlineData: &geminiInlineData{
						MIMEType: mediaType,
						Data:     data,
					}})
				}
			}
		}
		return parts
	default:
		text := contentText(content)
		if text == "" {
			return nil
		}
		return []geminiPart{{Text: text}}
	}
}

// sanitizeGeminiSchema 只保留 Gemini 支持的关键字。
func sanitizeGeminiSchema(schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	out := make(map[string]any)
	if value, ok := schema["type"].(string); ok && value != "" {
		out["type"] = value
	}
	if value, ok := schema["description"].(string); ok && value != "" {
		out["description"] = value
	}
	if values, ok := schema["enum"].([]any); ok && len(values) > 0 {
		out["enum"] = values
	}
	if properties, ok := schema["properties"].(map[string]any); ok {
		nested := make(map[string]any, len(properties))
		for name, raw := range properties {
			if property, ok := raw.(map[string]any); ok {
				nested[name] = sanitizeGeminiSchema(property)
			}
		}
		out["properties"] = nested
	}
	if required, ok := schema["required"].([]any); ok && len(required) > 0 {
		out["required"] = required
	}
	if items, ok := schema["items"].(map[string]any); ok {
		out["items"] = sanitizeGeminiSchema(items)
	}
	// 没有属性对象就没必要带 parameters（Gemini 对空 properties 会报错）
	if _, ok := out["properties"]; !ok {
		if out["type"] == "object" {
			return nil
		}
	}
	return out
}
