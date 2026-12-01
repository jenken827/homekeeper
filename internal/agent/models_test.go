package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHeuristicPlanPicksTiers(t *testing.T) {
	models := []string{
		"gpt-4o-mini", "gpt-4o", "text-embedding-3-small", "whisper-1",
	}
	plan := HeuristicPlan(models, "gpt-4o")
	if plan.Fallback != "gpt-4o" {
		t.Fatalf("fallback = %q, want gpt-4o", plan.Fallback)
	}
	if plan.Action != "gpt-4o-mini" {
		t.Fatalf("action = %q, want gpt-4o-mini", plan.Action)
	}
	if plan.Entity != "text-embedding-3-small" {
		t.Fatalf("entity = %q, want embedding model", plan.Entity)
	}
	if plan.Intent == "" || plan.Intent == "whisper-1" {
		t.Fatalf("intent = %q", plan.Intent)
	}
}

func TestAnalyzePlanParsesModelJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]any{
					"role": "assistant",
					"content": "```json\n{\"intent\":{\"model\":\"tiny-flash\",\"reason\":\"快\"}," +
						"\"entity\":{\"model\":\"bge-m3\",\"reason\":\"向量\"}," +
						"\"action\":{\"model\":\"mid-flash\",\"reason\":\"能调工具\"}," +
						"\"fallback\":{\"model\":\"big-pro\",\"reason\":\"最强\"}," +
						"\"summary\":\"按能力和价格分层\"}\n```",
				},
			}},
		})
	}))
	defer server.Close()

	plan := AnalyzePlan(context.Background(), Config{
		BaseURL: server.URL, APIKey: "k", Model: "big-pro",
	}, []string{"tiny-flash", "mid-flash", "big-pro", "bge-m3"})

	if plan.Intent != "tiny-flash" || plan.Entity != "bge-m3" ||
		plan.Action != "mid-flash" || plan.Fallback != "big-pro" {
		t.Fatalf("plan = %#v", plan)
	}
	if !strings.Contains(plan.Reason, "分层") {
		t.Fatalf("reason = %q", plan.Reason)
	}
}

func TestAnalyzePlanFallsBackWhenModelInventsID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]any{
					"role":    "assistant",
					"content": `{"intent":{"model":"does-not-exist"},"entity":{"model":"nope"},"action":{"model":"nope"},"fallback":{"model":"nope"}}`,
				},
			}},
		})
	}))
	defer server.Close()

	plan := AnalyzePlan(context.Background(), Config{
		BaseURL: server.URL, Model: "gpt-4o",
	}, []string{"gpt-4o-mini", "gpt-4o"})
	for _, model := range []string{plan.Intent, plan.Entity, plan.Action, plan.Fallback} {
		if model != "gpt-4o" && model != "gpt-4o-mini" {
			t.Fatalf("plan has unknown model %q: %#v", model, plan)
		}
	}
}

func TestBuildUserContentAddsImages(t *testing.T) {
	content := buildUserContent("小票", []Image{{Data: []byte{1, 2, 3}, MIMEType: "image/png"}})
	parts, ok := content.([]ContentPart)
	if !ok {
		t.Fatalf("content type = %T", content)
	}
	if len(parts) != 2 || parts[0].Text != "小票" {
		t.Fatalf("parts = %#v", parts)
	}
	if !strings.HasPrefix(parts[1].ImageURL.URL, "data:image/png;base64,") {
		t.Fatalf("image url = %q", parts[1].ImageURL.URL)
	}
}

func TestExtractSlots(t *testing.T) {
	slots := ExtractSlots("昨天用微信吃午饭花了 35.5 元")
	if !slots.HasAmount || slots.Amount != 35.5 {
		t.Fatalf("amount = %v/%v", slots.Amount, slots.HasAmount)
	}
	if slots.Payment != "微信" {
		t.Fatalf("payment = %q", slots.Payment)
	}
	if slots.Date == "" {
		t.Fatal("date empty")
	}
	if slots.Direction != "expense" {
		t.Fatalf("direction = %q", slots.Direction)
	}
}

func TestExtractSlotsTransferAndAccount(t *testing.T) {
	if got := ExtractSlots("从微信转 500 到招行").Direction; got != "transfer" {
		t.Fatalf("direction = %q", got)
	}
	if got := ExtractSlots("新开一张信用卡").Direction; got != "account" {
		t.Fatalf("direction = %q", got)
	}
	if got := ExtractSlots("收到工资 8000 元").Direction; got != "income" {
		t.Fatalf("direction = %q", got)
	}
}

func TestResolveModelIDSuffix(t *testing.T) {
	models := []string{"models/gemini-2.5-flash", "deepseek-ai/DeepSeek-V3"}
	if got := resolveModelID("gemini-2.5-flash", models); got != "models/gemini-2.5-flash" {
		t.Fatalf("got %q", got)
	}
	if got := resolveModelID("DeepSeek-V3", models); got != "deepseek-ai/DeepSeek-V3" {
		t.Fatalf("got %q", got)
	}
}

func TestTrimModelsDropsNonChatSpecials(t *testing.T) {
	models := []string{
		"deepseek-v4.1-flash", "gpt-6-luna-decision", "jev-1.14",
		"muse-spark-1.2-contributor", "text-embedding-3-small",
	}
	got := trimModels(models, "deepseek-v4.1-flash", 80)
	joined := strings.Join(got, ",")
	for _, bad := range []string{"decision", "jev-", "contributor"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("trimModels kept %q: %v", bad, got)
		}
	}
	if !strings.Contains(joined, "text-embedding-3-small") {
		t.Fatalf("trimModels dropped embedding: %v", got)
	}
}
