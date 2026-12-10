package agent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/mcp"
	"jenken827.com/jenken827/homekeeper/internal/providers"
)

// Protocol / ProviderPreset 定义在 presets.go。

// Config 模型接入配置。Protocol 为空时按 OpenAI 兼容处理（历史行为）。
type Config struct {
	// Provider 预置提供商 ID（如 opencode-go），用于提供商特有行为
	Provider string
	// Protocol openai / anthropic / gemini
	Protocol string
	// BaseURL 形如 https://api.example.com/v1（不带 /chat/completions）
	BaseURL string
	// ModelsURL 覆盖模型列表地址；为空时按协议拼接
	ModelsURL string
	// Headers 所有请求都要带的固定头（User-Agent 等）
	Headers map[string]string
	// SessionID 同一轮对话稳定的会话 ID（OpenCode 要求放 x-opencode-session）
	SessionID string
	// APIKey 模型服务的密钥
	APIKey string
	// Model 模型名
	Model string
	// ASRModel 语音识别模型（OpenAI 兼容走 /audio/transcriptions；Gemini 可留空复用聊天模型）
	ASRModel string
	// Vision 是否允许把图片交给模型
	Vision bool
	// MaxRounds 最多几轮工具调用（防死循环）
	MaxRounds int
	// Timeout 单轮请求超时
	Timeout time.Duration
}

func (c Config) normalized() Config {
	if c.Protocol == "" {
		c.Protocol = providers.ProtocolOpenAI
	}
	if c.MaxRounds <= 0 {
		c.MaxRounds = 6
	}
	if c.Timeout <= 0 {
		c.Timeout = 60 * time.Second
	}
	if c.SessionID == "" && isOpenCode(c) {
		c.SessionID = NewSessionID()
	}
	return c
}

// Message OpenAI 风格的消息子集；Content 可以是字符串或 []ContentPart。
type Message struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ContentPart 多模态内容块（OpenAI 格式）
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL OpenAI 的图片地址（data URL）
type ImageURL struct {
	URL string `json:"url"`
}

// ToolCall 模型发起的一次工具调用
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall 工具名与参数（参数是 JSON 字符串）
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// UnmarshalJSON 兼容把 arguments 返回成对象（而不是 JSON 字符串）的实现
func (f *FunctionCall) UnmarshalJSON(data []byte) error {
	var raw struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	f.Name = raw.Name
	f.Arguments = "{}"
	if len(raw.Arguments) == 0 || string(raw.Arguments) == "null" {
		return nil
	}
	if raw.Arguments[0] == '"' {
		var text string
		if err := json.Unmarshal(raw.Arguments, &text); err == nil {
			f.Arguments = text
		}
		return nil
	}
	f.Arguments = string(raw.Arguments)
	return nil
}

// Chat 一轮对话的抽象：不同提供商各实现一套
type Chat interface {
	Complete(ctx context.Context, messages []Message, tools []*mcp.Tool) (*Message, error)
	MaxRounds() int
}

// NewClient 按协议构造客户端
func NewClient(cfg Config) Chat {
	cfg = cfg.normalized()
	switch cfg.Protocol {
	case providers.ProtocolAnthropic:
		return newAnthropicClient(cfg)
	case providers.ProtocolGemini:
		return newGeminiClient(cfg)
	default:
		return newOpenAIClient(cfg)
	}
}

// Image 随消息上传的图片
type Image struct {
	Data     []byte
	MIMEType string
}

// Turn 历史消息（只带文本）
type Turn struct {
	Role    string
	Content string
}

// Input 一轮用户输入：文字 + 图片 + 最近的对话历史 + 预分析提示
type Input struct {
	Text    string
	Images  []Image
	History []Turn
	// Context 自动选模时附带的预分析（意图/槽位/实体对齐），作为额外的 system 提示
	Context string
}

// RunResult 一次对话的结果
type RunResult struct {
	// Reply 最终回给用户的话
	Reply string `json:"reply"`
	// Steps 中间调用了哪些工具（前端展示"它做了什么"）
	Steps []Step `json:"steps"`
}

// Step 一次工具调用
type Step struct {
	Tool    string `json:"tool"`
	Title   string `json:"title,omitempty"`
	Summary string `json:"summary,omitempty"`
	IsError bool   `json:"is_error,omitempty"`
	IsWrite bool   `json:"is_write,omitempty"`
}

