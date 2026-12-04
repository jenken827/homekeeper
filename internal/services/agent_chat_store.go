package services

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// 对话标题取第一条用户消息的前若干字，够在列表里认出是哪次对话
const conversationTitleRunes = 18

// AgentMessageSteps 工具调用记录（存 JSON，前端原样回放）
type AgentMessageSteps struct {
	Tool    string `json:"tool"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	IsError bool   `json:"is_error"`
	IsWrite bool   `json:"is_write"`
}

// AgentMessageRoute 本轮模型分工（存 JSON）
type AgentMessageRoute struct {
	Intent        string `json:"intent"`
	IntentModel   string `json:"intent_model"`
	EntityModel   string `json:"entity_model"`
	ExecutorModel string `json:"executor_model"`
	FallbackModel string `json:"fallback_model"`
	AutoModel     bool   `json:"auto_model"`
}

// AgentConversationEnsure 取用户当前对话；没有就新建一条。
//
// 现在 UI 是一条主线（不让人在多个会话之间切），所以 conversation_id = 0
// 一律落到「最近一条」。将来要做多会话，前端把这个 id 传回来即可。
func AgentConversationEnsure(userId string, conversationId uint32) (*entity.AgentConversationORM, *models.Err) {
	if userId == "" {
		return nil, &models.Err{E: errors.New("用户未登录"), C: native.RespCode_TOKEN_INVALID}
	}
	if conversationId != 0 {
		row, err := db.AgentConversationGetById(conversationId, userId)
		if err != nil {
			return nil, &models.Err{E: errors.New("对话不存在"), C: native.RespCode_PARAMS_ERROR}
		}
		return row, nil
	}
	row, err := db.AgentConversationLatest(userId)
	if err == nil {
		return row, nil
	}
	row, err = db.AgentConversationCreate(userId, "新的对话")
	if err != nil {
		return nil, &models.Err{E: errors.New("创建对话失败"), C: native.RespCode_INTERNAL_ERROR}
	}
	return row, nil
}

// AgentMessageAppendUser 记录用户这条消息（含图片附件）
func AgentMessageAppendUser(conversationId uint32, userId, text string, attachmentIds []uint32) (uint32, *models.Err) {
	role := "user"
	row := &entity.AgentMessageORM{
		UserId:         strPtrValue(userId),
		ConversationId: &conversationId,
		Role:           &role,
		Text:           strPtrValue(text),
	}
	if err := db.AgentMessageCreate(row); err != nil {
		return 0, &models.Err{E: errors.New("保存消息失败"), C: native.RespCode_INTERNAL_ERROR}
	}
	id := derefUint32(row.Id)
	if err := db.AgentMessageAttach(id, attachmentIds); err != nil {
		return 0, &models.Err{E: errors.New("保存图片关联失败"), C: native.RespCode_INTERNAL_ERROR}
	}
	return id, nil
}

// AgentMessageAppendReply 记录助手这条消息
func AgentMessageAppendReply(conversationId uint32, userId, text string, steps []AgentMessageSteps, route *AgentMessageRoute, isError bool, sessionId string) (uint32, *models.Err) {
	role := "assistant"
	stepsJSON, _ := json.Marshal(steps)
	routeJSON := ""
	if route != nil {
		if raw, err := json.Marshal(route); err == nil {
			routeJSON = string(raw)
		}
	}
	row := &entity.AgentMessageORM{
		UserId:         strPtrValue(userId),
		ConversationId: &conversationId,
		Role:           &role,
		Text:           strPtrValue(text),
		StepsJson:      strPtrValue(string(stepsJSON)),
		IsError:        &isError,
	}
	if routeJSON != "" {
		row.RouteJson = strPtrValue(routeJSON)
	}
	if sessionId != "" {
		row.SessionId = strPtrValue(sessionId)
	}
	if err := db.AgentMessageCreate(row); err != nil {
		return 0, &models.Err{E: errors.New("保存回复失败"), C: native.RespCode_INTERNAL_ERROR}
	}
	return derefUint32(row.Id), nil
}

// AgentConversationTouch 更新最后一条消息时间；第一条用户消息顺便当标题
func AgentConversationTouch(conversationId uint32, userId, firstUserText string) {
	title := ""
	if conversationId != 0 && firstUserText != "" {
		row, err := db.AgentConversationGetById(conversationId, userId)
		// 标题还是默认值时才改，免得每轮都覆盖
		if err == nil && derefStr(row.Title) == "新的对话" {
			title = titleFrom(firstUserText)
		}
	}
	_ = db.AgentConversationTouch(conversationId, title, time.Now())
}

func titleFrom(text string) string {
	text = strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	if text == "" {
		return "图片"
	}
	runes := []rune(text)
	if len(runes) <= conversationTitleRunes {
		return text
	}
	return string(runes[:conversationTitleRunes]) + "…"
}

// AgentConversationList 对话列表视图
func AgentConversationList(userId string, limit int) []*native.AgentConversationView {
	rows, counts, lasts, err := db.AgentConversationList(userId, limit)
	if err != nil {
		return nil
	}
	out := make([]*native.AgentConversationView, 0, len(rows))
	for _, row := range rows {
		id := derefUint32(row.Id)
		title := derefStr(row.Title)
		count := counts[id]
		last := lasts[id]
		out = append(out, &native.AgentConversationView{
			Id:            &id,
			Title:         &title,
			LastMessageAt: timestampOf(row.LastMessageAt),
			MessageCount:  &count,
			LastMessageId: &last,
		})
	}
	return out
}

// AgentMessageListView 消息列表（含图片附件元信息）
func AgentMessageListView(conversationId uint32, beforeId uint32, limit int) ([]*native.AgentMessageView, bool, uint32) {
	rows, hasMore, err := db.AgentMessageList(conversationId, beforeId, limit)
	if err != nil {
		return nil, false, conversationId
	}
	out := make([]*native.AgentMessageView, 0, len(rows))
	for _, row := range rows {
		out = append(out, messageViewOf(row))
	}
	return out, hasMore, conversationId
}

func messageViewOf(row *entity.AgentMessageORM) *native.AgentMessageView {
	id := derefUint32(row.Id)
	convId := derefUint32(row.ConversationId)
	role := derefStr(row.Role)
	text := derefStr(row.Text)
	isError := derefBool(row.IsError)
	view := &native.AgentMessageView{
		Id:             &id,
		ConversationId: &convId,
		Role:           &role,
		Text:           &text,
		IsError:        &isError,
		CreatedAt:      timestampOf(row.CreatedAt),
	}
	if raw := derefStr(row.StepsJson); raw != "" {
		var steps []AgentMessageSteps
		if json.Unmarshal([]byte(raw), &steps) == nil {
			for _, st := range steps {
				tool, title, summary := st.Tool, st.Title, st.Summary
				isWrite, isErr := st.IsWrite, st.IsError
				view.Steps = append(view.Steps, &native.AgentStep{
					Tool: &tool, Title: &title, Summary: &summary,
					IsWrite: &isWrite, IsError: &isErr,
				})
			}
		}
	}
	if raw := derefStr(row.RouteJson); raw != "" {
		var route AgentMessageRoute
		if json.Unmarshal([]byte(raw), &route) == nil {
			intent, intentModel := route.Intent, route.IntentModel
			entityModel, executor, fallback := route.EntityModel, route.ExecutorModel, route.FallbackModel
			autoModel := route.AutoModel
			view.Route = &native.AgentChatRoute{
				Intent: &intent, IntentModel: &intentModel, EntityModel: &entityModel,
				ExecutorModel: &executor, FallbackModel: &fallback, AutoModel: &autoModel,
			}
		}
	}
	if ids, err := db.AttachmentIDsOfMessage(id); err == nil {
		view.Attachments = AttachmentViewsOf(ids)
	}
	return view
}

// AgentHistoryForModel 把最近的消息拼成模型上下文（只带文本）
func AgentHistoryForModel(conversationId uint32, maxTurns int) []struct{ Role, Text string } {
	rows, err := db.AgentMessageRecent(conversationId, maxTurns)
	if err != nil {
		return nil
	}
	out := make([]struct{ Role, Text string }, 0, len(rows))
	for _, row := range rows {
		if strings.TrimSpace(derefStr(row.Text)) == "" {
			continue
		}
		if derefBool(row.IsError) {
			continue
		}
		out = append(out, struct{ Role, Text string }{Role: derefStr(row.Role), Text: derefStr(row.Text)})
	}
	return out
}

// AgentTransactionAttachments 某笔流水的图片（给视图用）
func AgentTransactionAttachments(transactionId uint32) []*native.AttachmentView {
	ids, err := db.AttachmentIDsOfTransaction(transactionId)
	if err != nil {
		return nil
	}
	return AttachmentViewsOf(ids)
}

// AgentInventoryAttachments 某个物品的图片
func AgentInventoryAttachments(itemId uint32) []*native.AttachmentView {
	ids, err := db.AttachmentIDsOfInventoryItem(itemId)
	if err != nil {
		return nil
	}
	return AttachmentViewsOf(ids)
}

// pbTimestamp 空值安全的时间转换
func pbTimestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

// ===== ORM 取值小工具（生成的结构体只有指针字段）=====

func derefU64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

func derefI32(v *int32) int32 {
	if v == nil {
		return 0
	}
	return *v
}

func derefBool(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}

// AgentRecoverInterruptedRuns 启动时收尾：上一轮在服务重启时被打断的对话，
// 补一条错误消息。它可能是客户端断开后才开始跑的那一轮（服务端任务），
// 不补的话客户端只能靠轮询超时，用户看到的是「发出去没反应」。
func AgentRecoverInterruptedRuns() {
	rows, err := db.AgentConversationsAwaitingReply()
	if err != nil {
		llog.L().Warnf("扫描未完成的对话失败: %v", err)
		return
	}
	recovered := 0
	for _, row := range rows {
		_, e := AgentMessageAppendReply(row.ConversationId, row.UserId,
			"上一轮处理被服务重启打断了（服务端任务没跑完），请重发一次。",
			nil, nil, true, "")
		if e == nil {
			recovered++
		}
	}
	if recovered > 0 {
		llog.L().Infof("已为 %d 段对话补上中断提示", recovered)
	}
}
