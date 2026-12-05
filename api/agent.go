package api

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/homekeeper/internal/agent"
	"jenken827.com/jenken827/homekeeper/internal/ai"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/response"
)

const (
	maxChatTextRunes = 4000
	maxHistoryTurns  = 20
	maxImageBytes    = 10 << 20
	maxImagesBytes   = 12 << 20
	maxAudioBytes    = 10 << 20
)

// AgentServer AI 助手服务
type AgentServer struct{}

var _ = (nativeconnect.AgentServiceHandler)((*AgentServer)(nil))

// AgentConfigGet 读取当前用户的模型配置
func (s *AgentServer) AgentConfigGet(ctx context.Context, req *connect.Request[native.AgentConfigGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	rt := services.AgentRuntimeConfig(userId)
	return response.SuccessResp(agentViewToPB(services.AgentViewOf(rt)))
}

// AgentProviderList 预置提供商列表
func (s *AgentServer) AgentProviderList(ctx context.Context, req *connect.Request[native.AgentConfigGetReq]) (*connect.Response[native.BaseResp], error) {
	return response.SuccessResp(&native.AgentProviderListRespData{List: services.AgentProviders()})
}

// AgentChat 对话：模型 → 工具 → 回话
//
// 这一轮的消息与图片都会落库（消息进 agent_messages、图片进 attachments），
// 并把图片 id 放进 ctx —— MCP 工具记流水/入库时据此自动把图片挂到新实体上。
// 模型上下文用服务端最近的消息，不再依赖客户端回放 history。
func (s *AgentServer) AgentChat(ctx context.Context, req *connect.Request[native.AgentChatReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	// ocr:n = 只识别第 n 张图。没写 ocr 的图片只存起来当附件（物品照片没有识别价值），
	// 这样「随手拍张物品照」不会白白多花一次视觉推理，也不会被当成小票乱记账。
	rawText := strings.TrimSpace(req.Msg.GetMessage())
	text, ocrImages := splitOCRDirective(rawText)
	if text == "" && len(req.Msg.GetImages()) == 0 {
		return response.ErrResp(&models.Err{E: errors.New("消息不能为空"), C: native.RespCode_PARAMS_ERROR})
	}
	if len([]rune(text)) > maxChatTextRunes {
		return response.ErrResp(&models.Err{E: fmt.Errorf("消息太长（上限 %d 字）", maxChatTextRunes), C: native.RespCode_PARAMS_ERROR})
	}

	images, err := chatImages(req.Msg.GetImages())
	if err != nil {
		return response.ErrResp(&models.Err{E: err, C: native.RespCode_PARAMS_ERROR})
	}
	for _, index := range ocrImages {
		if index > len(images) {
			return response.ErrResp(&models.Err{
				E: fmt.Errorf("ocr:%d 对不上：这次只有 %d 张图片", index, len(images)),
				C: native.RespCode_PARAMS_ERROR,
			})
		}
	}

	conversation, e := services.AgentConversationEnsure(userId, req.Msg.GetConversationId())
	if e != nil {
		return response.ErrResp(e)
	}
	conversationId := derefConversationId(conversation)
	if chatRunning(conversationId) {
		// 先挡住，别把这条用户消息落库——那一轮还在跑，落进去就变成「有去无回」
		return response.ErrResp(&models.Err{
			E: errors.New("上一轮还在处理中，等它回完再发"),
			C: native.RespCode_PARAMS_ERROR,
		})
	}

	// 先存图：附件 id 要跟着这一轮走，工具写库时才能认出来
	attachmentIds := make([]uint32, 0, len(images))
	for _, image := range images {
		id, saveErr := services.AttachmentSave(ctx, userId, image.Data, image.MIMEType, "chat")
		if saveErr != nil {
			return response.ErrResp(saveErr)
		}
		attachmentIds = append(attachmentIds, id)
	}

	userMessageId, e := services.AgentMessageAppendUser(conversationId, userId, text, attachmentIds)
	if e != nil {
		return response.ErrResp(e)
	}
	services.AgentConversationTouch(conversationId, userId, text)

	// 只存图、不识别：给一句明确的操作提示，不白跑一次模型
	if len(ocrImages) == 0 {
		if text == "" {
			hint := imageOnlyHint(len(images))
			replyId, _ := services.AgentMessageAppendReply(conversationId, userId, hint, nil, nil, false, req.Msg.GetSessionId())
			return response.SuccessResp(&native.AgentChatRespData{
				Reply: &hint, Steps: []*native.AgentStep{}, Route: nil,
				ConversationId: &conversationId,
				UserMessageId:  &userMessageId,
				ReplyMessageId: &replyId,
			})
		}
		// 有文字没 ocr：正常走纯文本链路，图片只作为附件跟着这一轮
		images = nil
	} else {
		picked := make([]agent.Image, 0, len(ocrImages))
		for _, index := range ocrImages {
			picked = append(picked, images[index-1])
		}
		images = picked
		if text == "" {
			text = "请识别这张图片的内容，按需要处理。"
		}
	}

	// 图片不进模型，但要告诉模型「这一轮带了图」，否则用户说「这张图」时会答非所问
	promptText := text
	if len(images) == 0 && len(attachmentIds) > 0 {
		promptText = text + fmt.Sprintf(
			"\n\n（本轮另附 %d 张图片，未做识别，已存为附件；如需挂到物品或流水可调用 attach_image，需要识别内容则请用户加 ocr:序号。）",
			len(attachmentIds))
	}

	history := chatHistory(req.Msg.GetHistory())
	if len(history) == 0 {
		history = serverChatHistory(conversationId)
	}

	rt := services.AgentRuntimeConfig(userId)
	input := ai.Input{
		Text:      promptText,
		Images:    images,
		History:   history,
		SessionID: req.Msg.GetSessionId(),
	}
	// 让工具能拿到本轮图片：写库后自动关联
	chatCtx := services.WithConversationID(services.WithAttachmentIDs(ctx, attachmentIds), conversationId)

	// 一轮对话是**服务端任务**：用脱离请求的 ctx 跑，客户端断开 / 切后台都不会中断，
	// 结果（助手消息或错误消息）照样落库；重连后拉历史就能看到。
	// 同一段对话同时只允许一轮，避免两条消息交叉落库。
	if !beginChatRun(conversationId) {
		return response.ErrResp(&models.Err{
			E: errors.New("上一轮还在处理中，等它回完再发"),
			C: native.RespCode_PARAMS_ERROR,
		})
	}
	outcome := make(chan chatOutcome, 1)
	go func() {
		defer endChatRun(conversationId)
		outcome <- runChatTask(context.WithoutCancel(chatCtx), userId, rt, input,
			conversationId, userMessageId, req.Msg.GetSessionId())
	}()

	select {
	case res := <-outcome:
		if res.err != nil {
			return response.ErrResp(&models.Err{E: res.err, C: native.RespCode_INTERNAL_ERROR})
		}
		return response.SuccessResp(res.data)
	case <-ctx.Done():
		// 客户端走了：这一轮仍在后台跑，结果会落库，下次拉历史就有
		return nil, ctx.Err()
	}
}

// chatOutcome 一轮对话的结果（消息已落库，这里只负责回给还在的请求方）
type chatOutcome struct {
	data *native.AgentChatRespData
	err  error
}

// chatRuns 正在跑的对话（key = conversationID）
var chatRuns sync.Map

func beginChatRun(conversationId uint32) bool {
	_, loaded := chatRuns.LoadOrStore(conversationId, struct{}{})
	return !loaded
}

func endChatRun(conversationId uint32) { chatRuns.Delete(conversationId) }

func chatRunning(conversationId uint32) bool {
	_, running := chatRuns.Load(conversationId)
	return running
}

// runChatTask 跑一轮模型 + 工具并落库。
//
// panic 也要写一条错误消息：否则界面那边只能靠轮询超时，用户永远不知道发生了什么。
func runChatTask(ctx context.Context, userId string, rt services.AgentRuntime, in ai.Input,
	conversationId, userMessageId uint32, sessionId string) (out chatOutcome) {
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("AI 处理异常：%v", r)
			_, _ = services.AgentMessageAppendReply(conversationId, userId, msg, nil, nil, true, sessionId)
			out = chatOutcome{err: errors.New(msg)}
		}
	}()

	result, err := ai.Chat(ctx, userId, rt, in)
	if err != nil {
		// 失败也留一条消息，用户翻历史能看到当时为什么没成
		_, _ = services.AgentMessageAppendReply(conversationId, userId, err.Error(), nil, nil, true, sessionId)
		return chatOutcome{err: err}
	}

	steps := make([]*native.AgentStep, 0, len(result.Steps))
	storedSteps := make([]services.AgentMessageSteps, 0, len(result.Steps))
	for _, step := range result.Steps {
		toolName, title, summary := step.Tool, step.Title, step.Summary
		isError, isWrite := step.IsError, step.IsWrite
		steps = append(steps, &native.AgentStep{
			Tool: &toolName, Title: &title, Summary: &summary,
			IsError: &isError, IsWrite: &isWrite,
		})
		storedSteps = append(storedSteps, services.AgentMessageSteps{
			Tool: step.Tool, Title: step.Title, Summary: step.Summary,
			IsError: step.IsError, IsWrite: step.IsWrite,
		})
	}
	route := chatRouteToPB(result.Route)
	storedRoute := &services.AgentMessageRoute{
		Intent: result.Route.Intent, IntentModel: result.Route.IntentModel,
		EntityModel: result.Route.EntityModel, ExecutorModel: result.Route.ExecutorModel,
		FallbackModel: result.Route.FallbackModel, AutoModel: result.Route.AutoModel,
	}
	replyMessageId, e := services.AgentMessageAppendReply(conversationId, userId, result.Reply, storedSteps, storedRoute, false, sessionId)
	if e != nil {
		return chatOutcome{err: e.E}
	}
	services.AgentConversationTouch(conversationId, userId, "")

	reply := result.Reply
	return chatOutcome{data: &native.AgentChatRespData{
		Reply: &reply, Steps: steps, Route: route,
		ConversationId: &conversationId,
		UserMessageId:  &userMessageId,
		ReplyMessageId: &replyMessageId,
	}}
}