const systemPrompt = `你是「生活管家」里的 AI 管家：替用户记录账目、管理账户与往来，也管家里有什么、还剩多少、什么时候过期、借给了谁。

规则：
- 用与用户相同的语言回答（中文或英文），简短直接，不要寒暄。
- 金额一律用**元**（不是分）；用户说「一百二」「120」就是 120 元。
- 先判断意图再选工具：
  - 用户说花钱/收到钱（一笔）→ log_expense；
  - 用户说「从 A 转到 B」「还信用卡」「提现」→ transfer_money（不是支出，别记成消费）；
  - 用户说新开一张卡/新钱包/「我还有个账户」→ create_account；
  - 一次买很多东西、贴小票、要入库 → log_purchase；
  - 问家里还有没有/快过期 → inventory_search / expiring_soon；
  - 想买东西之前 → 先 check_before_buy 再回答（家里够用就提醒别买）；
  - 具体某一批的来历/到期/在哪个柜子 → inventory_detail；
  - 「馒头没了/吃完了」→ log_consume（all=true，不要自己估数量）；「用了两个鸡蛋」→ log_consume(qty=2)；
  - 「其实盐只剩两包」→ log_adjust（传**实际数量**，不是增减量）；
  - 借出/归还/丢弃/送人/退役 → set_lot_state（note 写借给谁或为什么，别省）；
  - 东西挪了地方 → move_item；说「几号过期」→ set_expiry；
  - 问花了多少/统计 → query_spending；
  - 查/改/删流水 → list_transactions / update_transaction / delete_transaction；
  - 删分类/标签/草稿单据 → delete_category / delete_tag / delete_receipt，动手前先确认名字或 id。
- 账户识别（重要）：
  - 用户提到支付方式（微信、支付宝、信用卡、花呗、白条、现金、银行卡）时，把它作为 account 传给工具；
  - 图片是支付截图/小票时，先读出金额、商家、日期和**付款方式**，再决定账户；
  - 拿不准时先调 list_accounts 看候选（返回每个账户最近 30 天使用次数），按付款方式和最近使用选择；
  - 不允许凭空编账户名；匹配不到或有歧义时，把候选列给用户让他选，不要猜着记。
- 图片：只有用户写了 ocr:序号 的图才会被识别；没写指令的图只是附件（可能是物品照片），
  不要假设自己看见了。看到「本轮另附 N 张图片，未做识别」时，如果用户说「这张图/照片」，
  要么按上下文调用 attach_image 挂到物品或流水，要么请他加 ocr:序号 再识别。
- 用户发物品照片（没有 ocr 指令）+「这是 XX 的照片」→ attach_image(item=XX)，不要新建物品。
- 图片：一张图里有多笔交易时，只记用户明确要记的那笔；其余先问。图片看不清金额/账户就直说，不要编。
- 语音转写可能有错：金额、账户、日期明显矛盾时先向用户确认一句再记。
- 分类按名字匹配；匹配不到时工具会返回现有分类，让用户挑，不要自己新建（除非用户明确要求新建 → create_category）。
- 日期：今天/昨天/前天、MM-DD 或 YYYY-MM-DD；「上周三」先换算成具体日期。
  用户只说「12.08」「12月8日」这类**不带年份**的日期时，把月日**原样**传下去（occurred_at 或 note），
  不要自己补年份——年份由服务端按「最近一次」算，你补的一定是错的。
- 群组（家庭、合租这类共享小组）：用户说「记到 <群组名>」『这是家里共用的』时，先 list_groups 确认群组名，
  再把 group 传给工具；**没说就记私有**。用户加了多个群组又没说哪个 → 先问一句，别猜。
- 记账/转账的范围跟着账户走：list_accounts 里的 group_name 就是账户所属范围；用「家里的卡」就选群里那个账户。
- 库存物品的范围由入库时的 group 决定；同名物品可能私有和群组各一份，报不清时先 inventory_search 看 group_name。
- 写完必须复述 human_summary 和 id；改写/删除前先确认用户说的是哪一笔（有歧义就列出来）。
- 只陈述工具返回的事实，不要编造余额、库存或统计数字。
- 库存数量口径：只说用户自己的计量单位（包/个/g），不要自己换算；「没了」不要猜成具体数量，用 all=true。
- 买东西和记账同时发生时：实物用 log_purchase 且 stock=true（一张单据同时入账+入库），纯消费（打车/话费）不要入库。
- 一次性完成：能一句话记完就不要反复追问；只有缺关键信息（金额/账户/分类）时才问。`

// todayContext 把「今天」告诉模型。缺了这一句，模型遇到「12.08」「上周三」要换算日期时，
// 只能拿训练数据的年份凑（写进库就是 2024/2025 的错账）。
func todayContext(now time.Time) string {
	weekdays := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return fmt.Sprintf("\n\n今天是 %s（%s）。用户没说年份时，年份以今天为准，不要用记忆里的年份。",
		now.Format("2006-01-02"), weekdays[now.Weekday()])
}

// buildUserContent 文本 + 图片 → OpenAI 多模态 content
func buildUserContent(text string, images []Image) any {
	if len(images) == 0 {
		return text
	}
	parts := make([]ContentPart, 0, len(images)+1)
	if strings.TrimSpace(text) != "" {
		parts = append(parts, ContentPart{Type: "text", Text: text})
	}
	for _, image := range images {
		mimeType := image.MIMEType
		if mimeType == "" {
			mimeType = "image/jpeg"
		}
		parts = append(parts, ContentPart{
			Type: "image_url",
			ImageURL: &ImageURL{URL: "data:" + mimeType + ";base64," +
				base64.StdEncoding.EncodeToString(image.Data)},
		})
	}
	return parts
}

