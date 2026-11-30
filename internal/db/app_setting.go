package db

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"time"

	"gorm.io/gorm"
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

// AgentSettingGet 读当前用户的模型配置；没存过返回 (nil, nil)。
//
// 老版本把配置存在全局键 "agent" 下，这里作为兜底读一次（升级后不丢配置）。
func AgentSettingGet(userId string) (*AgentSetting, error) {
	setting, err := agentSettingGetByKey(agentSettingKeyOf(userId))
	if err != nil || setting != nil {
		return setting, err
	}
	// 老版本的全局配置只属于首个账号，别让其它用户继承
	if userId != "1" {
		return nil, nil
	}
	return agentSettingGetByKey(agentSettingKey)
}

func agentSettingGetByKey(key string) (*AgentSetting, error) {
	row, err := AppSettingGet(key)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var setting AgentSetting
	if err := json.Unmarshal([]byte(row.Value), &setting); err != nil {
		return nil, err
	}
	return &setting, nil
}

// AgentSettingPut 存当前用户的模型配置
func AgentSettingPut(userId string, setting AgentSetting) error {
	raw, err := json.Marshal(setting)
	if err != nil {
		return err
	}
	return AppSettingPut(agentSettingKeyOf(userId), string(raw))
}

// ===== 密钥加解密 =====

// deriveKey 从 jwt_secret 派生 32 字节 AES key
func deriveKey(secret string) []byte {
	sum := sha256.Sum256([]byte("mt-agent-key:" + secret))
	return sum[:]
}

// EncryptSecret 加密一段文本（AES-GCM + 随机 nonce，结果 base64）
func EncryptSecret(secret, plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	block, err := aes.NewCipher(deriveKey(secret))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret 解密；密钥变了或数据坏了返回错误
func DecryptSecret(secret, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(deriveKey(secret))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("密文太短")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
