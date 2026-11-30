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

// AgentSetting 内置对话框的模型配置（存 DB 的那份）
type AgentSetting struct {
	Enabled        bool   `json:"enabled"`
	BaseURL        string `json:"base_url"`
	Model          string `json:"model"`
	MaxRounds      int    `json:"max_rounds"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	// APIKeyEnc 加密后的密钥（AES-GCM，密钥由 jwt_secret 派生）
	APIKeyEnc string `json:"api_key_enc"`
}

const agentSettingKey = "agent"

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

// AgentSettingGet 读模型配置；没存过返回 (nil, nil)
func AgentSettingGet() (*AgentSetting, error) {
	row, err := AppSettingGet(agentSettingKey)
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

// AgentSettingPut 存模型配置
func AgentSettingPut(setting AgentSetting) error {
	raw, err := json.Marshal(setting)
	if err != nil {
		return err
	}
	return AppSettingPut(agentSettingKey, string(raw))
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
