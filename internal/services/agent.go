package services

import (
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// AgentRuntime 解析后的模型配置（含明文 key，只在服务端内部用）
type AgentRuntime struct {
	Enabled        bool
	BaseURL        string
	APIKey         string
	Model          string
	MaxRounds      int
	TimeoutSeconds int
	// Source db / file / none
	Source string
}

// AgentView 给前端看的视图（key 只给「是否设置」）
type AgentView struct {
	Enabled        bool   `json:"enabled"`
	BaseURL        string `json:"base_url"`
	Model          string `json:"model"`
	APIKeySet      bool   `json:"api_key_set"`
	MaxRounds      int    `json:"max_rounds"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	Source         string `json:"source"`
}

// AgentSaveInput 页面提交的改动
type AgentSaveInput struct {
	BaseURL string
	Model   string
	// APIKey 为空表示「不改」；要清空用 ClearAPIKey
	APIKey         string
	ClearAPIKey    bool
	MaxRounds      int
	TimeoutSeconds int
}

// AgentRuntimeConfig 运行时配置：数据库优先，没有再回退配置文件
func AgentRuntimeConfig() AgentRuntime {
	cfg := config.GetConfig()
	rt := AgentRuntime{
		BaseURL:        cfg.Agent.BaseURL,
		APIKey:         cfg.Agent.APIKey,
		Model:          cfg.Agent.Model,
		MaxRounds:      cfg.Agent.MaxRounds,
		TimeoutSeconds: cfg.Agent.TimeoutSeconds,
		Source:         "file",
	}
	if rt.MaxRounds <= 0 {
		rt.MaxRounds = 4
	}
	if rt.TimeoutSeconds <= 0 {
		rt.TimeoutSeconds = 60
	}

	stored, err := db.AgentSettingGet()
	if err != nil {
		// 读库失败不该让对话全挂：退回文件配置，界面会显示来源
		rt.Enabled = rt.BaseURL != "" && rt.APIKey != "" && rt.Model != ""
		if !rt.Enabled {
			rt.Source = "none"
		}
		return rt
	}
	if stored == nil {
		rt.Enabled = rt.BaseURL != "" && rt.APIKey != "" && rt.Model != ""
		if !rt.Enabled {
			rt.Source = "none"
		}
		return rt
	}

	rt.Source = "db"
	rt.BaseURL = stored.BaseURL
	rt.Model = stored.Model
	if stored.MaxRounds > 0 {
		rt.MaxRounds = stored.MaxRounds
	}
	if stored.TimeoutSeconds > 0 {
		rt.TimeoutSeconds = stored.TimeoutSeconds
	}
	if key, err := db.DecryptSecret(cfg.Auth.JWTSecret, stored.APIKeyEnc); err == nil {
		rt.APIKey = key
	} else {
		// 解密失败（改过 jwt_secret）＝ 没配 key，让用户重填
		rt.APIKey = ""
	}
	rt.Enabled = stored.Enabled && rt.BaseURL != "" && rt.APIKey != "" && rt.Model != ""
	if !rt.Enabled {
		rt.Source = "none"
	}
	return rt
}

// AgentViewOf 运行时配置 → 前端视图
func AgentViewOf(rt AgentRuntime) AgentView {
	return AgentView{
		Enabled:        rt.Enabled,
		BaseURL:        rt.BaseURL,
		Model:          rt.Model,
		APIKeySet:      rt.APIKey != "",
		MaxRounds:      rt.MaxRounds,
		TimeoutSeconds: rt.TimeoutSeconds,
		Source:         rt.Source,
	}
}

// AgentSave 保存页面提交的模型配置（加密后落库，立即生效）
func AgentSave(in AgentSaveInput) *models.Err {
	baseURL := strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	model := strings.TrimSpace(in.Model)

	if baseURL != "" && !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return &models.Err{C: native.RespCode_PARAMS_ERROR, E: errText("base_url 必须以 http:// 或 https:// 开头")}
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
		old, err := db.AgentSettingGet()
		if err == nil && old != nil {
			keyEnc = old.APIKeyEnc
		}
	}

	enabled := baseURL != "" && model != "" && keyEnc != ""
	setting := db.AgentSetting{
		Enabled:        enabled,
		BaseURL:        baseURL,
		Model:          model,
		MaxRounds:      in.MaxRounds,
		TimeoutSeconds: in.TimeoutSeconds,
		APIKeyEnc:      keyEnc,
	}
	if setting.MaxRounds <= 0 {
		setting.MaxRounds = 4
	}
	if setting.TimeoutSeconds <= 0 {
		setting.TimeoutSeconds = 60
	}
	if err := db.AgentSettingPut(setting); err != nil {
		return &models.Err{C: native.RespCode_DB_ERROR, E: err}
	}
	return nil
}

// errText 简单的文本错误
type errText string

func (e errText) Error() string { return string(e) }
