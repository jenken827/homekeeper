package db

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// OIDCIdentity 本地用户 ↔ 外部 OIDC 主体（issuer + subject）的映射。
//
// 本地 users 表继续存在：业务外键、token_version、群组等都挂在本地 id 上。
// 该表只回答“这个 Authentik 用户对应哪个本地用户”，一个本地用户在每个 issuer 下最多一个主体。
type OIDCIdentity struct {
	Id        uint32 `gorm:"primaryKey;autoIncrement"`
	UserId    string `gorm:"not null;index:idx_oidc_identity_user;uniqueIndex:idx_oidc_identity_user_issuer,priority:1"`
	Issuer    string `gorm:"not null;size:255;uniqueIndex:idx_oidc_identity_issuer_subject,priority:1;uniqueIndex:idx_oidc_identity_user_issuer,priority:2"`
	Subject   string `gorm:"not null;size:255;uniqueIndex:idx_oidc_identity_issuer_subject,priority:2"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (OIDCIdentity) TableName() string { return "user_oidc_identities" }

const oidcIdentityUserIssuerIndex = "idx_oidc_identity_user_issuer"

// ensureOIDCIdentityUserIssuerIndex 修正旧版本误把该索引建成"仅 issuer 唯一"的问题。
// 正确的不变式是同一 issuer 下允许每个本地用户各绑定一个主体，因此索引必须是
// (user_id, issuer)。旧索引会拦住除第一个用户以外的所有 OIDC 登录。
func ensureOIDCIdentityUserIssuerIndex() error {
	indexes, err := db.Migrator().GetIndexes(&OIDCIdentity{})
	if err != nil {
		return fmt.Errorf("list OIDC identity indexes: %w", err)
	}
	for _, idx := range indexes {
		if idx.Name() != oidcIdentityUserIssuerIndex {
			continue
		}
		cols := idx.Columns()
		if len(cols) == 2 && strings.EqualFold(cols[0], "user_id") && strings.EqualFold(cols[1], "issuer") {
			return nil
		}
		if err := db.Migrator().DropIndex(&OIDCIdentity{}, oidcIdentityUserIssuerIndex); err != nil {
			return fmt.Errorf("drop legacy OIDC identity index: %w", err)
		}
		return createOIDCIdentityUserIssuerIndex()
	}
	return createOIDCIdentityUserIssuerIndex()
}

func createOIDCIdentityUserIssuerIndex() error {
	if err := db.Migrator().CreateIndex(&OIDCIdentity{}, oidcIdentityUserIssuerIndex); err != nil {
		return fmt.Errorf("create composite OIDC identity index: %w", err)
	}
	return nil
}

// OIDCIdentityGet 按 issuer + subject 找本地用户绑定
func OIDCIdentityGet(issuer, subject string) (*OIDCIdentity, error) {
	var row OIDCIdentity
	if err := db.Where("issuer = ? AND subject = ?", issuer, subject).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// OIDCIdentityGetByUser 查本地用户在某 issuer 下的绑定
func OIDCIdentityGetByUser(userId, issuer string) (*OIDCIdentity, error) {
	var row OIDCIdentity
	if err := db.Where("user_id = ? AND issuer = ?", userId, issuer).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// OIDCIdentityCreate 建立绑定；唯一索引兜底并发重复绑定
func OIDCIdentityCreate(row *OIDCIdentity) error {
	return db.Create(row).Error
}

// OIDCIdentityDeleteByUser 删除某本地用户的全部 OIDC 绑定（删用户时清理）
func OIDCIdentityDeleteByUser(tx *gorm.DB, userId string) error {
	return tx.Where("user_id = ?", userId).Delete(&OIDCIdentity{}).Error
}
