package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/providers"
)

// ListModels 向提供商查询可用模型列表。
//
// 自定义网关 / 部分兼容服务没有 /models，调用方应回退到预置模型名。
func ListModels(ctx context.Context, cfg Config) ([]string, error) {
	cfg = cfg.normalized()
	httpClient := &http.Client{Timeout: 20 * time.Second}
	base := strings.TrimRight(cfg.BaseURL, "/")

	switch cfg.Protocol {
	case providers.ProtocolAnthropic:
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models?limit=100", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("x-api-key", cfg.APIKey)
		req.Header.Set("anthropic-version", "2023-06-01")
		applyRequestHeaders(req, cfg)
		var parsed struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := getJSON(httpClient, req, &parsed); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(parsed.Data))
		for _, item := range parsed.Data {
			if item.ID != "" {
				out = append(out, item.ID)
			}
		}
		return out, nil

	case providers.ProtocolGemini:
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models?pageSize=1000", nil)
		if err != nil {
			return nil, err
		}
		if cfg.APIKey != "" {
			req.Header.Set("x-goog-api-key", cfg.APIKey)
		}
		applyRequestHeaders(req, cfg)
		var parsed struct {
			Models []struct {
				Name                       string   `json:"name"`
				SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
			} `json:"models"`
		}
		if err := getJSON(httpClient, req, &parsed); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(parsed.Models))
		for _, item := range parsed.Models {
			name := strings.TrimPrefix(item.Name, "models/")
			if name == "" {
				continue
			}
			if len(item.SupportedGenerationMethods) > 0 && !containsString(item.SupportedGenerationMethods, "generateContent") {
				continue
			}
			out = append(out, name)
		}
		return out, nil

	default:
		// OpenCode 等提供商的模型列表不在 BaseURL 下，单独给 ModelsURL。
		endpoint := cfg.ModelsURL
		if endpoint == "" {
			endpoint = base + "/models"
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		if cfg.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		}
		applyRequestHeaders(req, cfg)
		var parsed struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := getJSON(httpClient, req, &parsed); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(parsed.Data))
		for _, item := range parsed.Data {
			if item.ID != "" {
				out = append(out, item.ID)
			}
		}
		return out, nil
	}
}

func getJSON(client *http.Client, req *http.Request, out any) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("模型列表请求失败：HTTP %d %s", resp.StatusCode, truncate(string(payload), 200))
	}
	return json.Unmarshal(payload, out)
}

// Plan 自动选模结果（与 services.AgentModelPlan 对应，避免反向依赖）
type Plan struct {
	Intent   string
	Entity   string
	Action   string
	Fallback string
	Reason   string
}

// AnalyzePlan 让主模型看一遍模型列表，按 L1-L4 分工；失败时退回名称规则。
func AnalyzePlan(ctx context.Context, cfg Config, models []string) *Plan {
	models = normalizeModels(models)
	if len(models) == 0 {
		models = []string{cfg.Model}
	}
	candidates := trimModels(models, cfg.Model, 80)

	prompt := buildPlanPrompt(candidates)
	client := NewClient(cfg)
	callCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	reply, err := client.Complete(callCtx, []Message{
		{Role: "system", Content: planSystemPrompt},
		{Role: "user", Content: prompt},
	}, nil)
	if err == nil {
		if plan := parsePlan(contentText(reply.Content), candidates, cfg.Model); plan != nil {
			return plan
		}
	}

	plan := HeuristicPlan(candidates, cfg.Model)
	if err != nil {
		plan.Reason = "主模型分析失败（" + truncate(err.Error(), 120) + "），已按模型名规则分配"
	} else {
		plan.Reason = "主模型返回的分工不可用，已按模型名规则分配"
	}
	return plan
}

const planSystemPrompt = `你是模型调度器。根据模型 ID 的名字与常识，为四个任务各选一个模型。
要求：
- 只能从给定列表中选，必须原样返回模型 ID。
- intent（L1 意图路由）：每句话都要过，选最快最便宜的判别模型（flash / lite / nano / mini / turbo / instant / haiku / 8b / 7b / 3b / small 一类）。
- entity（L2 实体对齐）：优先选 embedding 模型（名字含 embed / bge / gte / e5 / m3e）；没有就选便宜的轻量对话模型。
- action（L3 常规执行）：要能稳定调用工具（function calling），选便宜且够用的模型；不要选 embedding、语音、绘图、审核模型。
- fallback（L4 兜底/回执）：选能力最强的通用模型，处理图片、长句、歧义与最终回复（pro / plus / max / ultra / sonnet / opus / gpt-4 / o3 / reasoner / 70b 一类）。
- 不要选 contributor、free 之外明显不能调工具的专用模型（如 whisper、tts、dall-e、moderation、image）。
- 只输出 JSON，不要解释，不要代码块：
{"intent":{"model":"","reason":""},"entity":{"model":"","reason":""},"action":{"model":"","reason":""},"fallback":{"model":"","reason":""},"summary":""}`

