package server

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/ai"
	"jenken827.com/jenken827/money-tracker/internal/auth"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

//go:embed web/index.html
var inventoryPage []byte

// webCookieName 网页版会话 Cookie（HttpOnly，不暴露给 JS）
const webCookieName = "mt_web"

// webRoute 一个只读的库存页 + 内置对话（App 已有库存/对话页，这里先顶上）
func webRoute(mux *http.ServeMux) {
	mux.HandleFunc("/web", serveInventoryPage)
	mux.HandleFunc("/web/", serveInventoryPage)
	mux.HandleFunc("/web/api/session", serveSessionAPI)
	mux.HandleFunc("/web/api/login", serveLoginAPI)
	mux.HandleFunc("/web/api/logout", serveLogoutAPI)
	mux.HandleFunc("/web/api/inventory", serveInventoryAPI)
	mux.HandleFunc("/web/api/chat", serveChatAPI)
	mux.HandleFunc("/web/api/agent", serveAgentAPI)
	mux.HandleFunc("/web/api/agent/plan", serveAgentPlanAPI)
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

// webClaims 校验网页会话 Cookie 里的 JWT
func webClaims(r *http.Request) (*auth.Claims, bool) {
	cookie, err := r.Cookie(webCookieName)
	if err != nil || cookie.Value == "" {
		return nil, false
	}
	claims, err := auth.ParseToken(cookie.Value)
	if err != nil || claims.UserID == 0 {
		return nil, false
	}
	version, err := db.UserTokenVersion(claims.UserID)
	if err != nil || version != claims.Ver {
		return nil, false
	}
	return claims, true
}

// serveSessionAPI 当前网页会话（未登录 401）
func serveSessionAPI(w http.ResponseWriter, r *http.Request) {
	claims, ok := webClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	writeJSON(w, map[string]any{
		"user_id":  claims.UserID,
		"username": claims.Username,
	})
}

// serveLoginAPI 用普通账号密码登录，成功后写 HttpOnly Cookie。
//
// 不再让用户粘贴 MCP 令牌：网页与 App 一样走自建账号。
func serveLoginAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "请求体不是合法 JSON")
		return
	}
	data, e := services.UserLogin(r.Context(), &native.UserLoginReq{
		Username: &body.Username,
		Password: &body.Password,
	})
	if e != nil {
		writeJSONError(w, http.StatusUnauthorized, e.E.Error())
		return
	}
	token := data.GetAccessToken()
	if token == "" {
		writeJSONError(w, http.StatusInternalServerError, "登录失败")
		return
	}
	expiresAt := data.GetExpiresAt()
	maxAge := int(time.Until(time.Unix(expiresAt, 0)).Seconds())
	if maxAge <= 0 {
		maxAge = 24 * 3600
	}
	http.SetCookie(w, &http.Cookie{
		Name:     webCookieName,
		Value:    token,
		Path:     "/web",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
		MaxAge:   maxAge,
	})
	user := data.GetUser()
	writeJSON(w, map[string]any{
		"user_id":  user.GetId(),
		"username": user.GetUsername(),
	})
}

// serveLogoutAPI 退出网页会话
func serveLogoutAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: webCookieName, Value: "", Path: "/web", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, map[string]any{"ok": true})
}

