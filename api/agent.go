package api

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/money-tracker/internal/agent"
	"jenken827.com/jenken827/money-tracker/internal/ai"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"jenken827.com/jenken827/money-tracker/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/money-tracker/server/response"
)

const (
	maxChatTextRunes = 4000
	maxHistoryTurns  = 20
	maxImageBytes    = 6 << 20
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

// AgentConfigSave 保存当前用户的模型配置
func (s *AgentServer) AgentConfigSave(ctx context.Context, req *connect.Request[native.AgentConfigSaveReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	msg := req.Msg
	input := services.AgentSaveInput{
		Provider:       msg.GetProvider(),
		BaseURL:        msg.GetBaseUrl(),
		Model:          strings.TrimSpace(msg.GetModel()),
		APIKey:         strings.TrimSpace(msg.GetApiKey()),
		ClearAPIKey:    msg.GetRemoveApiKey(),
		ASRModel:       strings.TrimSpace(msg.GetAsrModel()),
		AutoModel:      msg.GetAutoModel(),
		MaxRounds:      int(msg.GetMaxRounds()),
		TimeoutSeconds: int(msg.GetTimeoutSeconds()),
	}
	if msg.Vision != nil {
		vision := msg.GetVision()
		input.Vision = &vision
	}
	if e := services.AgentSave(userId, input); e != nil {
		return response.ErrResp(e)
	}
	rt := services.AgentRuntimeConfig(userId)
	return response.SuccessResp(agentViewToPB(services.AgentViewOf(rt)))
}

// AgentProviderList 预置提供商列表
func (s *AgentServer) AgentProviderList(ctx context.Context, req *connect.Request[native.AgentConfigGetReq]) (*connect.Response[native.BaseResp], error) {
	return response.SuccessResp(&native.AgentProviderListRespData{List: services.AgentProviders()})
}

// AgentChat 对话：模型 → 工具 → 回话
func (s *AgentServer) AgentChat(ctx context.Context, req *connect.Request[native.AgentChatReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	text := strings.TrimSpace(req.Msg.GetMessage())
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

	rt := services.AgentRuntimeConfig(userId)
	result, err := ai.Chat(ctx, userId, rt, ai.Input{
		Text:      text,
		Images:    images,
		History:   chatHistory(req.Msg.GetHistory()),
		SessionID: req.Msg.GetSessionId(),
	})
	if err != nil {
		return response.ErrResp(&models.Err{E: err, C: native.RespCode_INTERNAL_ERROR})
	}

	steps := make([]*native.AgentStep, 0, len(result.Steps))
	for _, step := range result.Steps {
		toolName, title, summary := step.Tool, step.Title, step.Summary
		isError, isWrite := step.IsError, step.IsWrite
		steps = append(steps, &native.AgentStep{
			Tool: &toolName, Title: &title, Summary: &summary,
			IsError: &isError, IsWrite: &isWrite,
		})
	}
	reply := result.Reply
	resp := &native.AgentChatRespData{Reply: &reply, Steps: steps, Route: chatRouteToPB(result.Route)}
	return response.SuccessResp(resp)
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
	return &models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID}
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