// AgentConversationList 我的对话列表
func (s *AgentServer) AgentConversationList(ctx context.Context, req *connect.Request[native.AgentConversationListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list := services.AgentConversationList(userId, int(req.Msg.GetLimit()))
	return response.SuccessResp(&native.AgentConversationListRespData{List: list})
}

// AgentMessageList 拉取历史消息（含图片附件元信息）
func (s *AgentServer) AgentMessageList(ctx context.Context, req *connect.Request[native.AgentMessageListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	conversationId := req.Msg.GetConversationId()
	if conversationId == 0 {
		row, e := services.AgentConversationEnsure(userId, 0)
		if e != nil {
			return response.ErrResp(e)
		}
		conversationId = derefConversationId(row)
	} else if _, e := services.AgentConversationEnsure(userId, conversationId); e != nil {
		return response.ErrResp(e)
	}
	list, hasMore, convId := services.AgentMessageListView(conversationId, req.Msg.GetBeforeId(), int(req.Msg.GetLimit()))
	return response.SuccessResp(&native.AgentMessageListRespData{
		List: list, HasMore: &hasMore, ConversationId: &convId,
	})
}

// serverChatHistory 服务端保存的最近几轮，转成模型上下文
func serverChatHistory(conversationId uint32) []agent.Turn {
	rows := services.AgentHistoryForModel(conversationId, maxHistoryTurns*2)
	// 最后一条是本轮用户消息，别重复喂给模型
	if len(rows) > 0 {
		rows = rows[:len(rows)-1]
	}
	out := make([]agent.Turn, 0, len(rows))
	for _, row := range rows {
		out = append(out, agent.Turn{Role: row.Role, Content: row.Text})
	}
	return out
}

// AgentTranscribe 语音 → 文字
func (s *AgentServer) AgentTranscribe(ctx context.Context, req *connect.Request[native.AgentTranscribeReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	audio := req.Msg.GetAudio()
	if len(audio) == 0 {
		return response.ErrResp(&models.Err{E: errors.New("音频不能为空"), C: native.RespCode_PARAMS_ERROR})
	}
	if len(audio) > maxAudioBytes {
		return response.ErrResp(&models.Err{E: fmt.Errorf("音频太大（上限 %d MB）", maxAudioBytes>>20), C: native.RespCode_PARAMS_ERROR})
	}
	rt := services.AgentRuntimeConfig(userId)
	if !rt.Enabled {
		return response.ErrResp(&models.Err{E: errors.New("还没有配置 AI 模型"), C: native.RespCode_PARAMS_ERROR})
	}
	text, err := agent.Transcribe(ctx, aiConfig(rt, rt.Model), audio, req.Msg.GetMimeType(), req.Msg.GetLanguage())
	if err != nil {
		return response.ErrResp(&models.Err{E: err, C: native.RespCode_INTERNAL_ERROR})
	}
	if strings.TrimSpace(text) == "" {
		return response.ErrResp(&models.Err{E: errors.New("没有识别出文字，请靠近一点再说一次"), C: native.RespCode_PARAMS_ERROR})
	}
	return response.SuccessResp(&native.AgentTranscribeRespData{Text: &text})
}

// AgentModelPlanRefresh 用主模型重新分析模型列表并分工
func (s *AgentServer) AgentModelPlanRefresh(ctx context.Context, req *connect.Request[native.AgentModelPlanRefreshReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	rt := services.AgentRuntimeConfig(userId)
	if _, err := ai.RefreshPlan(ctx, userId, rt); err != nil {
		return response.ErrResp(&models.Err{E: err, C: native.RespCode_INTERNAL_ERROR})
	}
	rt = services.AgentRuntimeConfig(userId)
	return response.SuccessResp(agentViewToPB(services.AgentViewOf(rt)))
}

// ===== 辅助 =====

func noUserErr() *models.Err {
	return &models.Err{E: errors.New("用户未登录"), C: native.RespCode_TOKEN_INVALID}
}

func chatImages(list []*native.AgentImage) ([]agent.Image, error) {
	if len(list) == 0 {
		return nil, nil
	}
	if len(list) > 4 {
		return nil, errors.New("一次最多带 4 张图片")
	}
	total := 0
	out := make([]agent.Image, 0, len(list))
	for _, image := range list {
		data := image.GetData()
		if len(data) == 0 {
			continue
		}
		if len(data) > maxImageBytes {
			return nil, fmt.Errorf("单张图片太大（上限 %d MB）", maxImageBytes>>20)
		}
		mimeType := strings.ToLower(strings.TrimSpace(image.GetMimeType()))
		if mimeType != "" && !strings.HasPrefix(mimeType, "image/") {
			return nil, errors.New("只支持图片文件")
		}
		total += len(data)
		if total > maxImagesBytes {
			return nil, fmt.Errorf("图片总大小超限（上限 %d MB）", maxImagesBytes>>20)
		}
		out = append(out, agent.Image{Data: data, MIMEType: mimeType})
	}
	return out, nil
}

func chatHistory(list []*native.AgentChatTurn) []agent.Turn {
	if len(list) > maxHistoryTurns {
		list = list[len(list)-maxHistoryTurns:]
	}
	out := make([]agent.Turn, 0, len(list))
	for _, turn := range list {
		content := strings.TrimSpace(turn.GetContent())
		if content == "" {
			continue
		}
		if len([]rune(content)) > 2000 {
			content = string([]rune(content)[:2000])
		}
		out = append(out, agent.Turn{Role: turn.GetRole(), Content: content})
	}
	return out
}

func aiConfig(rt services.AgentRuntime, model string) agent.Config {
	return agent.Config{
		Provider:  rt.Provider,
		Protocol:  rt.Protocol,
		BaseURL:   rt.BaseURL,
		ModelsURL: rt.ModelsURL,
		Headers:   rt.Headers,
		SessionID: rt.SessionID,
		APIKey:    rt.APIKey,
		Model:     model,
		ASRModel:  rt.ASRModel,
		Vision:    rt.Vision,
		MaxRounds: rt.MaxRounds,
	}
}

func agentViewToPB(view services.AgentView) *native.AgentConfigView {
	plan := make([]*native.AgentTaskModel, 0, len(view.ModelPlan))
	for _, item := range view.ModelPlan {
		task, title, model, reason := item.Task, item.Title, item.Model, item.Reason
		plan = append(plan, &native.AgentTaskModel{
			Task: &task, Title: &title, Model: &model, Reason: &reason,
		})
	}
	return &native.AgentConfigView{
		Enabled:         &view.Enabled,
		Provider:        &view.Provider,
		BaseUrl:         &view.BaseURL,
		Model:           &view.Model,
		ApiKeySet:       &view.APIKeySet,
		AsrModel:        &view.ASRModel,
		AsrEnabled:      &view.ASREnabled,
		Vision:          &view.Vision,
		MaxRounds:       int32Ptr(int32(view.MaxRounds)),
		TimeoutSeconds:  int32Ptr(int32(view.TimeoutSeconds)),
		AutoModel:       &view.AutoModel,
		ModelPlan:       plan,
		ModelPlanReason: strPtr(view.PlanReason),
		ModelPlanAt:     strPtr(view.PlanAt),
		Source:          &view.Source,
	}
}

func chatRouteToPB(route ai.Route) *native.AgentChatRoute {
	intent, intentModel := route.Intent, route.IntentModel
	entityModel, executorModel := route.EntityModel, route.ExecutorModel
	fallbackModel, autoModel := route.FallbackModel, route.AutoModel
	return &native.AgentChatRoute{
		Intent: &intent, IntentModel: &intentModel, EntityModel: &entityModel,
		ExecutorModel: &executorModel, FallbackModel: &fallbackModel, AutoModel: &autoModel,
	}
}

func int32Ptr(value int32) *int32 { return &value }

func strPtr(value string) *string { return &value }

// derefConversationId 取对话 id（生成的结构体只有指针字段）
func derefConversationId(row *entity.AgentConversationORM) uint32 {
	if row == nil || row.Id == nil {
		return 0
	}
	return *row.Id
}

// splitOCRDirective 从消息里取出 ocr:n 指令，返回（去掉指令的文本, 需要识别的图片序号）
//
// 支持 `ocr:2`、`ocr:1,3`、`ocr：1`（全角冒号）；序号从 1 开始。
// 指令会被从正文里删掉——它只是给客户端的开关，不该进聊天记录或喂给模型。
func splitOCRDirective(text string) (string, []int) {
	re := regexp.MustCompile(`(?i)\bocr\s*[:：]\s*([0-9][0-9,\s、]*)`)
	matches := re.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text, nil
	}
	var indexes []int
	for _, m := range matches {
		for _, part := range regexp.MustCompile(`[0-9]+`).FindAllString(text[m[2]:m[3]], -1) {
			if n, err := strconv.Atoi(part); err == nil && n > 0 {
				indexes = append(indexes, n)
			}
		}
	}
	cleaned := re.ReplaceAllString(text, " ")
	return strings.TrimSpace(strings.Join(strings.Fields(cleaned), " ")), dedupeInts(indexes)
}

func dedupeInts(in []int) []int {
	seen := make(map[int]bool, len(in))
	out := make([]int, 0, len(in))
	for _, v := range in {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// imageOnlyHint 只发图没写指令时的提示
func imageOnlyHint(count int) string {
	if count == 1 {
		return "图片已存好。需要识别内容（比如小票）时，在图后面写上 ocr:1 再发一次。"
	}
	return fmt.Sprintf("图片已存好（共 %d 张）。需要识别哪张就在消息里写 ocr:序号，例如识别第 2 张写 ocr:2。", count)
}
