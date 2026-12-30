package db

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// 用户级 PFM 绑定。
//
// 一个本地用户最多绑定一个 PFM 实例。BaseUrl/PathPrefix/CredentialCipher 是当前生效配置；
// Pending* 是用户发起“连接/重新连接”后等待 PFM 授权确认的新配置，确认前不覆盖旧凭据，
// 这样重新连接期间旧附件仍可读取。
type PfmBinding struct {
	Id     uint32 `gorm:"primaryKey;autoIncrement"`
	UserId uint32 `gorm:"not null;uniqueIndex:idx_pfm_binding_user"`

	Status           string `gorm:"size:16;not null;default:pending"`
	BaseUrl          string `gorm:"size:512;not null;default:''"`
	PathPrefix       string `gorm:"size:255;not null;default:''"`
	CredentialCipher string `gorm:"type:text;not null;default:''"`
	CredentialId     uint32
	PfmUserId        string `gorm:"size:64;not null;default:''"`
	PfmUsername      string `gorm:"size:64;not null;default:''"`
	ConnectedAt      *time.Time

	PendingBaseUrl      string `gorm:"size:512;not null;default:''"`
	PendingPathPrefix   string `gorm:"size:255;not null;default:''"`
	ConnectRequestId    string `gorm:"size:128;index:idx_pfm_binding_request;not null;default:''"`
	ConnectSecretCipher string `gorm:"type:text;not null;default:''"`
	ConnectExpiresAt    *time.Time
	LastError           string `gorm:"type:text;not null;default:''"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (PfmBinding) TableName() string { return "pfm_bindings" }

func PfmBindingGetByUser(userID uint32) (*PfmBinding, error) {
	var row PfmBinding
	if err := db.Where("user_id = ?", userID).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func PfmBindingSave(row *PfmBinding) error {
	if row.Id != 0 {
		return db.Save(row).Error
	}
	var existing PfmBinding
	err := db.Where("user_id = ?", row.UserId).First(&existing).Error
	if err == nil {
		row.Id = existing.Id
		row.CreatedAt = existing.CreatedAt
		return db.Save(row).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return db.Create(row).Error
}

func PfmBindingDelete(userID uint32) error {
	return db.Where("user_id = ?", userID).Delete(&PfmBinding{}).Error
}

func PfmBindingListPending() ([]*PfmBinding, error) {
	var rows []*PfmBinding
	if err := db.Where("connect_request_id <> '' AND connect_secret_cipher <> ''").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
