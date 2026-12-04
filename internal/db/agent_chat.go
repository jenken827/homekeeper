package db

import (
	"time"

	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// AgentConversationLatest 取该用户最近一条对话（没有就返回 gorm.ErrRecordNotFound）
func AgentConversationLatest(userId string) (*entity.AgentConversationORM, error) {
	var row entity.AgentConversationORM
	err := db.Where("user_id = ?", userId).Order("id DESC").First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// AgentConversationGetById 按 ID 取（校验归属）
func AgentConversationGetById(id uint32, userId string) (*entity.AgentConversationORM, error) {
	var row entity.AgentConversationORM
	err := db.Where("id = ? AND user_id = ?", id, userId).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// AgentConversationCreate 新建对话
func AgentConversationCreate(userId, title string) (*entity.AgentConversationORM, error) {
	now := time.Now()
	row := &entity.AgentConversationORM{
		UserId:        &userId,
		Title:         &title,
		LastMessageAt: &now,
	}
	if err := db.Create(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

// AgentConversationTouch 更新标题与最后一条消息时间
func AgentConversationTouch(id uint32, title string, at time.Time) error {
	updates := map[string]any{"last_message_at": at}
	if title != "" {
		updates["title"] = title
	}
	return db.Model(&entity.AgentConversationORM{}).Where("id = ?", id).Updates(updates).Error
}

// AgentConversationList 对话列表（带消息数与最后一条消息 id）
func AgentConversationList(userId string, limit int) ([]*entity.AgentConversationORM, map[uint32]int32, map[uint32]uint32, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var rows []*entity.AgentConversationORM
	if err := db.Where("user_id = ?", userId).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, nil, nil, err
	}
	counts := map[uint32]int32{}
	lasts := map[uint32]uint32{}
	if len(rows) == 0 {
		return rows, counts, lasts, nil
	}
	ids := make([]uint32, 0, len(rows))
	for _, row := range rows {
		if row.Id != nil {
			ids = append(ids, *row.Id)
		}
	}
	type countRow struct {
		ConversationId uint32
		Total          int32
		LastId         uint32
	}
	var stats []countRow
	if err := db.Model(&entity.AgentMessageORM{}).
		Select("conversation_id, COUNT(*) AS total, MAX(id) AS last_id").
		Where("conversation_id IN ?", ids).
		Group("conversation_id").Scan(&stats).Error; err != nil {
		return nil, nil, nil, err
	}
	for _, st := range stats {
		counts[st.ConversationId] = st.Total
		lasts[st.ConversationId] = st.LastId
	}
	return rows, counts, lasts, nil
}

// AgentMessageCreate 追加一条消息
func AgentMessageCreate(row *entity.AgentMessageORM) error {
	return db.Create(row).Error
}

// AgentMessageGetById 按 ID 取（校验归属）
func AgentMessageGetById(id uint32, userId string) (*entity.AgentMessageORM, error) {
	var row entity.AgentMessageORM
	err := db.Where("id = ? AND user_id = ?", id, userId).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// AgentMessageList 拉一页消息（按 id 倒序取，返回时保持正序）
//
// before_id：翻更早的消息；0 表示最新一页。
func AgentMessageList(conversationId uint32, beforeId uint32, limit int) ([]*entity.AgentMessageORM, bool, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := db.Where("conversation_id = ?", conversationId)
	if beforeId != 0 {
		query = query.Where("id < ?", beforeId)
	}
	var rows []*entity.AgentMessageORM
	// 多取一条用来判断还有没有更早的
	if err := query.Order("id DESC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	// 反转成正序（前端直接 append）
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, hasMore, nil
}

// AgentMessageRecent 最近 n 条消息（正序），给模型做上下文
func AgentMessageRecent(conversationId uint32, n int) ([]*entity.AgentMessageORM, error) {
	if n <= 0 {
		return nil, nil
	}
	var rows []*entity.AgentMessageORM
	if err := db.Where("conversation_id = ?", conversationId).
		Order("id DESC").Limit(n).Find(&rows).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}

// AgentAwaitingReply 一段「有去无回」的对话
type AgentAwaitingReply struct {
	ConversationId uint32
	UserId         string
	LastMessageId  uint32
}

// AgentConversationsAwaitingReply 找出最后一条还是用户消息的对话。
//
// 正常一轮对话一定会落一条助手消息（成功或报错），所以这种对话只可能是
// 服务重启 / 进程被杀时那一轮没跑完——启动时给它补一条错误消息，别让界面一直等。
func AgentConversationsAwaitingReply() ([]AgentAwaitingReply, error) {
	var rows []AgentAwaitingReply
	err := db.Table("agent_messages AS m").
		Select("m.conversation_id AS conversation_id, m.user_id AS user_id, m.id AS last_message_id").
		Joins("JOIN (SELECT conversation_id AS cid, MAX(id) AS max_id FROM agent_messages GROUP BY conversation_id) AS t "+
			"ON t.cid = m.conversation_id AND t.max_id = m.id").
		Where("m.role = ?", "user").
		Scan(&rows).Error
	return rows, err
}
