package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Intent L1 意图路由结果
type Intent struct {
	Name       string
	Complexity string // simple / complex
	Confidence float64
	Reason     string
}

// intentNames 允许的意图
var intentNames = []string{
	"log_expense", "log_income", "transfer", "create_account",
	"query_spending", "list_transactions", "manage_transaction",
	"receipt", "inventory", "query_account", "other",
}

// ClassifyIntent 用 L1 模型判断意图与复杂度；失败返回 nil（调用方按规则兜底）。
func ClassifyIntent(ctx context.Context, cfg Config, text string, hasImage bool) *Intent {
	client := NewClient(cfg)
	callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	imageNote := "无"
	if hasImage {
		imageNote = "有（用户附了图片）"
	}
	prompt := fmt.Sprintf(`用户这句话：%s
是否附图：%s

从下列意图中选一个（只能选一个）：
log_expense（记一笔支出）, log_income（记一笔收入）, transfer（账户间转账/还款/提现）,
create_account（新建账户）, query_spending（问花了多少/统计）, list_transactions（查流水）,
manage_transaction（改/删流水）, receipt（小票/采购/入库）, inventory（问库存/过期/位置）,
query_account（问账户余额）, other。

复杂度的判定：附图、句子超过 60 字、含多笔金额、意图不明确 → complex；否则 simple。
只输出 JSON，不要解释：
{"intent":"log_expense","complexity":"simple","confidence":0.9,"reason":""}`, text, imageNote)

	reply, err := client.Complete(callCtx, []Message{
		{Role: "system", Content: "你是记账助手的意图分类器，只输出 JSON。"},
		{Role: "user", Content: prompt},
	}, nil)
	if err != nil || reply == nil {
		return nil
	}
	raw := stripCodeFence(contentText(reply.Content))
	var parsed struct {
		Intent     string  `json:"intent"`
		Complexity string  `json:"complexity"`
		Confidence float64 `json:"confidence"`
		Reason     string  `json:"reason"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	if !containsString(intentNames, parsed.Intent) {
		return nil
	}
	complexity := parsed.Complexity
	if complexity != "simple" && complexity != "complex" {
		complexity = "simple"
	}
	if hasImage {
		complexity = "complex"
	}
	return &Intent{
		Name:       parsed.Intent,
		Complexity: complexity,
		Confidence: parsed.Confidence,
		Reason:     strings.TrimSpace(parsed.Reason),
	}
}

// HeuristicIntent 按关键词兜底判断意图
func HeuristicIntent(text string, hasImage bool) *Intent {
	slots := ExtractSlots(text)
	name := "log_expense"
	switch slots.Direction {
	case "income":
		name = "log_income"
	case "transfer":
		name = "transfer"
	case "account":
		name = "create_account"
	}
	lower := text
	switch {
	case strings.ContainsAny(lower, "多少") && (strings.Contains(lower, "花") || strings.Contains(lower, "支出")):
		name = "query_spending"
	case strings.Contains(lower, "流水") || strings.Contains(lower, "查账") || strings.Contains(lower, "记录"):
		name = "list_transactions"
	case strings.Contains(lower, "还有") || strings.Contains(lower, "过期") || strings.Contains(lower, "库存") || strings.Contains(lower, "放哪"):
		name = "inventory"
	case strings.Contains(lower, "余额"):
		name = "query_account"
	}
	complexity := "simple"
	if hasImage || len([]rune(text)) > 60 {
		complexity = "complex"
	}
	return &Intent{Name: name, Complexity: complexity, Confidence: 0.5, Reason: "关键词规则"}
}

// Alignment L2 实体对齐结果
type Alignment struct {
	Account  string
	Category string
	Tags     []string
	Items    []string
	Source   string
}

// Vocabulary 当前用户的候选词表
type Vocabulary struct {
	Accounts   []string `json:"accounts"`
	Categories []string `json:"categories"`
	Tags       []string `json:"tags"`
	Items      []string `json:"items"`
}

// Empty 词表为空时不必调用模型
func (v Vocabulary) Empty() bool {
	return len(v.Accounts) == 0 && len(v.Categories) == 0 && len(v.Tags) == 0 && len(v.Items) == 0
}

// AlignEntities 用 L2 模型把口语里的实体对齐到现有账户/分类/标签/物品。
//
// entity 模型是 embedding 时走向量相似度；否则让轻量模型输出 JSON。
func AlignEntities(ctx context.Context, cfg Config, text string, vocab Vocabulary) *Alignment {
	if vocab.Empty() || strings.TrimSpace(text) == "" {
		return nil
	}
	if looksLikeEmbedding(cfg.Model) {
		return alignByEmbedding(ctx, cfg, text, vocab)
	}
	return alignByChat(ctx, cfg, text, vocab)
}

func alignByChat(ctx context.Context, cfg Config, text string, vocab Vocabulary) *Alignment {
	payload, err := json.Marshal(vocab)
	if err != nil {
		return nil
	}
	prompt := "用户这句话：" + text + "\n\n候选（JSON）：" + string(payload) + `

从候选里找出这句话提到的账户、分类、标签、物品。要求：
- 只能原样使用候选里的名字，不要创造新名字；
- 没提到或不确定就留空（字符串为空，数组为空）；
- 一句话最多一个账户、一个分类；标签和物品可以有多个。
只输出 JSON：
{"account":"","category":"","tags":[],"items":[]}`

	client := NewClient(cfg)
	callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	reply, err := client.Complete(callCtx, []Message{
		{Role: "system", Content: "你是实体对齐器，只输出 JSON，且只使用给定候选。"},
		{Role: "user", Content: prompt},
	}, nil)
	if err != nil || reply == nil {
		return nil
	}
	raw := stripCodeFence(contentText(reply.Content))
	var parsed struct {
		Account  string   `json:"account"`
		Category string   `json:"category"`
		Tags     []string `json:"tags"`
		Items    []string `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	alignment := &Alignment{
		Account:  pickKnown(parsed.Account, vocab.Accounts),
		Category: pickKnown(parsed.Category, vocab.Categories),
		Source:   "model:" + cfg.Model,
	}
	for _, tag := range parsed.Tags {
		if value := pickKnown(tag, vocab.Tags); value != "" {
			alignment.Tags = append(alignment.Tags, value)
		}
	}
	for _, item := range parsed.Items {
		if value := pickKnown(item, vocab.Items); value != "" {
			alignment.Items = append(alignment.Items, value)
		}
	}
	if alignment.Account == "" && alignment.Category == "" && len(alignment.Tags) == 0 && len(alignment.Items) == 0 {
		return nil
	}
	return alignment
}

// alignByEmbedding 用向量相似度对齐（只对齐账户/分类/标签/物品里最像的一个）
func alignByEmbedding(ctx context.Context, cfg Config, text string, vocab Vocabulary) *Alignment {
	type candidate struct {
		kind  string
		value string
	}
	candidates := make([]candidate, 0, len(vocab.Accounts)+len(vocab.Categories)+len(vocab.Tags)+len(vocab.Items))
	for _, value := range vocab.Accounts {
		candidates = append(candidates, candidate{"account", value})
	}
	for _, value := range vocab.Categories {
		candidates = append(candidates, candidate{"category", value})
	}
	for _, value := range vocab.Tags {
		candidates = append(candidates, candidate{"tag", value})
	}
	for _, value := range vocab.Items {
		candidates = append(candidates, candidate{"item", value})
	}

	inputs := make([]string, 0, len(candidates)+1)
	inputs = append(inputs, text)
	for _, item := range candidates {
		inputs = append(inputs, item.value)
	}
	callCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	vectors, err := Embed(callCtx, cfg, inputs)
	if err != nil || len(vectors) != len(inputs) {
		return nil
	}
	query := vectors[0]
	alignment := &Alignment{Source: "embedding:" + cfg.Model}
	best := map[string]struct {
		value string
		score float64
	}{}
	for i, item := range candidates {
		score := cosine(query, vectors[i+1])
		threshold := 0.68
		if item.kind == "account" || item.kind == "category" {
			threshold = 0.62
		}
		if score < threshold {
			continue
		}
		current, ok := best[item.kind]
		if !ok || score > current.score {
			best[item.kind] = struct {
				value string
				score float64
			}{item.value, score}
		}
	}
	if hit, ok := best["account"]; ok {
		alignment.Account = hit.value
	}
	if hit, ok := best["category"]; ok {
		alignment.Category = hit.value
	}
	if hit, ok := best["tag"]; ok {
		alignment.Tags = append(alignment.Tags, hit.value)
	}
	if hit, ok := best["item"]; ok {
		alignment.Items = append(alignment.Items, hit.value)
	}
	if alignment.Account == "" && alignment.Category == "" && len(alignment.Tags) == 0 && len(alignment.Items) == 0 {
		return nil
	}
	return alignment
}

// pickKnown 只接受候选里的名字（大小写/前后空格容错）
func pickKnown(value string, candidates []string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, candidate := range candidates {
		if candidate == value {
			return candidate
		}
	}
	for _, candidate := range candidates {
		if strings.EqualFold(candidate, value) {
			return candidate
		}
	}
	return ""
}

// ===== L3 槽位抽取（规则，零成本） =====

// Slots 规则抽取的槽位
type Slots struct {
	Amount    float64
	HasAmount bool
	Date      string
	Payment   string
	Direction string // expense / income / transfer / account
}

var (
	amountWithUnit  = regexp.MustCompile(`(\d+(?:\.\d{1,2})?)\s*(?:元|块钱|块|RMB|rmb|¥|￥)`)
	amountAfterVerb = regexp.MustCompile(`(?:花了|用了|付了|支付|消费|收到|收入|进账|转了|转账|还了|充值|报销)\s*(\d+(?:\.\d{1,2})?)`)
	isoDate         = regexp.MustCompile(`(\d{4})[-/](\d{1,2})[-/](\d{1,2})`)
	transferVerb    = regexp.MustCompile(`转(?:账|给|到|\s*\d)`)
	cnDate          = regexp.MustCompile(`(\d{1,2})月(\d{1,2})[日号]`)
)

// ExtractSlots 规则抽取金额、日期、支付方式与方向。
func ExtractSlots(text string) Slots {
	var slots Slots

	if match := amountWithUnit.FindStringSubmatch(text); len(match) > 1 {
		if value, ok := parseFloat(match[1]); ok {
			slots.Amount = value
			slots.HasAmount = true
		}
	}
	if !slots.HasAmount {
		if match := amountAfterVerb.FindStringSubmatch(text); len(match) > 1 {
			if value, ok := parseFloat(match[1]); ok {
				slots.Amount = value
				slots.HasAmount = true
			}
		}
	}

	if match := isoDate.FindStringSubmatch(text); len(match) > 1 {
		slots.Date = fmt.Sprintf("%s-%s-%s", match[1], pad2(match[2]), pad2(match[3]))
	} else if match := cnDate.FindStringSubmatch(text); len(match) > 1 {
		now := time.Now()
		slots.Date = fmt.Sprintf("%d-%s-%s", now.Year(), pad2(match[1]), pad2(match[2]))
	} else {
		switch {
		case strings.Contains(text, "前天"):
			slots.Date = time.Now().AddDate(0, 0, -2).Format("2006-01-02")
		case strings.Contains(text, "昨天"):
			slots.Date = time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		case strings.Contains(text, "今天"):
			slots.Date = time.Now().Format("2006-01-02")
		}
	}

	for _, keyword := range []string{"微信", "支付宝", "信用卡", "花呗", "白条", "现金", "银行卡", "云闪付"} {
		if strings.Contains(text, keyword) {
			slots.Payment = keyword
			break
		}
	}

	switch {
	case containsAny(text, "新建账户", "新开", "开一张", "加一个账户", "添加账户", "新卡", "新办"):
		slots.Direction = "account"
	case containsAny(text, "转账", "转到", "转给", "还款", "还信用卡", "还花呗", "还白条", "提现") ||
		transferVerb.MatchString(text):
		slots.Direction = "transfer"
	case containsAny(text, "收入", "工资", "奖金", "报销", "退款", "收到", "进账", "利息"):
		slots.Direction = "income"
	default:
		slots.Direction = "expense"
	}
	return slots
}

// Summary 给主模型看的槽位摘要
func (s Slots) Summary() string {
	var parts []string
	if s.HasAmount {
		parts = append(parts, fmt.Sprintf("金额=%.2f 元", s.Amount))
	}
	if s.Date != "" {
		parts = append(parts, "日期="+s.Date)
	}
	if s.Payment != "" {
		parts = append(parts, "支付方式="+s.Payment)
	}
	if s.Direction != "" {
		parts = append(parts, "方向="+s.Direction)
	}
	return strings.Join(parts, "；")
}

func parseFloat(raw string) (float64, bool) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func pad2(raw string) string {
	if len(raw) == 1 {
		return "0" + raw
	}
	return raw
}

func containsAny(text string, keywords ...string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}
