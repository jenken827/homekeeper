package db

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// McpToken MCP 访问令牌。
//
// 明文只在创建时返回一次；库里只存 SHA-256，泄露库也拿不到可用令牌。
type McpToken struct {
	Id         uint32     `gorm:"primaryKey;autoIncrement" json:"id"`
	Name       string     `gorm:"size:64;not null" json:"name"`
	TokenHash  string     `gorm:"size:64;uniqueIndex;not null" json:"-"`
	UserId     uint32     `gorm:"index;not null" json:"user_id"`
	AllowRead  bool       `gorm:"not null;default:true" json:"allow_read"`
	AllowWrite bool       `gorm:"not null;default:false" json:"allow_write"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// TableName 指定表名
func (McpToken) TableName() string { return "mcp_tokens" }

// HashMcpToken 计算令牌哈希
func HashMcpToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

// NewMcpTokenPlain 生成一枚新令牌明文（mt_ 前缀 + 32 字节随机）
func NewMcpTokenPlain() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "mt_" + base64.RawURLEncoding.EncodeToString(buf), nil
}

// McpTokenCreate 创建令牌，返回明文（仅此一次）
func McpTokenCreate(name string, userId uint32, allowRead, allowWrite bool) (string, *McpToken, error) {
	plain, err := NewMcpTokenPlain()
	if err != nil {
		return "", nil, err
	}
	row := &McpToken{
		Name:       name,
		TokenHash:  HashMcpToken(plain),
		UserId:     userId,
		AllowRead:  allowRead,
		AllowWrite: allowWrite,
	}
	if err := db.Create(row).Error; err != nil {
		return "", nil, err
	}
	return plain, row, nil
}

// McpTokenList 列出令牌（userId 为 0 时列全部）
func McpTokenList(userId uint32) ([]*McpToken, error) {
	var rows []*McpToken
	q := db.Order("id DESC")
	if userId != 0 {
		q = q.Where("user_id = ?", userId)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// McpTokenGetByHash 按哈希取未撤销的令牌
func McpTokenGetByHash(hash string) (*McpToken, error) {
	var row McpToken
	err := db.Where("token_hash = ? AND revoked_at IS NULL", hash).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// McpTokenRevoke 撤销令牌（幂等）
func McpTokenRevoke(id uint32) error {
	now := time.Now()
	return db.Model(&McpToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", &now).Error
}

// McpTokenTouch 刷新最后使用时间（失败不影响调用）
func McpTokenTouch(id uint32) {
	now := time.Now()
	_ = db.Model(&McpToken{}).Where("id = ?", id).Update("last_used_at", &now).Error
}

// McpTokenGetById 按 ID 取令牌（管理台用）
func McpTokenGetById(id uint32) (*McpToken, error) {
	var row McpToken
	err := db.First(&row, id).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}
