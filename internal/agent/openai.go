package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/mcp"
)

// openAIClient OpenAI 兼容 /chat/completions 客户端。
type openAIClient struct {
	cfg  Config
	http *http.Client
}

func newOpenAIClient(cfg Config) *openAIClient {
	return &openAIClient{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *openAIClient) MaxRounds() int { return c.cfg.MaxRounds }

// openAITemperature o 系列 / gpt-5 不接受 temperature，别硬塞
func openAITemperature(model string) (float64, bool) {
	lower := strings.ToLower(model)
	for _, prefix := range []string{"o1", "o3", "o4", "gpt-5"} {
		if strings.HasPrefix(lower, prefix) {
			return 0, false
		}
	}
	return 0.2, true
}

func (c *openAIClient) Complete(ctx context.Context, messages []Message, tools []*mcp.Tool) (*Message, error) {
	body := map[string]any{
		"model":    c.cfg.Model,
		"messages": messages,
	}
	if temperature, ok := openAITemperature(c.cfg.Model); ok {
		body["temperature"] = temperature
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
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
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
		return nil, errors.New("模型没有返回 choices")
	}
	msg := parsed.Choices[0].Message
	if msg.Role == "" {
		msg.Role = "assistant"
	}
	return &msg, nil
}
