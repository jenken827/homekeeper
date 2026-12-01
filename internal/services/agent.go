package services

import (
	"encoding/json"
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/internal/providers"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// AgentRuntime 解析后的模型配置（含明文 key，只在服务端内部用）
type AgentRuntime struct {
	Enabled  bool
	Provider string
	Protocol string
	BaseURL  string
	// ModelsURL 模型列表地址（OpenCode 等与 BaseURL 不同路径）
	ModelsURL string
	// Headers 提供商要求的固定请求头（User-Agent 等）
	Headers        map[string]string
	APIKey         string
	Model          string
	ASRModel       string
	Vision         bool
	MaxRounds      int
	TimeoutSeconds int
	// AutoModel 是否用主模型自动分析模型列表并分工
	AutoModel bool
	// Plan 自动选模结果（AutoModel 为 true 时生效）
	Plan *AgentModelPlan
	// Source user / file / none
	Source string
	// SessionID 当前对话的会话 ID（不落库，仅本次请求使用）
	SessionID string
}

// AgentTaskModel 自动选模的一项分工
type AgentTaskModel struct {
	Task   string `json:"task"`
	Title  string `json:"title"`
	Model  string `json:"model"`
	Reason string `json:"reason"`
}

// AgentModelPlan L1-L4 的分工结果
type AgentModelPlan struct {
	Intent     string `json:"intent"`
	Entity     string `json:"entity"`
	Action     string `json:"action"`
	Fallback   string `json:"fallback"`
	Reason     string `json:"reason"`
	AnalyzedAt int64  `json:"analyzed_at"`
}

// Tasks 转成给人看的列表（顺序固定）
func (p *AgentModelPlan) Tasks() []AgentTaskModel {
	if p == nil {
		return nil
	}
	return []AgentTaskModel{
		{Task: "intent", Title: "L1 意图路由", Model: p.Intent},
		{Task: "entity", Title: "L2 实体对齐", Model: p.Entity},
		{Task: "action", Title: "L3 常规执行", Model: p.Action},
		{Task: "fallback", Title: "L4 兜底/回执", Model: p.Fallback},
	}
}

// AgentView 给前端看的视图（key 只给「是否设置」）
type AgentView struct {
	Enabled        bool             `json:"enabled"`
	Provider       string           `json:"provider"`
	BaseURL        string           `json:"base_url"`
	Model          string           `json:"model"`
	APIKeySet      bool             `json:"api_key_set"`
	ASRModel       string           `json:"asr_model"`
	ASREnabled     bool             `json:"asr_enabled"`
	Vision         bool             `json:"vision"`
	MaxRounds      int              `json:"max_rounds"`
	TimeoutSeconds int              `json:"timeout_seconds"`
	AutoModel      bool             `json:"auto_model"`
	ModelPlan      []AgentTaskModel `json:"model_plan"`
	PlanReason     string           `json:"model_plan_reason"`
	PlanAt         string           `json:"model_plan_at"`
	Source         string           `json:"source"`
}

// AgentSaveInput 页面提交的改动
type AgentSaveInput struct {
	Provider string
	BaseURL  string
	Model    string
	// APIKey 为空表示「不改」；要清空用 ClearAPIKey
	APIKey         string
	ClearAPIKey    bool
	ASRModel       string
	Vision         *bool
	AutoModel      bool
	MaxRounds      int
	TimeoutSeconds int
}

// AgentRuntimeConfig 运行时配置：当前用户的数据库配置优先，没有再回退配置文件
func AgentRuntimeConfig(userId string) AgentRuntime {
	cfg := config.GetConfig()
	rt := AgentRuntime{
		Provider:       strings.TrimSpace(cfg.Agent.Provider),
		BaseURL:        strings.TrimSpace(cfg.Agent.BaseURL),
		APIKey:         cfg.Agent.APIKey,
		Model:          strings.TrimSpace(cfg.Agent.Model),
		ASRModel:       strings.TrimSpace(cfg.Agent.ASRModel),
		Vision:         cfg.Agent.Vision == nil || *cfg.Agent.Vision,
		MaxRounds:      cfg.Agent.MaxRounds,
		TimeoutSeconds: cfg.Agent.TimeoutSeconds,
		Source:         "file",
	}
	if rt.Provider == "" {
		rt.Provider = "openai"
	}
	applyAgentPreset(&rt)

	stored, err := db.AgentSettingGet(userId)
	if err != nil || stored == nil {
		// 读库失败不该让对话全挂：退回文件配置，界面会显示来源
		rt.Enabled = agentUsable(rt)
		if !rt.Enabled {
			rt.Source = "none"
		}
		return rt
	}

	rt.Source = "user"
	rt.Provider = strings.TrimSpace(stored.Provider)
	if rt.Provider == "" {
		rt.Provider = "openai"
	}
	rt.Model = strings.TrimSpace(stored.Model)
	rt.ASRModel = strings.TrimSpace(stored.ASRModel)
	if stored.Vision != nil {
		rt.Vision = *stored.Vision
	}
	if stored.MaxRounds > 0 {
		rt.MaxRounds = stored.MaxRounds
	}
	if stored.TimeoutSeconds > 0 {
		rt.TimeoutSeconds = stored.TimeoutSeconds
	}
	rt.AutoModel = stored.AutoModel
	if stored.ModelPlanJSON != "" {
		var plan AgentModelPlan
		if err := json.Unmarshal([]byte(stored.ModelPlanJSON), &plan); err == nil {
			rt.Plan = &plan
		}
	}
	base := strings.TrimSpace(stored.BaseURL)
	if base == "" {
		base = rt.BaseURL
	}
	rt.BaseURL = base
	if key, err := db.DecryptSecret(cfg.Auth.JWTSecret, stored.APIKeyEnc); err == nil {
		rt.APIKey = key
	} else {
		// 解密失败（改过 jwt_secret）＝ 没配 key，让用户重填
		rt.APIKey = ""
	}
	applyAgentPreset(&rt)
	rt.Enabled = stored.Enabled && agentUsable(rt)
	if !rt.Enabled {
		rt.Source = "none"
	}
	return rt
}

// applyAgentPreset 补齐提供商默认值（协议 / 默认地址 / 视觉能力）
func applyAgentPreset(rt *AgentRuntime) {
	preset, known := providers.PresetOf(rt.Provider)
	rt.Protocol = preset.Protocol
	if !known && rt.Provider != "custom" {
		// 未知 ID 当自定义 OpenAI 兼容处理，但保留用户填的地址
		rt.Protocol = providers.ProtocolOpenAI
	}
	if rt.BaseURL == "" {
		rt.BaseURL = preset.BaseURL
	}
	if rt.MaxRounds <= 0 {
		rt.MaxRounds = 6
	}
	if rt.TimeoutSeconds <= 0 {
		rt.TimeoutSeconds = 60
	}
	rt.ModelsURL = preset.ModelsURL
	if len(preset.Headers) > 0 {
		hdrs := make(map[string]string, len(preset.Headers))
		for k, v := range preset.Headers {
			hdrs[k] = v
		}
		rt.Headers = hdrs
	} else {
		rt.Headers = nil
	}
}

// agentUsable 地址 + 模型齐了，且（有密钥或该提供商允许无密钥）
func agentUsable(rt AgentRuntime) bool {
	if rt.BaseURL == "" || rt.Model == "" {
		return false
	}
	if rt.APIKey != "" {
		return true
	}
	preset, _ := providers.PresetOf(rt.Provider)
	return preset.AllowNoKey
}

// AgentViewOf 运行时配置 → 前端视图
func AgentViewOf(rt AgentRuntime) AgentView {
	return AgentView{
		Enabled:        rt.Enabled,
		Provider:       rt.Provider,
		BaseURL:        rt.BaseURL,
		Model:          rt.Model,
		APIKeySet:      rt.APIKey != "",
		ASRModel:       rt.ASRModel,
		ASREnabled:     rt.ASRModel != "" || rt.Protocol == providers.ProtocolGemini,
		Vision:         rt.Vision,
		MaxRounds:      rt.MaxRounds,
		TimeoutSeconds: rt.TimeoutSeconds,
		AutoModel:      rt.AutoModel,
		ModelPlan:      rt.Plan.Tasks(),
		PlanReason:     planReason(rt.Plan),
		PlanAt:         planTime(rt.Plan),
		Source:         rt.Source,
	}
}

func planReason(plan *AgentModelPlan) string {
	if plan == nil {
		return ""
	}
	return plan.Reason
}

func planTime(plan *AgentModelPlan) string {
	if plan == nil || plan.AnalyzedAt == 0 {
		return ""
	}
	return time.Unix(plan.AnalyzedAt, 0).Format("2006-01-02 15:04")
}

// AgentProviders 预置提供商（界面下拉用）
func AgentProviders() []*native.AgentProvider {
	presets := providers.Presets()
	out := make([]*native.AgentProvider, 0, len(presets))
	for _, preset := range presets {
		allowNoKey := preset.AllowNoKey
		vision := preset.SupportsVision
		audio := preset.SupportsAudio
		id := preset.ID
		name := preset.Name
		protocol := preset.Protocol
		baseURL := preset.BaseURL
		out = append(out, &native.AgentProvider{
			Id:             &id,
			Name:           &name,
			Protocol:       &protocol,
			BaseUrl:        &baseURL,
			Models:         preset.Models,
			AsrModels:      preset.ASRModels,
			AllowNoKey:     &allowNoKey,
			SupportsVision: &vision,
			SupportsAudio:  &audio,
		})
	}
	return out
}

// AgentSave 保存当前用户的模型配置（加密后落库，立即生效）
func AgentSave(userId string, in AgentSaveInput) *models.Err {
	provider := strings.TrimSpace(in.Provider)
	if provider == "" {
		provider = "openai"
	}
	preset, _ := providers.PresetOf(provider)

	baseURL := strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	if baseURL == "" {
		baseURL = preset.BaseURL
	}
	model := strings.TrimSpace(in.Model)
	asrModel := strings.TrimSpace(in.ASRModel)

	if baseURL != "" && !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return &models.Err{C: native.RespCode_PARAMS_ERROR, E: errText("base_url 必须以 http:// 或 https:// 开头")}
	}
	if model == "" && baseURL != "" {
		return &models.Err{C: native.RespCode_PARAMS_ERROR, E: errText("请填写模型名")}
	}

	var keyEnc string
	if in.ClearAPIKey {
		keyEnc = ""
	} else if in.APIKey != "" {
		enc, err := db.EncryptSecret(config.GetConfig().Auth.JWTSecret, in.APIKey)
		if err != nil {
			return &models.Err{C: native.RespCode_INTERNAL_ERROR, E: err}
		}
		keyEnc = enc
	} else {
		// 没传 key：沿用已存的
		old, err := db.AgentSettingGet(userId)
		if err == nil && old != nil {
			keyEnc = old.APIKeyEnc
		}
	}

	vision := true
	if in.Vision != nil {
		vision = *in.Vision
	}

	rt := AgentRuntime{
		Provider: provider,
		BaseURL:  baseURL,
		Model:    model,
		APIKey:   "",
	}
	if keyEnc != "" {
		// 只用来判可用性，明文不再解出来
		rt.APIKey = "set"
	}
	enabled := baseURL != "" && model != "" && (rt.APIKey != "" || preset.AllowNoKey)

	setting := db.AgentSetting{
		Enabled:        enabled,
		Provider:       provider,
		BaseURL:        baseURL,
		Model:          model,
		ASRModel:       asrModel,
		Vision:         &vision,
		AutoModel:      in.AutoModel,
		MaxRounds:      in.MaxRounds,
		TimeoutSeconds: in.TimeoutSeconds,
		APIKeyEnc:      keyEnc,
	}
	if setting.MaxRounds <= 0 {
		setting.MaxRounds = 6
	}
	if setting.MaxRounds > 12 {
		setting.MaxRounds = 12
	}
	if setting.TimeoutSeconds <= 0 {
		setting.TimeoutSeconds = 60
	}
	if setting.TimeoutSeconds > 300 {
		setting.TimeoutSeconds = 300
	}
	// 自动选模开启且主模型/地址没变时保留已有分工；换了模型就等界面重新分析
	if old, err := db.AgentSettingGet(userId); err == nil && old != nil && in.AutoModel {
		if old.Provider == provider && old.BaseURL == baseURL && old.Model == model {
			setting.ModelPlanJSON = old.ModelPlanJSON
		}
	}
	if err := db.AgentSettingPut(userId, setting); err != nil {
		return &models.Err{C: native.RespCode_DB_ERROR, E: err}
	}
	return nil
}

// AgentModelPlanSave 保存自动选模结果（只改 Plan，不动密钥与其它配置）
func AgentModelPlanSave(userId string, plan *AgentModelPlan) *models.Err {
	setting, err := db.AgentSettingGet(userId)
	if err != nil {
		return &models.Err{C: native.RespCode_DB_ERROR, E: err}
	}
	if setting == nil {
		return &models.Err{C: native.RespCode_NOT_FOUND, E: errText("请先保存模型配置")}
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return &models.Err{C: native.RespCode_INTERNAL_ERROR, E: err}
	}
	setting.ModelPlanJSON = string(raw)
	setting.AutoModel = true
	if err := db.AgentSettingPut(userId, *setting); err != nil {
		return &models.Err{C: native.RespCode_DB_ERROR, E: err}
	}
	return nil
}

// errText 简单的文本错误
type errText string

func (e errText) Error() string { return string(e) }
