package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/mcp"
)

// fakeLLM 按顺序返回预置响应，并记录收到的请求
type fakeLLM struct {
	responses []map[string]any
	requests  []map[string]any
}

func (f *fakeLLM) server(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		f.requests = append(f.requests, req)
		if len(f.responses) == 0 {
			t.Errorf("模型被调用次数超出预期")
			return
		}
		resp := f.responses[0]
		f.responses = f.responses[1:]
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
}

func textReply(s string) map[string]any {
	return map[string]any{
		"choices": []any{map[string]any{
			"message": map[string]any{"role": "assistant", "content": s},
		}},
	}
}

func toolReply(id, name, args string) map[string]any {
	return map[string]any{
		"choices": []any{map[string]any{
			"message": map[string]any{
				"role": "assistant",
				"tool_calls": []any{map[string]any{
					"id": id, "type": "function",
					"function": map[string]any{"name": name, "arguments": args},
				}},
			},
		}},
	}
}

func fakeTool(name string, hits *int) *mcp.Tool {
	return &mcp.Tool{
		Name:        name,
		Description: "测试工具",
		Schema:      map[string]any{"type": "object"},
		ReadOnly:    true,
		Handler: func(ctx context.Context, call *mcp.Call) (*mcp.Result, error) {
			*hits++
			return &mcp.Result{
				Structured: map[string]any{"human_summary": "已查：" + call.Args["keyword"].(string)},
			}, nil
		},
	}
}

func TestRunCallsToolThenReplies(t *testing.T) {
	hits := 0
	tools := []*mcp.Tool{fakeTool("inventory_search", &hits)}
	llm := &fakeLLM{responses: []map[string]any{
		toolReply("call_1", "inventory_search", `{"keyword":"馒头"}`),
		textReply("馒头还没买过，家里没有。"),
	}}
	srv := llm.server(t)
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, APIKey: "k", Model: "m"})
	res, err := Run(context.Background(), client, tools, &mcp.Principal{UserID: 1, AllowRead: true}, mcp.Settings{}, Input{Text: "家里还有馒头吗"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Reply != "馒头还没买过，家里没有。" {
		t.Fatalf("reply = %q", res.Reply)
	}
	if hits != 1 {
		t.Fatalf("工具被调用 %d 次，期望 1", hits)
	}
	if len(res.Steps) != 1 || res.Steps[0].Tool != "inventory_search" {
		t.Fatalf("steps = %#v", res.Steps)
	}
	if res.Steps[0].Summary != "已查：馒头" {
		t.Fatalf("summary = %q", res.Steps[0].Summary)
	}

	// 第二次请求里必须带上工具结果
	if len(llm.requests) != 2 {
		t.Fatalf("模型被调用 %d 次，期望 2", len(llm.requests))
	}
	msgs, _ := llm.requests[1]["messages"].([]any)
	foundToolMsg := false
	for _, raw := range msgs {
		m, _ := raw.(map[string]any)
		if m["role"] == "tool" {
			foundToolMsg = true
			if id, _ := m["tool_call_id"].(string); id != "call_1" {
				t.Fatalf("tool_call_id = %q", id)
			}
			if body, _ := m["content"].(string); !strings.Contains(body, "已查：馒头") {
				t.Fatalf("工具结果没回传: %q", body)
			}
		}
	}
	if !foundToolMsg {
		t.Fatal("第二轮消息里没有 role=tool")
	}
}

func TestRunStopsAtMaxRounds(t *testing.T) {
	hits := 0
	tools := []*mcp.Tool{fakeTool("inventory_search", &hits)}
	llm := &fakeLLM{responses: []map[string]any{
		toolReply("c1", "inventory_search", `{"keyword":"a"}`),
		toolReply("c2", "inventory_search", `{"keyword":"b"}`),
	}}
	srv := llm.server(t)
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, APIKey: "k", Model: "m", MaxRounds: 2})
	res, err := Run(context.Background(), client, tools, &mcp.Principal{UserID: 1}, mcp.Settings{}, Input{Text: "循环"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(res.Reply, "轮次用尽") {
		t.Fatalf("reply = %q", res.Reply)
	}
	if hits != 2 {
		t.Fatalf("工具被调用 %d 次，期望 2", hits)
	}
}

func TestRunUnknownToolDoesNotCrash(t *testing.T) {
	hits := 0
	tools := []*mcp.Tool{fakeTool("inventory_search", &hits)}
	llm := &fakeLLM{responses: []map[string]any{
		toolReply("c1", "delete_everything", `{}`),
		textReply("没有这个能力。"),
	}}
	srv := llm.server(t)
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, APIKey: "k", Model: "m"})
	res, err := Run(context.Background(), client, tools, &mcp.Principal{UserID: 1}, mcp.Settings{}, Input{Text: "删库"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Steps[0].IsError != true {
		t.Fatalf("未知工具应标记错误: %#v", res.Steps[0])
	}
	if res.Reply != "没有这个能力。" {
		t.Fatalf("reply = %q", res.Reply)
	}
}

func TestRunBadJSONArguments(t *testing.T) {
	hits := 0
	tools := []*mcp.Tool{fakeTool("inventory_search", &hits)}
	llm := &fakeLLM{responses: []map[string]any{
		toolReply("c1", "inventory_search", `{not json`),
		textReply("参数有误。"),
	}}
	srv := llm.server(t)
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, APIKey: "k", Model: "m"})
	res, err := Run(context.Background(), client, tools, &mcp.Principal{UserID: 1}, mcp.Settings{}, Input{Text: "坏参数"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !res.Steps[0].IsError || hits != 0 {
		t.Fatalf("坏参数不该执行工具: steps=%#v hits=%d", res.Steps, hits)
	}
}

func TestTodayContextCarriesDate(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 30, 0, 0, time.Local)
	hint := todayContext(now)
	for _, want := range []string{"2026-12-10", "周四"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("todayContext 缺少 %q：%s", want, hint)
		}
	}
}