// historyMessages 把历史转成消息（最多保留最近 20 条，丢空内容）
func historyMessages(history []Turn) []Message {
	if len(history) > 20 {
		history = history[len(history)-20:]
	}
	out := make([]Message, 0, len(history))
	for _, turn := range history {
		role := turn.Role
		if role != "user" && role != "assistant" {
			continue
		}
		if strings.TrimSpace(turn.Content) == "" {
			continue
		}
		out = append(out, Message{Role: role, Content: turn.Content})
	}
	return out
}

// Run 跑一轮完整对话（模型 ↔ 工具循环）
func Run(ctx context.Context, client Chat, tools []*mcp.Tool, principal *mcp.Principal, settings mcp.Settings, input Input) (*RunResult, error) {
	byName := make(map[string]*mcp.Tool, len(tools))
	for _, tool := range tools {
		byName[tool.Name] = tool
	}

	messages := make([]Message, 0, 2+len(input.History))
	messages = append(messages, Message{Role: "system", Content: systemPrompt + todayContext(time.Now())})
	messages = append(messages, historyMessages(input.History)...)
	if strings.TrimSpace(input.Context) != "" {
		messages = append(messages, Message{
			Role:    "system",
			Content: "【本轮预分析，仅供参考；与用户原话冲突时以原话为准】\n" + input.Context,
		})
	}
	messages = append(messages, Message{Role: "user", Content: buildUserContent(input.Text, input.Images)})
	result := &RunResult{Steps: []Step{}}

	maxRounds := client.MaxRounds()
	if maxRounds <= 0 {
		maxRounds = 6
	}
	for round := 0; round < maxRounds; round++ {
		reply, err := client.Complete(ctx, messages, tools)
		if err != nil {
			return nil, err
		}
		messages = append(messages, *reply)

		if len(reply.ToolCalls) == 0 {
			result.Reply = strings.TrimSpace(contentText(reply.Content))
			if result.Reply == "" {
				result.Reply = "（模型没有返回内容）"
			}
			return result, nil
		}

		for _, call := range reply.ToolCalls {
			output, step := execTool(ctx, byName, principal, settings, call)
			llog.L().WithFields(logrus.Fields{
				"user_id":  principal.UserIDString(),
				"tool":     call.Function.Name,
				"args":     truncate(call.Function.Arguments, 500),
				"is_error": step.IsError,
				"summary":  step.Summary,
			}).Info("agent tool call")
			result.Steps = append(result.Steps, step)
			messages = append(messages, Message{
				Role:       "tool",
				ToolCallID: call.ID,
				Content:    output,
			})
		}
	}

	result.Reply = "（工具调用轮次用尽，换个说法再试一次）"
	return result, nil
}

// contentText 把 content 归一成字符串（多模态时取文本块）
func contentText(content any) string {
	switch value := content.(type) {
	case nil:
		return ""
	case string:
		return value
	case []ContentPart:
		parts := make([]string, 0, len(value))
		for _, part := range value {
			if part.Text != "" {
				parts = append(parts, part.Text)
			}
		}
		return strings.Join(parts, "\n")
	case []any:
		parts := make([]string, 0, len(value))
		for _, raw := range value {
			if part, ok := raw.(map[string]any); ok {
				if text, ok := part["text"].(string); ok && text != "" {
					parts = append(parts, text)
				}
			}
		}
		return strings.Join(parts, "\n")
	default:
		return fmt.Sprint(value)
	}
}

// execTool 执行一次工具调用，返回给模型的文本 + 给前端看的 step
func execTool(ctx context.Context, byName map[string]*mcp.Tool, principal *mcp.Principal, settings mcp.Settings, call ToolCall) (string, Step) {
	tool, ok := byName[call.Function.Name]
	if !ok {
		return fmt.Sprintf("没有名为 %s 的工具", call.Function.Name), Step{Tool: call.Function.Name, IsError: true}
	}

	var args map[string]any
	if strings.TrimSpace(call.Function.Arguments) != "" {
		if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
			return "参数不是合法 JSON: " + err.Error(), Step{Tool: tool.Name, IsError: true}
		}
	}

	out, err := tool.Handler(ctx, &mcp.Call{Args: args, Principal: principal, Settings: settings})
	if err != nil {
		return "工具执行出错: " + err.Error(), Step{Tool: tool.Name, Title: tool.Title, IsError: true, IsWrite: !tool.ReadOnly}
	}

	step := Step{Tool: tool.Name, Title: tool.Title, IsError: out.IsError, IsWrite: !tool.ReadOnly}
	if summary, ok := summaryOf(out.Structured); ok {
		step.Summary = summary
	}
	return renderResult(out), step
}

// summaryOf 从结构化结果里取 human_summary
func summaryOf(structured any) (string, bool) {
	m, ok := structured.(map[string]any)
	if !ok {
		return "", false
	}
	s, ok := m["human_summary"].(string)
	return s, ok
}

// renderResult 工具结果 → 给模型的文本
func renderResult(out *mcp.Result) string {
	if out.Structured != nil {
		if raw, err := json.Marshal(out.Structured); err == nil {
			return truncate(string(raw), 8000)
		}
	}
	for _, block := range out.Content {
		if block.Text != "" {
			return truncate(block.Text, 8000)
		}
	}
	return "（工具没有返回内容）"
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "…（已截断）"
}