func buildPlanPrompt(models []string) string {
	quoted := make([]string, 0, len(models))
	for _, model := range models {
		quoted = append(quoted, `"`+model+`"`)
	}
	return "可用模型列表：\n[" + strings.Join(quoted, ",") + "]\n\n" +
		"主模型（用户指定的主模型，可作为兜底）：" + models[0] + "\n" +
		"请按 JSON 输出分工。"
}

type planItem struct {
	Model  string `json:"model"`
	Reason string `json:"reason"`
}

// parsePlan 解析并校验主模型返回的分工
func parsePlan(raw string, models []string, primary string) *Plan {
	raw = stripCodeFence(raw)
	var parsed struct {
		Intent   planItem `json:"intent"`
		Entity   planItem `json:"entity"`
		Action   planItem `json:"action"`
		Fallback planItem `json:"fallback"`
		Summary  string   `json:"summary"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	fallback := resolveModelID(parsed.Fallback.Model, models)
	action := resolveModelID(parsed.Action.Model, models)
	intent := resolveModelID(parsed.Intent.Model, models)
	entity := resolveModelID(parsed.Entity.Model, models)

	heuristic := HeuristicPlan(models, primary)
	if intent == "" {
		intent = heuristic.Intent
	}
	if entity == "" {
		entity = heuristic.Entity
	}
	if action == "" {
		action = heuristic.Action
	}
	if fallback == "" {
		fallback = heuristic.Fallback
	}
	reason := strings.TrimSpace(parsed.Summary)
	if reason == "" {
		reason = fmt.Sprintf("主模型分析：意图=%s，实体=%s，执行=%s，兜底=%s",
			intent, entity, action, fallback)
	}
	return &Plan{Intent: intent, Entity: entity, Action: action, Fallback: fallback, Reason: reason}
}

// HeuristicPlan 按模型名规则分配（主模型分析失败时的兜底）。
func HeuristicPlan(models []string, primary string) *Plan {
	models = normalizeModels(models)
	if len(models) == 0 {
		models = []string{primary}
	}
	primary = resolveModelID(primary, models)
	if primary == "" {
		primary = models[0]
	}

	chatModels := make([]string, 0, len(models))
	for _, model := range models {
		if isSpecialModel(model) {
			continue
		}
		chatModels = append(chatModels, model)
	}
	if len(chatModels) == 0 {
		chatModels = models
	}

	fallback := pickByScore(chatModels, primary, []string{
		"pro", "plus", "max", "ultra", "reasoner", "sonnet", "opus",
		"gpt-4", "o3", "o4", "70b", "72b", "32b", "large",
	}, []string{"mini", "flash", "lite", "small", "3b", "7b", "8b", "nano", "haiku"})
	action := pickByScore(chatModels, fallback, []string{
		"flash", "mini", "lite", "turbo", "instant", "air", "haiku",
		"8b", "7b", "small", "qwen", "glm",
	}, []string{"pro", "plus", "max", "reasoner", "opus", "70b", "72b"})
	intent := pickByScore(chatModels, action, []string{
		"nano", "flash", "lite", "mini", "turbo", "instant", "haiku",
		"3b", "7b", "8b", "small",
	}, []string{"pro", "plus", "max", "reasoner", "opus"})

	entity := ""
	for _, model := range models {
		if looksLikeEmbedding(model) {
			entity = model
			break
		}
	}
	if entity == "" {
		entity = action
	}

	return &Plan{
		Intent: intent, Entity: entity, Action: action, Fallback: fallback,
		Reason: "按模型名规则分配（未使用主模型分析）",
	}
}

// resolveModelID 把模型 ID 对齐到列表里的真实写法
func resolveModelID(model string, models []string) string {
	model = strings.TrimSpace(model)
	if model == "" {
		return ""
	}
	for _, candidate := range models {
		if candidate == model {
			return candidate
		}
	}
	lower := strings.ToLower(model)
	for _, candidate := range models {
		if strings.ToLower(candidate) == lower {
			return candidate
		}
	}
	// 有些服务返回 "models/xxx" 或 "xxx:free"
	trimmed := strings.TrimPrefix(model, "models/")
	for _, candidate := range models {
		if strings.TrimPrefix(candidate, "models/") == trimmed {
			return candidate
		}
	}
	for _, candidate := range models {
		if strings.HasSuffix(strings.ToLower(candidate), "/"+lower) || strings.HasSuffix(lower, "/"+strings.ToLower(candidate)) {
			return candidate
		}
	}
	return ""
}

// normalizeModels 去重 + 去掉 models/ 前缀
func normalizeModels(models []string) []string {
	seen := make(map[string]struct{}, len(models))
	out := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(strings.TrimPrefix(model, "models/"))
		if model == "" {
			continue
		}
		if _, ok := seen[model]; ok {
			continue
		}
		seen[model] = struct{}{}
		out = append(out, model)
	}
	return out
}

// trimModels 模型太多时保留主模型、embedding 与前面一部分
func trimModels(models []string, primary string, limit int) []string {
	primary = resolveModelID(primary, models)
	if primary == "" && len(models) > 0 {
		primary = models[0]
	}
	// 非对话专用的 decision / contributor / 语音 / 绘图模型不参与分工，
	// 但保留 embedding 供 L2 使用。
	filtered := make([]string, 0, len(models))
	for _, model := range models {
		if isSpecialModel(model) && !looksLikeEmbedding(model) {
			continue
		}
		filtered = append(filtered, model)
	}
	if len(filtered) == 0 {
		filtered = append(filtered, primary)
	}
	if primary != "" && !containsString(filtered, primary) {
		// 用户明确指定的主模型即使在特殊模型列表里也要保留
		filtered = append([]string{primary}, filtered...)
	}
	models = filtered
	if len(models) <= limit {
		out := make([]string, len(models))
		copy(out, models)
		return out
	}
	out := make([]string, 0, limit)
	picked := make(map[string]struct{})
	add := func(model string) {
		if model == "" || len(out) >= limit {
			return
		}
		if _, ok := picked[model]; ok {
			return
		}
		picked[model] = struct{}{}
		out = append(out, model)
	}
	add(primary)
	for _, model := range models {
		if looksLikeEmbedding(model) {
			add(model)
		}
	}
	for _, model := range models {
		add(model)
	}
	return out
}

// pickByScore 按关键字打分挑一个模型；prefer 加分，avoid 减分
func pickByScore(models []string, fallback string, prefer, avoid []string) string {
	best := ""
	bestScore := -1 << 30
	for _, model := range models {
		score := 0
		lower := strings.ToLower(model)
		for i, keyword := range prefer {
			if strings.Contains(lower, keyword) {
				score += len(prefer) - i
			}
		}
		for i, keyword := range avoid {
			if strings.Contains(lower, keyword) {
				score -= len(avoid) - i
			}
		}
		if score > bestScore {
			bestScore = score
			best = model
		}
	}
	if best == "" {
		best = fallback
	}
	return best
}

// looksLikeEmbedding 判断是否 embedding 模型
func looksLikeEmbedding(model string) bool {
	lower := strings.ToLower(model)
	for _, keyword := range []string{"embed", "bge-", "bge_", "gte-", "gte_", "m3e", "e5-", "text-embedding"} {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}

// isSpecialModel 不能当通用对话模型的专用模型
func isSpecialModel(model string) bool {
	lower := strings.ToLower(model)
	for _, keyword := range []string{
		"whisper", "tts", "dall-e", "moderation", "image", "audio",
		"embed", "rerank", "sd-", "flux", "stable-diffusion",
		// OpenCode 的 decision / Jev / Contributor 模型不适合做通用 agent
		"decision", "jev-", "contributor",
	} {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}

// Embed 调 OpenAI 兼容 /embeddings（Anthropic/Gemini 不实现，返回错误由调用方降级）
func Embed(ctx context.Context, cfg Config, inputs []string) ([][]float32, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if cfg.Protocol != providers.ProtocolOpenAI {
		return nil, fmt.Errorf("该提供商不支持 /embeddings")
	}
	out := make([][]float32, 0, len(inputs))
	for start := 0; start < len(inputs); start += 64 {
		end := start + 64
		if end > len(inputs) {
			end = len(inputs)
		}
		batch, err := embedBatch(ctx, cfg, inputs[start:end])
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
	}
	return out, nil
}

// embedBatch 一次请求最多 64 条，避免部分服务端的批大小限制
func embedBatch(ctx context.Context, cfg Config, inputs []string) ([][]float32, error) {
	body := map[string]any{"model": cfg.Model, "input": inputs}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/embeddings"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	applyRequestHeaders(req, cfg)
	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embeddings 返回 %d: %s", resp.StatusCode, truncate(string(payload), 200))
	}
	var parsed struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
			Index     int       `json:"index"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, err
	}
	out := make([][]float32, len(inputs))
	for _, item := range parsed.Data {
		if item.Index >= 0 && item.Index < len(out) {
			out[item.Index] = item.Embedding
		}
	}
	for _, vector := range out {
		if len(vector) == 0 {
			return nil, fmt.Errorf("embeddings 返回为空")
		}
	}
	return out, nil
}

// cosine 余弦相似度
func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// stripCodeFence 去掉模型偶尔包上的 ```json ...
func stripCodeFence(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```json")
		raw = strings.TrimPrefix(raw, "```JSON")
		raw = strings.TrimPrefix(raw, "```")
		raw = strings.TrimSuffix(raw, "```")
	}
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		raw = raw[start : end+1]
	}
	return strings.TrimSpace(raw)
}

// SortModels 稳定排序（测试与展示用）
func SortModels(models []string) []string {
	out := make([]string, len(models))
	copy(out, models)
	sort.Strings(out)
	return out
}
