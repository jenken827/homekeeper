package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// ===== transfer_money =====

func toolTransferMoney() *Tool {
	return &Tool{
		Name:     "transfer_money",
		Title:    "账户间转账",
		ReadOnly: false,
		Description: "在自己名下的两个账户之间转账（含还信用卡、提现、充值）。用户说「从微信转 500 到招行」" +
			"「还信用卡 2000」「微信提现到银行卡」时调用。\n" +
			"注意：转账**不是支出**，不要用 log_expense；转账不产生分类，也不要传 category。\n" +
			"金额口径：amount 单位元。from_account/to_account 传账户名；拿不准先 list_accounts。\n" +
			"信用卡/白条这类往来账户的还款会由服务端自动核销对应欠款。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"amount":{"type":"number","description":"金额，单位元"},
				"from_account":{"type":"string","description":"转出账户名或 ID"},
				"to_account":{"type":"string","description":"转入账户名或 ID"},
				"occurred_at":{"type":"string","description":"今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）"},
				"group":{"type":"string","description":"转到/转出哪个共享群组里的账户：群组名或 id；同名账户跨范围时必传"},
				"note":{"type":"string","description":"备注，可省略"},
				"tags":{"type":"array","items":{"type":"string"},"description":"标签名列表，可省略"}
			},
			"required":["amount","from_account","to_account"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			amount, ok := call.Number("amount")
			if !ok || amount <= 0 {
				return errorf("amount 必须是正数（单位元）"), nil
			}

			groupSpec := call.StrOr("group", "")
			groupID, groupName, permission, groupErr := groupRef(ctx, userId, groupSpec)
			if groupErr != nil {
				return errorf("%v", groupErr), nil
			}
			scoped := groupSpec != ""
			if groupID > 0 && (permission == nil ||
				*permission != native.GroupPermission_GROUP_PERMISSION_WRITE) {
				return errorf("你在群组「%s」是只读权限，不能在里面转账", groupName), nil
			}
			fromId, fromName, _, err := resolveAccountIn(ctx, userId, call.StrOr("from_account", ""), groupID, scoped)
			if err != nil {
				return errorf("转出账户：%v", err), nil
			}
			toId, toName, _, err := resolveAccountIn(ctx, userId, call.StrOr("to_account", ""), groupID, scoped)
			if err != nil {
				return errorf("转入账户：%v", err), nil
			}
			if fromId == toId {
				return errorf("转出和转入是同一个账户（%s），不能转账", fromName), nil
			}

			date := time.Now()
			if raw := call.StrOr("occurred_at", ""); raw != "" {
				parsed, ok := parseWhen(raw)
				if !ok {
					return errorf("occurred_at 格式不对: %s", raw), nil
				}
				date = parsed
			}

			centsValue := cents(amount)
			req := &native.TransactionCreateReq{
				Amount:            &centsValue,
				Type:              native.TransactionType_TRANSFER.Enum(),
				AssetAccountId:    &fromId,
				TransferAccountId: &toId,
				RecordDate:        strPtr(date.Format("2006-01-02")),
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			if tagIds, tagErr := resolveTags(ctx, userId, call.StringSlice("tags")); tagErr == nil {
				req.TagIds = tagIds
			}

			id, e := services.TransactionCreate(ctx, userId, req)
			if e != nil {
				return errorf("转账失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("已转账 %.2f 元：%s → %s，%s",
				amount, fromName, toName, date.Format("2006-01-02"))
			return jsonResult(map[string]any{
				"ok": true, "transaction_id": id,
				"amount": amount, "from_account": fromName, "to_account": toName,
				"occurred_at": date.Format("2006-01-02"), "human_summary": summary,
			}), nil
		},
	}
}

// ===== list_transactions =====

func toolListTransactions() *Tool {
	return &Tool{
		Name:     "list_transactions",
		Title:    "查询流水明细",
		ReadOnly: true,
		Description: "按时间/类型/账户/分类查具体流水（最多 50 条）。用户问「昨天买了什么」「这个月餐饮几笔」" +
			"「最近记的账」或需要拿到某笔的 id 去修改/删除时调用。\n" +
			"时间缺省为最近 30 天；start_date/end_date 支持 今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）。\n" +
			"只返回摘要列表，不含联系方式等敏感信息。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"start_date":{"type":"string","description":"YYYY-MM-DD，缺省 30 天前"},
				"end_date":{"type":"string","description":"YYYY-MM-DD，缺省今天"},
				"type":{"type":"string","enum":["all","expense","income","transfer"],"description":"缺省 all"},
				"account":{"type":"string","description":"账户名或 ID，可省略"},
				"category":{"type":"string","description":"分类名或 ID，可省略"},
				"keyword":{"type":"string","description":"在备注/分类/账户里搜关键词，可省略"},
				"limit":{"type":"integer","description":"缺省 20，上限 50"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			now := time.Now()
			start := now.AddDate(0, 0, -30)
			end := now
			if raw := call.StrOr("start_date", ""); raw != "" {
				parsed, ok := parseWhen(raw)
				if !ok {
					return errorf("start_date 格式不对: %s", raw), nil
				}
				start = parsed
			}
			if raw := call.StrOr("end_date", ""); raw != "" {
				parsed, ok := parseWhen(raw)
				if !ok {
					return errorf("end_date 格式不对: %s", raw), nil
				}
				end = parsed
			}

			limit := int32(call.IntOr("limit", 20, 50))
			req := &native.TransactionListReq{
				Page:      ptrInt32(1),
				PageSize:  &limit,
				StartDate: strPtr(start.Format("2006-01-02")),
				EndDate:   strPtr(end.AddDate(0, 0, 1).Format("2006-01-02")),
				Scope:     native.DataScope_DATA_SCOPE_ALL.Enum(),
			}
			switch call.StrOr("type", "all") {
			case "expense":
				req.Type = native.TransactionType_EXPENSE.Enum()
			case "income":
				req.Type = native.TransactionType_INCOME.Enum()
			case "transfer":
				req.Type = native.TransactionType_TRANSFER.Enum()
			}
			if spec := call.StrOr("account", ""); spec != "" {
				id, _, _, err := resolveAccount(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.AssetAccountId = &id
			}
			if spec := call.StrOr("category", ""); spec != "" {
				id, _, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &id
			}

			list, total, e := services.TransactionList(ctx, userId, req)
			if e != nil {
				return errorf("查询失败: %v", e.E), nil
			}
			keyword := strings.ToLower(strings.TrimSpace(call.StrOr("keyword", "")))
			rows := make([]map[string]any, 0, len(list))
			var income, expense float64
			for _, item := range list {
				if keyword != "" {
					haystack := strings.ToLower(item.GetNote() + " " + item.GetCategoryName() + " " + item.GetAssetAccountName())
					if !strings.Contains(haystack, keyword) {
						continue
					}
				}
				amount := yuan(item.GetAmount())
				if item.GetType() == native.TransactionType_INCOME {
					income += amount
				} else if item.GetType() == native.TransactionType_EXPENSE {
					expense += amount
				}
				rows = append(rows, map[string]any{
					"id":             item.GetId(),
					"type":           strings.ToLower(item.GetType().String()),
					"amount_yuan":    amount,
					"category":       item.GetCategoryName(),
					"account":        item.GetAssetAccountName(),
					"transfer_to":    item.GetTransferAccountName(),
					"occurred_at":    item.GetRecordDate(),
					"note":           item.GetNote(),
					"excluded_stats": item.GetExcludeFromStats(),
				})
			}
			summary := fmt.Sprintf("%s 至 %s 共 %d 笔（收入 %.2f / 支出 %.2f 元）",
				start.Format("2006-01-02"), end.Format("2006-01-02"), len(rows), income, expense)
			return jsonResult(map[string]any{
				"transactions":  rows,
				"total_matched": total,
				"total_income":  income,
				"total_expense": expense,
				"human_summary": summary,
			}), nil
		},
	}
}

// ===== update_transaction =====

func toolUpdateTransaction() *Tool {
	return &Tool{
		Name:     "update_transaction",
		Title:    "修改一笔流水",
		ReadOnly: false,
		Description: "修改已有流水的金额、分类、账户、日期、备注或收支方向。用户说「刚才那笔改成 45」" +
			"「那笔是招行不是微信」时调用。\n" +
			"必须先拿到 transaction_id（list_transactions 或上次记账返回的 id），不要猜。\n" +
			"转账类型不支持在这里改，需要先 delete_transaction 再 transfer_money。\n" +
			"只传要改的字段，没传的保持不变。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"transaction_id":{"type":"integer","description":"交易 ID"},
				"amount":{"type":"number","description":"新金额，单位元"},
				"category":{"type":"string","description":"新分类名或 ID"},
				"account":{"type":"string","description":"新账户名或 ID"},
				"occurred_at":{"type":"string","description":"新日期：今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）"},
				"note":{"type":"string","description":"新备注"},
				"type":{"type":"string","enum":["expense","income"],"description":"改成支出或收入"},
				"tags":{"type":"array","items":{"type":"string"},"description":"替换成这些标签"}
			},
			"required":["transaction_id"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			idValue, ok := call.Number("transaction_id")
			if !ok || idValue <= 0 {
				return errorf("transaction_id 必须是正整数"), nil
			}
			id := uint32(idValue)
			existing, e := services.TransactionGet(ctx, userId, &native.TransactionGetReq{Id: &id})
			if e != nil {
				return errorf("找不到这笔流水: %v", e.E), nil
			}
			if existing.GetType() == native.TransactionType_TRANSFER {
				return errorf("转账不支持直接修改，请先 delete_transaction 再重新 transfer_money"), nil
			}

			req := &native.TransactionUpdateReq{Id: &id}
			changed := make([]string, 0, 6)
			if amount, ok := call.Number("amount"); ok {
				if amount <= 0 {
					return errorf("amount 必须是正数"), nil
				}
				value := cents(amount)
				req.Amount = &value
				changed = append(changed, "金额")
			}
			if spec := call.StrOr("category", ""); spec != "" {
				categoryId, _, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &categoryId
				changed = append(changed, "分类")
			}
			if spec := call.StrOr("account", ""); spec != "" {
				accountId, _, _, err := resolveAccount(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.AssetAccountId = &accountId
				changed = append(changed, "账户")
			}
			if raw := call.StrOr("occurred_at", ""); raw != "" {
				date, ok := parseWhen(raw)
				if !ok {
					return errorf("occurred_at 格式不对: %s", raw), nil
				}
				req.RecordDate = strPtr(date.Format("2006-01-02"))
				changed = append(changed, "日期")
			}
			if _, ok := call.Args["note"]; ok {
				note := call.StrOr("note", "")
				req.Note = &note
				changed = append(changed, "备注")
			}
			switch call.StrOr("type", "") {
			case "expense":
				req.Type = native.TransactionType_EXPENSE.Enum()
				changed = append(changed, "类型")
			case "income":
				req.Type = native.TransactionType_INCOME.Enum()
				changed = append(changed, "类型")
			}
			if tags := call.StringSlice("tags"); tags != nil {
				tagIds, tagErr := resolveTags(ctx, userId, tags)
				if tagErr != nil {
					return errorf("%v", tagErr), nil
				}
				req.TagIds = tagIds
				changed = append(changed, "标签")
			}
			if len(changed) == 0 {
				return errorf("没有要修改的字段"), nil
			}
			if e := services.TransactionUpdate(ctx, userId, req); e != nil {
				return errorf("修改失败: %v", e.E), nil
			}

			summary := fmt.Sprintf("已修改流水 #%d（%s）", id, strings.Join(changed, "、"))
			return jsonResult(map[string]any{
				"ok": true, "transaction_id": id, "human_summary": summary,
			}), nil
		},
	}
}

// ===== delete_transaction =====

func toolDeleteTransaction() *Tool {
	return &Tool{
		Name:        "delete_transaction",
		Title:       "删除一笔流水",
		ReadOnly:    false,
		Destructive: true,
		Description: "删除一笔已有流水（硬删除，不可恢复）。**只有用户明确说要删某笔时才能调用**；" +
			"必须先拿到确切的 transaction_id，并在回复里复述被删的金额、分类、日期让用户确认。\n" +
			"如果用户只说「删掉昨天那笔」但有多笔候选，先用 list_transactions 列出来让用户选，不要猜。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"transaction_id":{"type":"integer","description":"要删除的交易 ID"}
			},
			"required":["transaction_id"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			idValue, ok := call.Number("transaction_id")
			if !ok || idValue <= 0 {
				return errorf("transaction_id 必须是正整数"), nil
			}
			id := uint32(idValue)
			existing, e := services.TransactionGet(ctx, userId, &native.TransactionGetReq{Id: &id})
			if e != nil {
				return errorf("找不到这笔流水: %v", e.E), nil
			}
			if e := services.TransactionDelete(ctx, userId, &native.TransactionDeleteReq{Id: &id}); e != nil {
				return errorf("删除失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("已删除流水 #%d：%.2f 元（%s，%s）",
				id, yuan(existing.GetAmount()), existing.GetCategoryName(), existing.GetRecordDate())
			return jsonResult(map[string]any{
				"ok": true, "transaction_id": id, "human_summary": summary,
			}), nil
		},
	}
}
