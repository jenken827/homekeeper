package ai

import (
	"context"
	"fmt"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/agent"
	"jenken827.com/jenken827/money-tracker/internal/providers"
	"jenken827.com/jenken827/money-tracker/internal/services"
)

// RefreshPlan 用主模型重新分析模型列表并分配 L1-L4（界面「重新分析」按钮）。
func RefreshPlan(ctx context.Context, userId string, rt services.AgentRuntime) (*services.AgentModelPlan, error) {
	if !rt.Enabled {
		return nil, fmt.Errorf("还没有配置 AI 模型")
	}
	if !rt.AutoModel {
		return nil, fmt.Errorf("没有开启自动选择模型")
	}
	rt.SessionID = agent.NewSessionID()
	plan, err := buildPlan(ctx, rt)
	if err != nil {
		return nil, err
	}
	if e := services.AgentModelPlanSave(userId, plan); e != nil {
		return nil, e.E
	}
	return plan, nil
}

// ensurePlan 自动选模开启但没有分工结果时，就地分析一次。
//
// 保存失败不影响本轮对话（下次再算），所以这里不把保存错误往上抛。
func ensurePlan(ctx context.Context, userId string, rt services.AgentRuntime) *services.AgentModelPlan {
	if validPlan(rt.Plan) {
		return rt.Plan
	}
	plan, err := buildPlan(ctx, rt)
	if err != nil {
		// 连模型列表都拿不到时退回名称规则（主模型自己当兜底）
		return &services.AgentModelPlan{
			Intent: rt.Model, Entity: rt.Model, Action: rt.Model, Fallback: rt.Model,
			Reason:     "无法获取模型列表，全部使用主模型",
			AnalyzedAt: time.Now().Unix(),
		}
	}
	_ = services.AgentModelPlanSave(userId, plan)
	return plan
}

// buildPlan 拉模型列表 → 主模型分析 → 结构化分工
func buildPlan(ctx context.Context, rt services.AgentRuntime) (*services.AgentModelPlan, error) {
	if rt.SessionID == "" {
		rt.SessionID = agent.NewSessionID()
	}
	models := candidateModels(ctx, rt)
	if len(models) == 0 {
		return nil, fmt.Errorf("没有可用的模型")
	}

	cfg := configFor(rt, rt.Model)
	plan := agent.AnalyzePlan(ctx, cfg, models)
	result := &services.AgentModelPlan{
		Intent:     plan.Intent,
		Entity:     plan.Entity,
		Action:     plan.Action,
		Fallback:   plan.Fallback,
		Reason:     plan.Reason,
		AnalyzedAt: time.Now().Unix(),
	}
	return result, nil
}

// candidateModels 优先查提供商的 /models，失败回退预置列表
func candidateModels(ctx context.Context, rt services.AgentRuntime) []string {
	if models, err := agent.ListModels(ctx, configFor(rt, rt.Model)); err == nil && len(models) > 0 {
		return models
	}
	preset, _ := providers.PresetOf(rt.Provider)
	models := make([]string, 0, len(preset.Models)+1)
	models = append(models, preset.Models...)
	if rt.Model != "" {
		models = append(models, rt.Model)
	}
	return models
}

func validPlan(plan *services.AgentModelPlan) bool {
	if plan == nil {
		return false
	}
	return plan.Intent != "" && plan.Entity != "" && plan.Action != "" && plan.Fallback != ""
}
