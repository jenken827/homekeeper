package db

import (
	"time"
)

// AppSetting 运行时设置（key/value）。给「页面上改配置，不必重启」用。
//
// 放数据库而不是配置文件：改完立刻生效，也不用让页面去写 YAML。
type AppSetting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (AppSetting) TableName() string { return "app_settings" }

// AgentSetting AI 助手的模型配置（存 DB 的那份）
type AgentSetting struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"`
	BaseURL   string `json:"base_url"`
	Model     string `json:"model"`
	ASRModel  string `json:"asr_model"`
	Vision    *bool  `json:"vision,omitempty"`
	AutoModel bool   `json:"auto_model"`
	// ModelPlanJSON 自动选模结果（services.AgentModelPlan 的 JSON，避免 db 反向依赖 services）
	ModelPlanJSON  string `json:"model_plan_json,omitempty"`
	MaxRounds      int    `json:"max_rounds"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	// APIKeyEnc 加密后的密钥（AES-GCM，密钥由 jwt_secret 派生）
	APIKeyEnc string `json:"api_key_enc"`
}

const agentSettingKey = "agent"

// agentSettingKeyOf 每个用户一份模型配置：换账号不共享密钥与模型。
func agentSettingKeyOf(userId string) string {
	return agentSettingKey + ":" + userId
}

// AppSettingGet 读一条设置
func AppSettingGet(key string) (*AppSetting, error) {
	var row AppSetting
	if err := db.Where("key = ?", key).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// AppSettingPut 写一条设置（存在则更新）
func AppSettingPut(key, value string) error {
	row := AppSetting{Key: key, Value: value, UpdatedAt: time.Now()}
	return db.Save(&row).Error
}
