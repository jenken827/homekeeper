package db

import (
	"time"

	"gorm.io/gorm"
)

// AiChatMessage 是一条完整的 AI 对话消息（用于全量归档；本地 UI 只拉最近 200 条）。
type AiChatMessage struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	UserID    string    `gorm:"size:64;index:idx_ai_chat_user,priority:1" json:"user_id"`
	SessionID string    `gorm:"size:80;index:idx_ai_chat_session,priority:1" json:"session_id"`
	Role      string    `gorm:"size:16" json:"role"`
	Content   string    `gorm:"type:text" json:"content"`
	StepsJSON string    `gorm:"type:text" json:"steps_json"`
	RouteJSON string    `gorm:"type:text" json:"route_json"`
	IsError   bool      `json:"is_error"`
	CreatedAt time.Time `gorm:"index:idx_ai_chat_user,priority:2" json:"created_at"`
}

func (AiChatMessage) TableName() string { return "ai_chat_messages" }

// AiChatAppend 追加一条消息；返回自增 ID。
func AiChatAppend(userID, sessionID, role, content, stepsJSON, routeJSON string, isError bool) (uint64, error) {
	row := &AiChatMessage{
		UserID:    userID,
		SessionID: sessionID,
		Role:      role,
		Content:   content,
		StepsJSON: stepsJSON,
		RouteJSON: routeJSON,
		IsError:   isError,
	}
	if err := db.Create(row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

// AiChatSessions 返回某用户所有对话 session（按最近更新时间倒序由上层处理）。
func AiChatSessions(userID string) ([]string, error) {
	var sessions []string
	err := db.Model(&AiChatMessage{}).
		Where("user_id = ?", userID).
		Distinct("session_id").
		Order("session_id").
		Pluck("session_id", &sessions).Error
	return sessions, err
}

// AiChatSessionMessages 取某 session 从 fromID（包含）开始的消息，按 ID 升序。
func AiChatSessionMessages(userID, sessionID string, fromID uint64, limit int) ([]AiChatMessage, error) {
	var rows []AiChatMessage
	q := db.Where("user_id = ? AND session_id = ? AND id >= ?", userID, sessionID, fromID).
		Order("id ASC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&rows).Error
	return rows, err
}

// AiChatUserIDs 返回有对话记录的用户 ID（归档启动时补传历史用）。
func AiChatUserIDs() ([]string, error) {
	var ids []string
	err := db.Model(&AiChatMessage{}).
		Distinct("user_id").
		Order("user_id").
		Pluck("user_id", &ids).Error
	return ids, err
}

// AiChatDeleteUserHistory 删除某用户全部对话归档（业务删除用户时调用）。
func AiChatDeleteUserHistory(tx *gorm.DB, userID string) error {
	return tx.Where("user_id = ?", userID).Delete(&AiChatMessage{}).Error
}