func serveInventoryAPI(w http.ResponseWriter, r *http.Request) {
	claims, ok := webClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	userId := strconv.FormatUint(uint64(claims.UserID), 10)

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
		ChatEnabled:     services.AgentRuntimeConfig(userId).Enabled,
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

// serveAgentAPI 页面上改模型配置（GET 看 / POST 存，存完立即生效）
func serveAgentAPI(w http.ResponseWriter, r *http.Request) {
	claims, ok := webClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	userId := strconv.FormatUint(uint64(claims.UserID), 10)

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, agentConfigPayload(userId))
	case http.MethodPost:
		var body struct {
			Provider       string `json:"provider"`
			BaseURL        string `json:"base_url"`
			Model          string `json:"model"`
			APIKey         string `json:"api_key"`
			RemoveAPIKey   bool   `json:"remove_api_key"`
			ASRModel       string `json:"asr_model"`
			Vision         *bool  `json:"vision"`
			AutoModel      bool   `json:"auto_model"`
			MaxRounds      int    `json:"max_rounds"`
			TimeoutSeconds int    `json:"timeout_seconds"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "请求体不是合法 JSON")
			return
		}
		if e := services.AgentSave(userId, services.AgentSaveInput{
			Provider:       body.Provider,
			BaseURL:        body.BaseURL,
			Model:          body.Model,
			APIKey:         body.APIKey,
			ClearAPIKey:    body.RemoveAPIKey,
			ASRModel:       body.ASRModel,
			Vision:         body.Vision,
			AutoModel:      body.AutoModel,
			MaxRounds:      body.MaxRounds,
			TimeoutSeconds: body.TimeoutSeconds,
		}); e != nil {
			writeJSONError(w, http.StatusBadRequest, e.E.Error())
			return
		}
		writeJSON(w, agentConfigPayload(userId))
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 GET / POST")
	}
}

// serveAgentPlanAPI 用主模型分析模型列表并分工
func serveAgentPlanAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	claims, ok := webClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	userId := strconv.FormatUint(uint64(claims.UserID), 10)
	rt := services.AgentRuntimeConfig(userId)
	if _, err := ai.RefreshPlan(r.Context(), userId, rt); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, agentConfigPayload(userId))
}

// agentConfigPayload 网页用的扁平配置（含界面对话需要的提供商列表）
func agentConfigPayload(userId string) map[string]any {
	view := services.AgentViewOf(services.AgentRuntimeConfig(userId))
	providers := services.AgentProviders()
	list := make([]map[string]any, 0, len(providers))
	for _, item := range providers {
		list = append(list, map[string]any{
			"id": item.GetId(), "name": item.GetName(), "protocol": item.GetProtocol(),
			"base_url": item.GetBaseUrl(), "models": item.GetModels(),
			"asr_models": item.GetAsrModels(), "allow_no_key": item.GetAllowNoKey(),
			"supports_vision": item.GetSupportsVision(), "supports_audio": item.GetSupportsAudio(),
		})
	}
	plan := make([]map[string]any, 0, len(view.ModelPlan))
	for _, item := range view.ModelPlan {
		plan = append(plan, map[string]any{
			"task": item.Task, "title": item.Title, "model": item.Model,
		})
	}
	return map[string]any{
		"enabled": view.Enabled, "provider": view.Provider, "base_url": view.BaseURL,
		"model": view.Model, "api_key_set": view.APIKeySet, "asr_model": view.ASRModel,
		"asr_enabled": view.ASREnabled, "vision": view.Vision,
		"max_rounds": view.MaxRounds, "timeout_seconds": view.TimeoutSeconds,
		"auto_model": view.AutoModel, "model_plan": plan,
		"model_plan_reason": view.PlanReason, "model_plan_at": view.PlanAt,
		"source": view.Source, "providers": list,
	}
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(payload)
}

// serveChatAPI 内置对话框：一句话 → 模型 → 工具 → 回话
func serveChatAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	claims, ok := webClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	userId := strconv.FormatUint(uint64(claims.UserID), 10)
	rt := services.AgentRuntimeConfig(userId)
	if !rt.Enabled {
		writeJSONError(w, http.StatusServiceUnavailable, "还没有配置 AI 模型，请点右上角「⚙ 模型」")
		return
	}

	var body struct {
		Message   string `json:"message"`
		SessionID string `json:"session_id"`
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

	result, err := ai.Chat(r.Context(), userId, rt, ai.Input{Text: text, SessionID: body.SessionID})
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}

	steps := make([]map[string]any, 0, len(result.Steps))
	for _, step := range result.Steps {
		steps = append(steps, map[string]any{
			"tool": step.Tool, "title": step.Title, "summary": step.Summary,
			"is_error": step.IsError, "is_write": step.IsWrite,
		})
	}
	writeJSON(w, map[string]any{
		"reply": result.Reply,
		"steps": steps,
		"route": map[string]any{
			"intent": result.Route.Intent, "executor_model": result.Route.ExecutorModel,
			"auto_model": result.Route.AutoModel,
		},
	})
}
