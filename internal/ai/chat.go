// Package ai 把「模型选模 + 意图/实体预分析 + MCP 工具循环」串起来。
//
// 放在 api 与 services 之外，避免 services → agent → mcp → services 的循环依赖。
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"jenken827.com/jenken827/money-tracker/internal/agent"
	"jenken827.com/jenken827/money-tracker/internal/archive"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/internal/mcp"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// Input 一轮对话输入
type Input struct {
	Text    string
	Images  []agent.Image
	History []agent.Turn
	// SessionID 同一对话稳定复用（OpenCode 等提供商用于路由 / 缓存）
	SessionID string
}

// Route 本轮使用的模型分工
type Route struct {
	Intent        string
	IntentModel   string
	EntityModel   string
	ExecutorModel string
	FallbackModel string
	AutoModel     bool
}

// Result 对话结果
type Result struct {
	Reply string
	Steps []agent.Step
	Route Route
}

// Chat 执行一轮对话。
//
// 自动选模开启时：L1 判意图 → L2 对齐实体 → 按复杂度选 L3/L4 执行模型；
// 关闭时：只用用户指定的模型，但仍附带零成本的 L3 规则槽位提示。
func Chat(ctx context.Context, userId string, rt services.AgentRuntime, in Input) (*Result, error) {
	if !rt.Enabled {
		return nil, fmt.Errorf("还没有配置 AI 模型，请先在设置里填写提供商、模型和 API Key")
	}
	if len(in.Images) > 0 && !rt.Vision {
		return nil, fmt.Errorf("当前没有开启图片理解，请先在 AI 设置里打开")
	}

	sessionID := strings.TrimSpace(in.SessionID)
	if sessionID == "" {
		sessionID = agent.NewSessionID()
	}
	rt.SessionID = sessionID
	archive.RecordUser(userId, sessionID, in.Text, len(in.Images))

	log := llog.L().WithFields(logrus.Fields{
		"user_id":    userId,
		"session_id": sessionID,
		"text":       logText(in.Text, 1000),
		"images":     len(in.Images),
		"provider":   rt.Provider,
		"model":      rt.Model,
		"auto_model": rt.AutoModel,
	})
	log.Info("ai chat start")

	timeout := time.Duration(rt.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(rt.MaxRounds+3)*timeout)
	defer cancel()

	principal := &mcp.Principal{UserID: userIDOf(userId), AllowRead: true, AllowWrite: true}
	settings := mcp.Settings{
		AllowWrite:  true,
		CallTimeout: 30 * time.Second,
		Version:     "app",
	}
	tools := mcp.Tools(true, true)

	slots := agent.ExtractSlots(in.Text)
	route := Route{AutoModel: rt.AutoModel}
	hints := ""
	executorModel := rt.Model
	hasImage := len(in.Images) > 0

	if rt.AutoModel {
		plan := ensurePlan(ctx, userId, rt)
		route.IntentModel = plan.Intent
		route.EntityModel = plan.Entity
		route.FallbackModel = plan.Fallback

		var intent *agent.Intent
		var alignment *agent.Alignment
		if strings.TrimSpace(in.Text) != "" {
			vocab := loadVocabulary(ctx, userId)
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				intent = agent.ClassifyIntent(ctx, configFor(rt, plan.Intent), in.Text, hasImage)
			}()
			go func() {
				defer wg.Done()
				alignment = agent.AlignEntities(ctx, configFor(rt, plan.Entity), in.Text, vocab)
			}()
			wg.Wait()
		}
		if intent == nil {
			intent = agent.HeuristicIntent(in.Text, hasImage)
		}
		route.Intent = intent.Name
		hints = buildHints(intent, alignment, slots)
		executorModel = chooseExecutor(plan, intent, hasImage, in.Text)
	} else {
		if summary := slots.Summary(); summary != "" {
			hints = "规则抽取的槽位：" + summary
		}
	}
	route.ExecutorModel = executorModel

	client := agent.NewClient(configFor(rt, executorModel))
	runResult, err := agent.Run(ctx, client, tools, principal, settings, agent.Input{
		Text:    in.Text,
		Images:  in.Images,
		History: in.History,
		Context: hints,
	})
	if err != nil {
		archive.RecordAssistant(userId, sessionID, err.Error(), "", "", true)
		archive.Notify(userId)
		log.WithError(err).Error("ai chat failed")
		return nil, err
	}
	stepsJSON, _ := json.Marshal(runResult.Steps)
	routeJSON, _ := json.Marshal(route)
	archive.RecordAssistant(userId, sessionID, runResult.Reply, string(stepsJSON), string(routeJSON), false)
	archive.Notify(userId)
	log.WithFields(logrus.Fields{
		"intent":         route.Intent,
		"intent_model":   route.IntentModel,
		"entity_model":   route.EntityModel,
		"executor_model": route.ExecutorModel,
		"fallback_model": route.FallbackModel,
		"steps":          len(runResult.Steps),
		"reply":          logText(runResult.Reply, 1000),
	}).Info("ai chat completed")
	return &Result{Reply: runResult.Reply, Steps: runResult.Steps, Route: route}, nil
}

