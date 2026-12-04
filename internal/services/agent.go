package services

import (
	"encoding/json"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/internal/providers"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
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

// AgentRuntimeConfig 运行时配置：**只来自服务端 config.yaml**
//
// 早先是「当前用户的数据库配置优先，没有再用配置文件」，于是每台设备各存一份
// provider/model/密钥。现在统一成运维配一次、所有账号共用；App 里只读不写。
// 自动选模的分工（L1-L4）是缓存，仍按用户存，省得每轮都重新分析。
func AgentRuntimeConfig(userId string) AgentRuntime {
	cfg := config.GetConfig()
	rt := AgentRuntime{
		Provider:       strings.TrimSpace(cfg.Agent.Provider),
		BaseURL:        strings.TrimSpace(cfg.Agent.BaseURL),
		APIKey:         cfg.Agent.APIKey,
		Model:          strings.TrimSpace(cfg.Agent.Model),
		ASRModel:       strings.TrimSpace(cfg.Agent.ASRModel),
		Vision:         cfg.Agent.Vision == nil || *cfg.Agent.Vision,
		AutoModel:      cfg.Agent.AutoModel != nil && *cfg.Agent.AutoModel,
		MaxRounds:      cfg.Agent.MaxRounds,
		TimeoutSeconds: cfg.Agent.TimeoutSeconds,
		Source:         "file",
	}
	if rt.Provider == "" {
		rt.Provider = "openai"
	}
	applyAgentPreset(&rt)
	rt.Enabled = agentUsable(rt)
	if !rt.Enabled {
		rt.Source = "none"
	}
	if plan := agentModelPlanGet(userId); plan != nil {
		rt.Plan = plan
	}
	return rt
}

// agentModelPlanKey 自动选模分工的缓存位置（按用户，换账号不串）
func agentModelPlanKey(userId string) string { return "agent_model_plan:" + userId }

// agentModelPlanGet 读分工缓存；没有/坏了都当没有
func agentModelPlanGet(userId string) *AgentModelPlan {
	row, err := db.AppSettingGet(agentModelPlanKey(userId))
	if err != nil || row == nil || strings.TrimSpace(row.Value) == "" {
		return nil
	}
	var plan AgentModelPlan
	if err := json.Unmarshal([]byte(row.Value), &plan); err != nil {
		return nil
	}
	return &plan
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

// AgentModelPlanSave 保存自动选模结果（只写分工缓存，不碰配置）
func AgentModelPlanSave(userId string, plan *AgentModelPlan) *models.Err {
	raw, err := json.Marshal(plan)
	if err != nil {
		return &models.Err{C: native.RespCode_INTERNAL_ERROR, E: err}
	}
	if err := db.AppSettingPut(agentModelPlanKey(userId), string(raw)); err != nil {
		return &models.Err{C: native.RespCode_DB_ERROR, E: err}
	}
	return nil
}

// errText 简单的文本错误
type errText string

func (e errText) Error() string { return string(e) }
