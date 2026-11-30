package server

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/agent"
	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/mcp"
	"jenken827.com/jenken827/money-tracker/internal/services"
)

//go:embed web/index.html
var inventoryPage []byte

// webRoute 一个只读的库存页（App 还没有库存界面，先用它顶上）
func webRoute(mux *http.ServeMux) {
	mux.HandleFunc("/web", serveInventoryPage)
	mux.HandleFunc("/web/", serveInventoryPage)
	mux.HandleFunc("/web/api/inventory", serveInventoryAPI)
	mux.HandleFunc("/web/api/chat", serveChatAPI)
}

func serveInventoryPage(w http.ResponseWriter, r *http.Request) {
	// 只服务这一页；/web/ 下的其它路径不该继承页面
	if r.URL.Path != "/web" && r.URL.Path != "/web/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(inventoryPage)
}

// inventoryView 页面用的扁平结构（不复用 proto：这是展示层，不是业务契约）
type inventoryView struct {
	Name          string  `json:"name"`
	Qty           float64 `json:"qty"`
	Unit          string  `json:"unit"`
	Location      string  `json:"location"`
	Category      string  `json:"category"`
	ExpiresAt     string  `json:"expires_at"`
	ExpiresInDays int     `json:"expires_in"`
}

type inventoryResponse struct {
	Items           []inventoryView `json:"items"`
	Expiring        []inventoryView `json:"expiring"`
	KnownLocations  []string        `json:"known_locations"`
	KnownCategories []string        `json:"known_categories"`
	// ChatEnabled 页面据此决定要不要显示输入框
	ChatEnabled bool   `json:"chat_enabled"`
	GeneratedAt string `json:"generated_at"`
}

// authenticateToken Bearer 令牌 → 调用者身份
func authenticateToken(r *http.Request) (*mcp.Principal, bool) {
	token := bearerToken(r)
	if token == "" {
		return nil, false
	}
	row, err := db.McpTokenGetByHash(db.HashMcpToken(token))
	if err != nil {
		return nil, false
	}
	return &mcp.Principal{
		TokenID:    row.Id,
		UserID:     row.UserId,
		TokenName:  row.Name,
		AllowRead:  row.AllowRead,
		AllowWrite: row.AllowWrite,
	}, true
}

func serveInventoryAPI(w http.ResponseWriter, r *http.Request) {
	principal, ok := authenticateToken(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "令牌无效或已撤销")
		return
	}
	userId := strconv.FormatUint(uint64(principal.UserID), 10)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	rows, e := services.InventorySearch(ctx, userId, "", "", true)
	if e != nil {
		writeJSONError(w, http.StatusInternalServerError, e.E.Error())
		return
	}
	expiring, e := services.InventoryExpiring(ctx, userId, 7)
	if e != nil {
		writeJSONError(w, http.StatusInternalServerError, e.E.Error())
		return
	}
	locations, categories, _ := services.InventoryVocabulary(ctx, userId)

	resp := inventoryResponse{
		Items:           make([]inventoryView, 0, len(rows)),
		Expiring:        make([]inventoryView, 0, len(expiring)),
		KnownLocations:  locations,
		KnownCategories: categories,
		ChatEnabled:     agentEnabled(),
		GeneratedAt:     time.Now().Format(time.RFC3339),
	}
	for _, row := range rows {
		resp.Items = append(resp.Items, inventoryView{
			Name: row.Name, Qty: row.Qty, Unit: row.BaseUnit,
			Location: row.Location, Category: row.CategoryPath,
			ExpiresAt: row.SoonestExpiry, ExpiresInDays: row.ExpiresInDays,
		})
	}
	for _, row := range expiring {
		resp.Expiring = append(resp.Expiring, inventoryView{
			Name: row.Name, Qty: row.Qty, Unit: row.BaseUnit,
			Location: row.Location, Category: row.CategoryPath,
			ExpiresAt: row.SoonestExpiry, ExpiresInDays: row.ExpiresInDays,
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(resp)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// agentEnabled 配了 BaseURL + APIKey + Model 才算可用
func agentEnabled() bool {
	cfg := config.GetConfig().Agent
	return cfg.BaseURL != "" && cfg.APIKey != "" && cfg.Model != ""
}

// serveChatAPI 内置对话框：一句话 → 模型 → 工具 → 回话
func serveChatAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	principal, ok := authenticateToken(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "令牌无效或已撤销")
		return
	}
	if !agentEnabled() {
		writeJSONError(w, http.StatusServiceUnavailable, "没有配置模型 API（见 config 的 agent 段）")
		return
	}

	var body struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "请求体不是合法 JSON")
		return
	}
	text := strings.TrimSpace(body.Message)
	if text == "" {
		writeJSONError(w, http.StatusBadRequest, "message 不能为空")
		return
	}
	if len([]rune(text)) > 2000 {
		writeJSONError(w, http.StatusBadRequest, "message 太长（上限 2000 字）")
		return
	}

	cfg := config.GetConfig()
	settings := mcp.Settings{
		AllowWrite:   cfg.Mcp.AllowWrite,
		AllowOrigins: cfg.Mcp.AllowOrigins,
		CallTimeout:  time.Duration(cfg.Mcp.CallTimeoutSeconds) * time.Second,
		TokenPerMin:  cfg.Mcp.TokenRatePerMinute,
		Version:      "web-chat",
	}
	client := agent.NewClient(agent.Config{
		BaseURL:   cfg.Agent.BaseURL,
		APIKey:    cfg.Agent.APIKey,
		Model:     cfg.Agent.Model,
		MaxRounds: cfg.Agent.MaxRounds,
		Timeout:   time.Duration(cfg.Agent.TimeoutSeconds) * time.Second,
	})
	tools := mcp.Tools(principal.AllowRead, principal.AllowWrite && cfg.Mcp.AllowWrite)

	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(cfg.Agent.TimeoutSeconds*int(max(1, cfg.Agent.MaxRounds)))*time.Second)
	defer cancel()

	result, err := agent.Run(ctx, client, tools, principal, settings, text)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(result)
}
