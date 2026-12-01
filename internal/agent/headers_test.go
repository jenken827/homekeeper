package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenCodeRequestHeaders(t *testing.T) {
	var chatUA, chatSession, chatAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chat/completions":
			chatUA = r.Header.Get("User-Agent")
			chatSession = r.Header.Get("x-opencode-session")
			chatAuth = r.Header.Get("Authorization")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{
					"message": map[string]any{"role": "assistant", "content": "ok"},
				}},
			})
		case "/go/v1/models":
			if got := r.Header.Get("User-Agent"); got != defaultUserAgent {
				t.Errorf("models User-Agent = %q, want %q", got, defaultUserAgent)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []any{map[string]any{"id": "deepseek-v4.1-flash"}},
			})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	cfg := Config{
		Provider:  "opencode-go",
		BaseURL:   server.URL,
		ModelsURL: server.URL + "/go/v1/models",
		APIKey:    "secret",
		Model:     "deepseek-v4.1-flash",
		SessionID: "session-123",
	}
	client := NewClient(cfg)
	if _, err := client.Complete(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if chatUA != "money-tracker/1.0" {
		t.Fatalf("User-Agent = %q", chatUA)
	}
	if chatSession != "session-123" {
		t.Fatalf("x-opencode-session = %q", chatSession)
	}
	if chatAuth != "Bearer secret" {
		t.Fatalf("Authorization = %q", chatAuth)
	}

	models, err := ListModels(context.Background(), cfg)
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(models) != 1 || models[0] != "deepseek-v4.1-flash" {
		t.Fatalf("models = %#v", models)
	}
}
