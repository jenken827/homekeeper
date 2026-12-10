package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// ===== deal_summary =====

func toolDealSummary() *Tool {
	return &Tool{
		Name:     "deal_summary",
		Title:    "往来汇总",
		ReadOnly: true,
		Description: "查应收/应付未结清汇总（别人欠我多少、我欠别人多少、有几笔、几笔逾期）。" +
			"用户问「别人还欠我多少」「信用卡欠多少」时先调用它。",
		Schema: mustSchema(`{"type":"object","properties":{},"additionalProperties":false}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			data, e := services.DealSummary(ctx, call.Principal.UserIDString())
			if e != nil {
				return errorf("查询往来失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("应收 %.2f 元，应付 %.2f 元；未结清 %d 笔（逾期 %d 笔）",
				yuan(data.GetTotalReceivable()), yuan(data.GetTotalPayable()),
				data.GetOpenCount(), data.GetOverdueCount())
			return jsonResult(map[string]any{
				"receivable_yuan": yuan(data.GetTotalReceivable()),
				"payable_yuan":    yuan(data.GetTotalPayable()),
				"open_count":      data.GetOpenCount(),
				"overdue_count":   data.GetOverdueCount(),
				"human_summary":   summary,
			}), nil
		},
	}
}

// ===== list_deals =====

func toolListDeals() *Tool {
	return &Tool{
		Name:     "list_deals",
		Title:    "列出往来事项",
		ReadOnly: true,
		Description: "按账户+方向聚合列出往来事项（信用卡消费、借出借入、垫付）。默认只看未结清。" +
			"用户问「信用卡这月花了哪些」「谁还欠我钱」时调用；要结算时先用它拿到账户与方向。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"direction":{"type":"string","enum":["receivable","payable","all"],"description":"缺省 all"},
				"account":{"type":"string","description":"往来账户名或 ID，可省略"},
				"include_settled":{"type":"boolean","description":"缺省 false：只看未结清"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			req := &native.DealEntryGroupListReq{
				IncludeSettled: ptrBool(call.BoolOr("include_settled", false)),
			}
			switch call.StrOr("direction", "all") {
			case "receivable":
				req.Direction = native.DealDirection_RECEIVABLE.Enum()
			case "payable":
				req.Direction = native.DealDirection_PAYABLE.Enum()
			}
			if spec := call.StrOr("account", ""); spec != "" {
				id, _, _, err := resolveAccount(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.AssetAccountId = &id
			}
			data, e := services.DealEntryGroupList(ctx, userId, req)
			if e != nil {
				return errorf("查询往来失败: %v", e.E), nil
			}
			rows := make([]map[string]any, 0, len(data.GetList()))
			for _, group := range data.GetList() {
				row := map[string]any{
					"account":        group.GetAssetAccountName(),
					"direction":      strings.ToLower(group.GetDirection().String()),
					"kind":           strings.ToLower(group.GetKind().String()),
					"count":          group.GetCount(),
					"open_count":     group.GetOpenCount(),
					"total_yuan":     yuan(group.GetTotalAmount()),
					"remaining_yuan": yuan(group.GetTotalRemaining()),
					"earliest_date":  group.GetEarliestDate(),
					"latest_date":    group.GetLatestDate(),
				}
				if single := group.GetSingle(); single != nil {
					row["entry_id"] = single.GetId()
					row["counterparty"] = single.GetCounterparty()
					row["note"] = single.GetNote()
					row["remaining_yuan"] = yuan(single.GetRemaining())
				}
				rows = append(rows, row)
			}
			return jsonResult(map[string]any{
				"groups": rows,
				"human_summary": fmt.Sprintf("共 %d 组未结清往来（%d 笔）",
					len(rows), data.GetTotal()),
			}), nil
		},
	}
}

// ===== create_deal =====

func toolCreateDeal() *Tool {
	return &Tool{
		Name:     "create_deal",
		Title:    "新建往来事项",
		ReadOnly: false,
		Description: "记录一笔需要前后呼应的账：借出/借入、垫付报销、信用卡/白条消费（先用后付）。" +
			"用户说「借给小王 500」「帮公司垫了 300」「刷信用卡买了个包」时调用。\n" +
			"方向：receivable=别人欠我（借出/垫付），payable=我欠别人（借入/信用卡）。\n" +
			"场景：loan 借贷 / advance 垫付报销 / pay_later 先用后付 / other。\n" +
			"信用卡、白条这类往来账户只能记 payable。会同时生成对应流水，不要再用 log_expense 重复记。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"direction":{"type":"string","enum":["receivable","payable"],"description":"应收/应付"},
				"kind":{"type":"string","enum":["loan","advance","pay_later","other"],"description":"缺省 other"},
				"counterparty":{"type":"string","description":"对方，如「小王」「招商银行」"},
				"amount":{"type":"number","description":"金额，单位元"},
				"account":{"type":"string","description":"发生账户名或 ID（信用卡/白条选往来账户）"},
				"category":{"type":"string","description":"分类名或 ID；先用后付消费建议填"},
				"occurred_at":{"type":"string","description":"今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）"},
				"due_date":{"type":"string","description":"约定结清日期 MM-DD 或 YYYY-MM-DD，可省略"},
				"note":{"type":"string","description":"备注，可省略"}
			},
			"required":["direction","counterparty","amount","account"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			direction := dealDirectionOf(call.StrOr("direction", ""))
			if direction == native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
				return errorf("direction 只能是 receivable / payable"), nil
			}
			counterparty := strings.TrimSpace(call.StrOr("counterparty", ""))
			amount, ok := call.Number("amount")
			if counterparty == "" || !ok || amount <= 0 {
				return errorf("counterparty 和 amount（正数）都要填"), nil
			}
			accountId, accountName, _, err := resolveAccount(ctx, userId, call.StrOr("account", ""))
			if err != nil {
				return errorf("%v", err), nil
			}

			req := &native.DealEntryCreateReq{
				Direction:      direction.Enum(),
				Kind:           dealKindOf(call.StrOr("kind", "other")).Enum(),
				Counterparty:   &counterparty,
				Amount:         ptrInt64(cents(amount)),
				AssetAccountId: &accountId,
				RecordDate:     strPtr(dealDate(call.StrOr("occurred_at", ""))),
			}
			if due := call.StrOr("due_date", ""); due != "" {
				if parsed, ok := parseWhenAhead(due); ok {
					req.DueDate = strPtr(parsed.Format("2006-01-02"))
				}
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			if spec := call.StrOr("category", ""); spec != "" {
				categoryId, _, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &categoryId
			}
			id, e := services.DealEntryCreate(ctx, userId, req)
			if e != nil {
				return errorf("创建往来失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("已记往来 #%d：%s %.2f 元（%s，%s）",
				id, counterparty, amount, directionWord(direction), accountName)
			return jsonResult(map[string]any{
				"ok": true, "entry_id": id, "human_summary": summary,
			}), nil
		},
	}
}

// ===== settle_deal =====

func toolSettleDeal() *Tool {
	return &Tool{
		Name:     "settle_deal",
		Title:    "结算往来",
		ReadOnly: false,
		Description: "还信用卡/白条，或收回应收/归还应付。用户说「还信用卡 2000」「小王还我 500 了」时调用。\n" +
			"account 是**资金账户**（钱从哪出/进哪），deal_account 是**被冲抵的往来账户**（信用卡/白条，或应收发生账户）。\n" +
			"自动按发生日期从早到晚核销该账户未结清事项；amount 超过未结清余额会报错并提示最多可还多少。\n" +
			"fee 是利息/手续费（可选）；category 用于利息交易的分类。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"direction":{"type":"string","enum":["receivable","payable"],"description":"收回应收 / 偿还应付"},
				"amount":{"type":"number","description":"实际资金流动金额，单位元"},
				"fee":{"type":"number","description":"利息/手续费，单位元，可省略"},
				"account":{"type":"string","description":"资金账户名或 ID（付款/收款账户）"},
				"deal_account":{"type":"string","description":"被冲抵的往来账户名或 ID"},
				"occurred_at":{"type":"string","description":"今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）"},
				"category":{"type":"string","description":"利息/手续费的分类，可省略"},
				"note":{"type":"string","description":"备注，可省略"}
			},
			"required":["direction","amount","account","deal_account"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			direction := dealDirectionOf(call.StrOr("direction", ""))
			if direction == native.DealDirection_DEAL_DIRECTION_UNSPECIFIED {
				return errorf("direction 只能是 receivable / payable"), nil
			}
			amount, ok := call.Number("amount")
			if !ok || amount <= 0 {
				return errorf("amount 必须是正数"), nil
			}
			accountId, accountName, _, err := resolveAccount(ctx, userId, call.StrOr("account", ""))
			if err != nil {
				return errorf("资金账户：%v", err), nil
			}
			dealAccountId, dealAccountName, _, err := resolveAccount(ctx, userId, call.StrOr("deal_account", ""))
			if err != nil {
				return errorf("往来账户：%v", err), nil
			}
			if accountId == dealAccountId && direction == native.DealDirection_PAYABLE {
				return errorf("资金账户和被冲抵的往来账户不能是同一个"), nil
			}

			fee := 0.0
			if value, ok := call.Number("fee"); ok && value > 0 {
				fee = value
			}
			req := &native.DealSettlementCreateReq{
				Direction:      direction.Enum(),
				Amount:         ptrInt64(cents(amount)),
				Fee:            ptrInt64(cents(fee)),
				AssetAccountId: &accountId,
				RecordDate:     strPtr(dealDate(call.StrOr("occurred_at", ""))),
				AutoFifo:       ptrBool(true),
				Scope:          &native.DealSettleScope{AssetAccountId: &dealAccountId},
			}
			if direction == native.DealDirection_PAYABLE {
				req.TransferAccountId = &dealAccountId
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			if spec := call.StrOr("category", ""); spec != "" {
				categoryId, _, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &categoryId
			}
			if e := services.DealSettlementCreate(ctx, userId, req); e != nil {
				return errorf("结算失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("已结算 %.2f 元：%s %s（%s）",
				amount, directionWord(direction), dealAccountName, accountName)
			if fee > 0 {
				summary += fmt.Sprintf("，含利息/手续费 %.2f 元", fee)
			}
			return jsonResult(map[string]any{
				"ok": true, "amount": amount, "fee": fee,
				"account": accountName, "deal_account": dealAccountName,
				"human_summary": summary,
			}), nil
		},
	}
}

// dealDirectionOf 方向字符串 → 枚举
func dealDirectionOf(raw string) native.DealDirection {
	switch raw {
	case "receivable", "应收":
		return native.DealDirection_RECEIVABLE
	case "payable", "应付":
		return native.DealDirection_PAYABLE
	default:
		return native.DealDirection_DEAL_DIRECTION_UNSPECIFIED
	}
}

// dealKindOf 场景字符串 → 枚举
func dealKindOf(raw string) native.DealKind {
	switch raw {
	case "loan":
		return native.DealKind_LOAN
	case "advance":
		return native.DealKind_ADVANCE
	case "pay_later":
		return native.DealKind_PAY_LATER
	default:
		return native.DealKind_OTHER
	}
}

func directionWord(direction native.DealDirection) string {
	if direction == native.DealDirection_RECEIVABLE {
		return "应收"
	}
	return "应付"
}

// dealDate 解析日期，缺省今天
func dealDate(raw string) string {
	if raw != "" {
		if parsed, ok := parseWhen(raw); ok {
			return parsed.Format("2006-01-02")
		}
	}
	return time.Now().Format("2006-01-02")
}
