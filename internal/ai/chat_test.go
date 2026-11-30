package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// setupUser 建测试库 + 用户 + 账户
func setupUser(t *testing.T) string {
	t.Helper()
	if _, err := db.NewTestDB(fmt.Sprintf("ai_%d", time.Now().UnixNano())); err != nil {
		t.Fatalf("init db: %v", err)
	}
	username, passwordHash := "alice", "x"
	user := &entity.UserORM{Username: &username, PasswordHash: &passwordHash}
	if err := db.UserCreate(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	userId := fmt.Sprint(*user.Id)
	accountName := "微信"
	zero := int64(0)
	normal := int32(1)
	if err := db.AssetAccountCreate(&entity.AssetAccountORM{
		Name: &accountName, UserId: &userId, CurrentBalance: &zero, AccountType: &normal,
	}); err != nil {
		t.Fatalf("create account: %v", err)
	}
	return userId
}

func systemText(messages []any) string {
	for _, raw := range messages {
		msg, _ := raw.(map[string]any)
		if msg["role"] == "system" {
			if text, ok := msg["content"].(string); ok {
				return text
			}
		}
	}
	return ""
}

func TestChatRunsTieredPipeline(t *testing.T) {
	userId := setupUser(t)
	var sawIntent, sawEntity, sawTool bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		messages, _ := body["messages"].([]any)
		system := systemText(messages)
		reply := func(content string) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{
					"message": map[string]any{"role": "assistant", "content": content},
				}},
			})
		}
		switch {
		case strings.Contains(system, "意图分类器"):
			sawIntent = true
			reply(`{"intent":"log_expense","complexity":"simple","confidence":0.9}`)
		case strings.Contains(system, "实体对齐器"):
			sawEntity = true
			reply(`{"account":"微信","category":"餐饮","tags":[],"items":[]}`)
		case body["tools"] != nil:
			if !sawTool {
				sawTool = true
				_ = json.NewEncoder(w).Encode(map[string]any{
					"choices": []any{map[string]any{
						"message": map[string]any{
							"role": "assistant",
							"tool_calls": []any{map[string]any{
								"id": "c1", "type": "function",
								"function": map[string]any{
									"name":      "log_expense",
									"arguments": `{"amount":35.5,"category":"餐饮","account":"微信"}`,
								},
							}},
						},
					}},
				})
				return
			}
			reply("已记：餐饮 35.5 元（微信）")
		default:
			reply("{}")
		}
	}))
	defer server.Close()

	rt := services.AgentRuntime{
		Enabled: true, Provider: "custom", Protocol: "openai",
		BaseURL: server.URL, APIKey: "k", Model: "m",
		Vision: true, MaxRounds: 4, TimeoutSeconds: 30,
		AutoModel: true,
		Plan: &services.AgentModelPlan{
			Intent: "m", Entity: "m", Action: "m", Fallback: "m",
			Reason: "test",
		},
	}
	result, err := Chat(context.Background(), userId, rt, Input{Text: "昨天用微信吃饭 35.5 元"})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if !sawIntent || !sawEntity || !sawTool {
		t.Fatalf("pipeline missing calls: intent=%v entity=%v tool=%v", sawIntent, sawEntity, sawTool)
	}
	if result.Reply == "" || len(result.Steps) != 1 {
		t.Fatalf("result = %#v", result)
	}
	if result.Steps[0].Tool != "log_expense" || result.Steps[0].IsError {
		t.Fatalf("step = %#v", result.Steps[0])
	}
	if result.Route.Intent != "log_expense" || result.Route.ExecutorModel != "m" {
		t.Fatalf("route = %#v", result.Route)
	}

	// 工具真的写入了流水
	list, _, e := services.TransactionList(context.Background(), userId, &native.TransactionListReq{
		Page: ptrInt32(1), PageSize: ptrInt32(10),
	})
	if e != nil || len(list) != 1 {
		t.Fatalf("transactions: %v %#v", e, list)
	}
	if list[0].GetCategoryName() != "餐饮" || list[0].GetAssetAccountName() != "微信" {
		t.Fatalf("tx = %#v", list[0])
	}
}

func TestChatRejectsWhenDisabled(t *testing.T) {
	userId := setupUser(t)
	if _, err := Chat(context.Background(), userId, services.AgentRuntime{}, Input{Text: "hi"}); err == nil {
		t.Fatal("expected error for disabled config")
	}
}