// logText 限制日志里的长文本，避免一次对话把日志撑爆。
func logText(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}

// chooseExecutor 简单/短句走 L3 轻量模型，复杂/图片/未知意图走 L4 兜底
func chooseExecutor(plan *services.AgentModelPlan, intent *agent.Intent, hasImage bool, text string) string {
	if hasImage || len([]rune(text)) > 80 {
		return plan.Fallback
	}
	if intent == nil || intent.Name == "other" || intent.Complexity == "complex" || intent.Confidence < 0.55 {
		return plan.Fallback
	}
	if plan.Action == "" {
		return plan.Fallback
	}
	return plan.Action
}

// buildHints 预分析 → 给执行模型的一段上下文
func buildHints(intent *agent.Intent, alignment *agent.Alignment, slots agent.Slots) string {
	var lines []string
	if intent != nil {
		lines = append(lines, fmt.Sprintf("意图：%s（复杂度 %s，置信度 %.2f，来源：%s）",
			intent.Name, intent.Complexity, intent.Confidence, intent.Reason))
	}
	if summary := slots.Summary(); summary != "" {
		lines = append(lines, "规则槽位："+summary)
	}
	if alignment != nil {
		var parts []string
		if alignment.Account != "" {
			parts = append(parts, "账户="+alignment.Account)
		}
		if alignment.Category != "" {
			parts = append(parts, "分类="+alignment.Category)
		}
		if len(alignment.Tags) > 0 {
			parts = append(parts, "标签="+strings.Join(alignment.Tags, "、"))
		}
		if len(alignment.Items) > 0 {
			parts = append(parts, "物品="+strings.Join(alignment.Items, "、"))
		}
		if len(parts) > 0 {
			lines = append(lines, "实体对齐："+strings.Join(parts, "；"))
		}
	}
	return strings.Join(lines, "\n")
}

// configFor 同一份连接信息，换一个模型名
func configFor(rt services.AgentRuntime, model string) agent.Config {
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
		Timeout:   time.Duration(rt.TimeoutSeconds) * time.Second,
	}
}

// loadVocabulary 账户/分类/标签/库存名称（只给 L2 对齐用，失败时忽略）
func loadVocabulary(ctx context.Context, userId string) agent.Vocabulary {
	var vocab agent.Vocabulary
	if list, _, e := services.AssetAccountList(ctx, userId, &native.AssetAccountListReq{Page: ptrInt32(1), PageSize: ptrInt32(200)}); e == nil {
		for _, item := range list {
			vocab.Accounts = append(vocab.Accounts, item.GetName())
		}
	}
	if list, _, e := services.CategoryList(ctx, userId, &native.CategoryListReq{Page: ptrInt32(1), PageSize: ptrInt32(500)}); e == nil {
		for _, item := range list {
			vocab.Categories = append(vocab.Categories, item.GetName())
		}
	}
	if list, _, e := services.TagList(ctx, userId, &native.TagListReq{Page: ptrInt32(1), PageSize: ptrInt32(300)}); e == nil {
		for _, item := range list {
			vocab.Tags = append(vocab.Tags, item.GetName())
		}
	}
	if list, e := services.InventorySearch(ctx, userId, "", "", true); e == nil {
		for i, item := range list {
			if i >= 100 {
				break
			}
			vocab.Items = append(vocab.Items, item.Name)
		}
	}
	return vocab
}

func ptrInt32(value int32) *int32 { return &value }

func userIDOf(userId string) uint32 {
	value, err := strconv.ParseUint(userId, 10, 32)
	if err != nil {
		return 0
	}
	return uint32(value)
}
