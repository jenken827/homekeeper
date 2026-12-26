package mcp

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// coreTools 全部工具（顺序即声明顺序）
func coreTools() []*Tool {
	return []*Tool{
		toolListGroups(),
		toolListAccounts(),
		toolCreateAccount(),
		toolUpdateAccount(),
		toolQuerySpending(),
		toolLogExpense(),
		toolTransferMoney(),
		toolListTransactions(),
		toolUpdateTransaction(),
		toolDeleteTransaction(),
		toolListCategories(),
		toolCreateCategory(),
		toolUpdateCategory(),
		toolDeleteCategory(),
		toolListTags(),
		toolCreateTag(),
		toolDeleteTag(),
		toolListRecurringTasks(),
		toolCreateRecurringTask(),
		toolDeleteRecurringTask(),
		toolDealSummary(),
		toolListDeals(),
		toolCreateDeal(),
		toolSettleDeal(),
		toolLogPurchase(),
		toolListReceipts(),
		toolConfirmReceipt(),
		toolDeleteReceipt(),
		toolInventorySearch(),
		toolInventoryDetail(),
		toolCheckBeforeBuy(),
		toolLogAdjust(),
		toolSetLotState(),
		toolLogConsume(),
		toolExpiringSoon(),
		toolSetExpiry(),
		toolMoveItem(),
		toolAttachImage(),
		toolNoteSearch(),
		toolNoteCreate(),
	}
}

// ===== 公共辅助 =====

// yuan 分 → 元（保留两位小数）
func yuan(cents int64) float64 {
	return math.Round(float64(cents)) / 100
}

// cents 元 → 分
func cents(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

// parseWhen 解析用户在自然语言里说的时间；只认少量固定词与常见日期写法，其余交给 ParseFlexibleDate。
//
// 不带年份的写法（`12.08` / `12-8` / `12/8` / `12月8日`）按「最近一次」解释：默认当年，
// 今年那天还没到就用去年。年份**必须**在这里定，不能让模型自己补——模型会拿训练数据的
// 年份凑（2024/2025），写进库就成了错账。
func parseWhen(raw string) (time.Time, bool) {
	return parseWhenWith(raw, false)
}

// parseWhenAhead 解析「以后某天」（到期日、约定结清日）：不带年份时默认当年，
// 今年那天已经过了就用明年。
func parseWhenAhead(raw string) (time.Time, bool) {
	return parseWhenWith(raw, true)
}

func parseWhenWith(raw string, ahead bool) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	switch strings.ToLower(raw) {
	case "今天", "today":
		return today, true
	case "昨天", "yesterday":
		return today.AddDate(0, 0, -1), true
	case "前天":
		return today.AddDate(0, 0, -2), true
	}
	for _, layout := range []string{"2006-01-02", "2006/01/02", "2006-01-02T15:04:05", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), true
		}
	}
	return parseMonthDay(raw, today, ahead)
}

var (
	monthDayDotted  = regexp.MustCompile(`^(\d{1,2})[./-](\d{1,2})$`)
	monthDayChinese = regexp.MustCompile(`^(?:(\d{4})年)?(\d{1,2})月(\d{1,2})[日号]?$`)
)

// parseMonthDay 解析月日：`12.08` / `12-8` / `12/8` / `12月8日` / `2026年12月8日`。
func parseMonthDay(raw string, today time.Time, ahead bool) (time.Time, bool) {
	if m := monthDayChinese.FindStringSubmatch(raw); m != nil {
		return buildDate(atoiOrZero(m[1]), atoiOrZero(m[2]), atoiOrZero(m[3]), today, ahead)
	}
	if m := monthDayDotted.FindStringSubmatch(raw); m != nil {
		return buildDate(0, atoiOrZero(m[1]), atoiOrZero(m[2]), today, ahead)
	}
	return time.Time{}, false
}

// buildDate 组装当天 0 点。year=0 表示用户没说年份：按「最近一次」补。
func buildDate(year, month, day int, today time.Time, ahead bool) (time.Time, bool) {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	implicit := year == 0
	if implicit {
		year = today.Year()
	}
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
	if d.Month() != time.Month(month) || d.Day() != day { // 2 月 30 日这类不存在的日期
		return time.Time{}, false
	}
	if !implicit {
		return d, true
	}
	if ahead && d.Before(today.AddDate(0, 0, -1)) { // 到期日：今年这天已经过了 → 明年
		return time.Date(year+1, time.Month(month), day, 0, 0, 0, 0, time.Local), true
	}
	if !ahead && d.After(today.AddDate(0, 0, 1)) { // 记账：今年这天还没到 → 去年那次
		return time.Date(year-1, time.Month(month), day, 0, 0, 0, 0, time.Local), true
	}
	return d, true
}

func atoiOrZero(raw string) int {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

// categories 取该用户的分类（名字匹配用）
func categories(ctx context.Context, userId string) ([]*native.Category, error) {
	list, _, e := services.CategoryList(ctx, userId, &native.CategoryListReq{
		Page: ptrInt32(1), PageSize: ptrInt32(500),
	})
	if e != nil {
		return nil, e.E
	}
	return list, nil
}

// accounts 取该用户可见的资产账户（私有 + 群组共享）
func accounts(ctx context.Context, userId string) ([]*native.AssetAccountView, error) {
	list, _, e := services.AssetAccountList(ctx, userId, &native.AssetAccountListReq{
		Page:     ptrInt32(1),
		PageSize: ptrInt32(200),
		Scope:    native.DataScope_DATA_SCOPE_ALL.Enum(),
	})
	if e != nil {
		return nil, e.E
	}
	return list, nil
}

// resolveCategory 名字（或 ID）→ 分类。匹配不到时返回候选，让模型反问用户。
func resolveCategory(ctx context.Context, userId, spec string) (uint32, string, []string, error) {
	if spec == "" {
		return 0, "", nil, fmt.Errorf("缺少分类：请传 category（如「餐饮」）")
	}
	list, err := categories(ctx, userId)
	if err != nil {
		return 0, "", nil, err
	}
	// 纯数字视为 ID
	if id, ok := parseInt(spec); ok {
		for _, item := range list {
			if item.GetId() == id {
				return id, item.GetName(), nil, nil
			}
		}
	}
	want := strings.TrimSpace(spec)
	for _, item := range list {
		if item.GetName() == want {
			return item.GetId(), item.GetName(), nil, nil
		}
	}
	// 模糊匹配：只有唯一命中才采用，多义必须让用户挑（"交"既是交通也可能是其他）
	var matched []*native.Category
	for _, item := range list {
		if strings.Contains(item.GetName(), want) || strings.Contains(want, item.GetName()) {
			matched = append(matched, item)
		}
	}
	if len(matched) == 1 {
		return matched[0].GetId(), matched[0].GetName(), nil, nil
	}
	if len(matched) > 1 {
		fuzzyNames := make([]string, 0, len(matched))
		for _, item := range matched {
			fuzzyNames = append(fuzzyNames, item.GetName())
		}
		return 0, "", fuzzyNames, fmt.Errorf("分类 %q 匹配到多个：%s，请说完整名字", spec, strings.Join(fuzzyNames, "、"))
	}
	names := make([]string, 0, len(list))
	for _, item := range list {
		names = append(names, item.GetName())
	}
	sort.Strings(names)
	return 0, "", names, fmt.Errorf("找不到分类 %q，现有分类：%s", spec, strings.Join(names, "、"))
}

// resolveAccount 名字（或 ID）→ 资产账户；只给一个账户时可以省略
func resolveAccount(ctx context.Context, userId, spec string) (uint32, string, []string, error) {
	return resolveAccountIn(ctx, userId, spec, 0, false)
}

// resolveAccountIn 同 resolveAccount，但可以限定范围（scoped=true 时只看该群组，groupID=0 表示只看私有）。
//
// 为什么要限定：共享之后「微信」可能私有和群组各有一个，光看名字分不出来，
// 记错范围就是另一本账。
func resolveAccountIn(ctx context.Context, userId, spec string, groupID uint32, scoped bool) (uint32, string, []string, error) {
	list, err := accounts(ctx, userId)
	if err != nil {
		return 0, "", nil, err
	}
	if scoped {
		filtered := make([]*native.AssetAccountView, 0, len(list))
		for _, item := range list {
			if item.GetGroupId() == groupID {
				filtered = append(filtered, item)
			}
		}
		list = filtered
		if len(list) == 0 {
			where := "私有范围"
			if groupID > 0 {
				where = "这个群组"
			}
			return 0, "", nil, fmt.Errorf("%s里还没有资产账户", where)
		}
	}
	if len(list) == 0 {
		return 0, "", nil, fmt.Errorf("还没有资产账户，请先在 App 里创建一个")
	}
	names := make([]string, 0, len(list))
	for _, item := range list {
		names = append(names, item.GetName())
	}
	sort.Strings(names)

	if spec == "" {
		if len(list) == 1 {
			return list[0].GetId(), list[0].GetName(), nil, nil
		}
		return 0, "", names, fmt.Errorf("有多个账户，请指定 account（可选：%s）", strings.Join(names, "、"))
	}
	if id, ok := parseInt(spec); ok {
		for _, item := range list {
			if item.GetId() == id {
				return id, item.GetName(), nil, nil
			}
		}
	}
	want := strings.TrimSpace(spec)
	var sameName []*native.AssetAccountView
	for _, item := range list {
		if item.GetName() == want {
			sameName = append(sameName, item)
		}
	}
	if len(sameName) == 1 {
		return sameName[0].GetId(), sameName[0].GetName(), nil, nil
	}
	if len(sameName) > 1 {
		// 同名跨范围：列出来让模型带 group 重试，别自己挑一个
		names := groupNames(ctx, userId)
		candidates := make([]string, 0, len(sameName))
		for _, item := range sameName {
			candidates = append(candidates, fmt.Sprintf("%s（%s）",
				item.GetName(), scopeWord(item.GetGroupId(), names)))
		}
		return 0, "", nil, fmt.Errorf("有多个叫 %q 的账户：%s，请用 group 指明范围",
			want, strings.Join(candidates, "、"))
	}
	var matched []*native.AssetAccountView
	for _, item := range list {
		if strings.Contains(item.GetName(), want) || strings.Contains(want, item.GetName()) {
			matched = append(matched, item)
		}
	}
	if len(matched) == 1 {
		return matched[0].GetId(), matched[0].GetName(), nil, nil
	}
	if len(matched) > 1 {
		fuzzyNames := make([]string, 0, len(matched))
		for _, item := range matched {
			fuzzyNames = append(fuzzyNames, item.GetName())
		}
		return 0, "", fuzzyNames, fmt.Errorf("账户 %q 匹配到多个：%s，请说完整名字", spec, strings.Join(fuzzyNames, "、"))
	}
	return 0, "", names, fmt.Errorf("找不到账户 %q，现有账户：%s", spec, strings.Join(names, "、"))
}

func parseInt(s string) (uint32, bool) {
	out, err := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
	if err != nil || out == 0 {
		return 0, false
	}
	return uint32(out), true
}

func ptrInt32(v int32) *int32 { return &v }

// ===== list_accounts =====

func toolListAccounts() *Tool {
	return &Tool{
		Name:     "list_accounts",
		Title:    "列出资产账户",
		ReadOnly: true,
		Description: "列出当前用户的资产账户（id、名称、余额、类型）。" +
			"记账前不确定该用哪个账户时先调用它；余额单位是元。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			list, err := accounts(ctx, call.Principal.UserIDString())
			if err != nil {
				return errorf("读取账户失败: %v", err), nil
			}
			usage := recentAccountUsage(ctx, call.Principal.UserIDString())
			names := groupNames(ctx, call.Principal.UserIDString())
			items := make([]map[string]any, 0, len(list))
			total := 0.0
			for _, item := range list {
				total += yuan(item.GetCurrentBalance())
				row := map[string]any{
					"id":           item.GetId(),
					"name":         item.GetName(),
					"balance_yuan": yuan(item.GetCurrentBalance()),
					"account_type": item.GetAccountType().String(),
					"note":         item.GetNote(),
					// 共享账户上的流水自动属于该群组：模型靠这两项判断该记到哪
					"group_id":   item.GetGroupId(),
					"group_name": scopeWord(item.GetGroupId(), names),
					"can_write":  item.GetCanWrite(),
				}
				if item.GetOwnerName() != "" && item.GetGroupId() > 0 {
					row["owner_name"] = item.GetOwnerName()
				}
				if stat, ok := usage[item.GetId()]; ok {
					row["used_last_30d"] = stat.Count
					row["last_used"] = stat.LastUsed
				}
				items = append(items, row)
			}
			return jsonResult(map[string]any{
				"accounts":      items,
				"total_balance": math.Round(total*100) / 100,
				"human_summary": fmt.Sprintf("共 %d 个账户，合计余额 %.2f 元", len(items), total),
			}), nil
		},
	}
}

// ===== query_spending =====

func toolQuerySpending() *Tool {
	return &Tool{
		Name:     "query_spending",
		Title:    "查询收支",
		ReadOnly: true,
		Description: "按时间区间查询收支总额与分组汇总（默认本月）。只返回聚合值，不返回逐笔明细。" +
			"用户问『这个月花了多少』『餐饮花了多少』时用它。" +
			"start_date/end_date 传 YYYY-MM-DD，不传则默认本月 1 号到今天。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"start_date":{"type":"string","description":"YYYY-MM-DD，缺省为本月 1 号"},
				"end_date":{"type":"string","description":"YYYY-MM-DD，缺省为今天"},
				"category":{"type":"string","description":"分类名或 ID，可选"},
				"account":{"type":"string","description":"账户名或 ID，可选"},
				"group_by":{"type":"string","enum":["category","account","none"],"description":"缺省 category"},
				"type":{"type":"string","enum":["expense","income","all"],"description":"缺省 expense"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			now := time.Now()
			start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
			end := now
			if raw := call.StrOr("start_date", ""); raw != "" {
				t, ok := parseWhen(raw)
				if !ok {
					return errorf("start_date 格式不对: %s", raw), nil
				}
				start = t
			}
			if raw := call.StrOr("end_date", ""); raw != "" {
				t, ok := parseWhen(raw)
				if !ok {
					return errorf("end_date 格式不对: %s", raw), nil
				}
				end = t
			}

			req := &native.TransactionListReq{Scope: native.DataScope_DATA_SCOPE_ALL.Enum()}
			req.StartDate = strPtr(start.Format("2006-01-02"))
			// db 层的时间窗是 [start, end)，这里把 end 推到下一天，才能包含"当天"的记录
			req.EndDate = strPtr(end.AddDate(0, 0, 1).Format("2006-01-02"))
			switch call.StrOr("type", "expense") {
			case "expense":
				req.Type = native.TransactionType_EXPENSE.Enum()
			case "income":
				req.Type = native.TransactionType_INCOME.Enum()
			}

			if spec := call.StrOr("category", ""); spec != "" {
				id, _, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &id
			}
			if spec := call.StrOr("account", ""); spec != "" {
				id, _, _, err := resolveAccount(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.AssetAccountId = &id
			}

			// 分页拉取（单页上限 100，最多 5 页）
			var list []*native.TransactionItem
			var total int64
			for page := int32(1); page <= 5; page++ {
				req.Page = &page
				req.PageSize = ptrInt32(100)
				items, count, e := services.TransactionList(ctx, userId, req)
				if e != nil {
					return errorf("查询失败: %v", e.E), nil
				}
				list = append(list, items...)
				total = count
				if int64(len(list)) >= count || len(items) < 100 {
					break
				}
			}

			groupBy := call.StrOr("group_by", "category")
			buckets := map[string]float64{}
			var sum int64
			for _, item := range list {
				if item.GetExcludeFromStats() {
					continue
				}
				sum += item.GetAmount()
				var key string
				switch groupBy {
				case "category":
					key = item.GetCategoryName()
				case "account":
					key = item.GetAssetAccountName()
				}
				if key == "" {
					key = "其他"
				}
				buckets[key] += yuan(item.GetAmount())
			}

			type pair struct {
				name   string
				amount float64
			}
			pairs := make([]pair, 0, len(buckets))
			for name, amount := range buckets {
				pairs = append(pairs, pair{name: name, amount: math.Round(amount*100) / 100})
			}
			sort.Slice(pairs, func(i, j int) bool { return pairs[i].amount > pairs[j].amount })
			if len(pairs) > 10 {
				pairs = pairs[:10]
			}
			groups := make([]map[string]any, 0, len(pairs))
			for _, item := range pairs {
				groups = append(groups, map[string]any{"name": item.name, "amount_yuan": item.amount})
			}

			payload := map[string]any{
				"start_date":        start.Format("2006-01-02"),
				"end_date":          end.Format("2006-01-02"),
				"total_expense":     yuan(sum),
				"transaction_count": len(list),
				"truncated":         int64(len(list)) < total,
				"groups":            groups,
				"human_summary": fmt.Sprintf("%s 至 %s 共支出 %.2f 元，%d 笔",
					start.Format("2006-01-02"), end.Format("2006-01-02"), yuan(sum), len(list)),
			}
			return jsonResult(payload), nil
		},
	}
}

// ===== log_expense =====

func toolLogExpense() *Tool {
	return &Tool{
		Name:     "log_expense",
		Title:    "记一笔账",
		ReadOnly: false,
		Description: "记录一笔支出或收入。用户说『昨天打车 35』『中午吃饭 58 用微信』时调用。\n" +
			"金额口径：amount 单位是**元**（不是分），可以说小数。\n" +
			"分类口径：category 传用户说的分类名（如「餐饮」「交通」）；匹配不到时工具会返回现有分类列表，请让用户挑，不要自己新建。\n" +
			"账户口径：account 传账户名（如「微信」）；只有一个账户时可以省略。\n" +
			"时间口径：occurred_at 支持 今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）；用户说『上周三』请先换算成具体日期；只说『12.08』这种月日就原样传，不要自己补年份。\n" +
			"一次只说一笔；多笔请分多次调用。记账明细不含备注时不要编造。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"amount":{"type":"number","description":"金额，单位元"},
				"type":{"type":"string","enum":["expense","income"],"description":"缺省 expense"},
				"category":{"type":"string","description":"分类名或 ID"},
				"account":{"type":"string","description":"账户名或 ID；能从支付方式判断时务必传"},
				"account_hint":{"type":"string","description":"用户原话里跟账户/支付方式有关的片段，如「用微信」「刷信用卡」"},
				"group":{"type":"string","description":"这笔账记到哪个共享群组：群组名或 id；省略=跟账户保持一致。同名账户跨范围时必须传"},
				"occurred_at":{"type":"string","description":"今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）"},
				"note":{"type":"string","description":"用户原话里的补充说明，可省略"},
				"tags":{"type":"array","items":{"type":"string"},"description":"标签名列表，可省略"}
			},
			"required":["amount","category"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()

			amount, ok := call.Number("amount")
			if !ok || amount <= 0 {
				return errorf("amount 必须是正数（单位元）"), nil
			}
			if amount > 1e8 {
				return errorf("amount 看起来过大（%v），确认单位是元", amount), nil
			}

			categoryId, categoryName, _, err := resolveCategory(ctx, userId, call.StrOr("category", ""))
			if err != nil {
				return errorf("%v", err), nil
			}
			groupID, groupName, permission, groupErr := groupRef(ctx, userId, call.StrOr("group", ""))
			if groupErr != nil {
				return errorf("%v", groupErr), nil
			}
			if groupID > 0 && (permission == nil ||
				*permission != native.GroupPermission_GROUP_PERMISSION_WRITE) {
				return errorf("你在群组「%s」是只读权限，不能往里面记账", groupName), nil
			}
			accountId, accountName, accountGuess, _, err := resolveAccountSmartIn(
				ctx, userId, call.StrOr("account", ""), call.StrOr("account_hint", ""),
				groupID, call.StrOr("group", "") != "")
			if err != nil {
				return errorf("%v", err), nil
			}

			txType := native.TransactionType_EXPENSE
			if call.StrOr("type", "expense") == "income" {
				txType = native.TransactionType_INCOME
			}

			date := time.Now()
			if raw := call.StrOr("occurred_at", ""); raw != "" {
				parsed, ok := parseWhen(raw)
				if !ok {
					return errorf("occurred_at 格式不对: %s（支持 今天/昨天/前天/MM-DD/YYYY-MM-DD）", raw), nil
				}
				date = parsed
			}

			centsValue := cents(amount)
			req := &native.TransactionCreateReq{
				Amount:         &centsValue,
				Type:           txType.Enum(),
				CategoryId:     &categoryId,
				AssetAccountId: &accountId,
				RecordDate:     strPtr(date.Format("2006-01-02")),
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			if tagIds, tagErr := resolveTags(ctx, userId, call.StringSlice("tags")); tagErr == nil {
				req.TagIds = tagIds
			}

			id, e := services.TransactionCreate(ctx, userId, req)
			if e != nil {
				return errorf("记账失败: %v", e.E), nil
			}

			kind := "支出"
			if txType == native.TransactionType_INCOME {
				kind = "收入"
			}
			summary := fmt.Sprintf("已记一笔%s：%s %.2f 元（%s），%s",
				kind, categoryName, amount, accountName, date.Format("2006-01-02"))
			if accountGuess {
				summary += "；账户是按最近使用自动选的，不对请说换一个"
			}
			payload := map[string]any{
				"ok":             true,
				"transaction_id": id,
				"amount":         amount,
				"type":           strings.ToLower(txType.String()),
				"category":       categoryName,
				"account":        accountName,
				"occurred_at":    date.Format("2006-01-02"),
				"human_summary":  summary,
			}
			if accountGuess {
				payload["account_guess"] = true
			}
			return jsonResult(payload), nil
		},
	}
}

func strPtr(s string) *string { return &s }

// ===== log_purchase =====

func toolLogPurchase() *Tool {
	return &Tool{
		Name:     "log_purchase",
		Title:    "记一次采购（单据）",
		ReadOnly: false,
		Description: "记录一次采购/一张小票，可以带多行明细。用户说『超市花了 58，买了挂面鸡蛋西红柿』" +
			"或贴一张小票时调用。\n" +
			"金额口径：amount 是**整单金额，单位元**；items[].unit_price 是单价、items[].amount 是行金额，也都是元。\n" +
			"明细口径：items 里只填用户说到的字段——只报了名字就只传 phrase；报了数量和单价就都传。\n" +
			"  行金额与整单金额都齐时工具会校验合计，不等于会报错（小票折扣/抹零最容易出错），此时请把差额说给用户。\n" +
			"草稿口径：draft 默认 true，只落单据不生成交易；用户明确说『记上』且给了分类和账户时才传 false。\n" +
			"分类/账户口径与 log_expense 相同：匹配不到会返回候选，请让用户挑。\n" +
			"群组口径：用户说「这是家里共用的」并给了群组名时传 group（先 list_groups 确认名字）；没说就记私有。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"amount":{"type":"number","description":"整单金额，单位元；省略时取行金额之和"},
				"category":{"type":"string","description":"整单分类名或 ID（draft=false 时必填）"},
				"account":{"type":"string","description":"账户名或 ID（draft=false 时必填）"},
				"occurred_at":{"type":"string","description":"今天/昨天/前天/MM-DD/YYYY-MM-DD（不带年份的月日原样传，服务端补年份）"},
				"merchant":{"type":"string","description":"商家，如「永辉超市」"},
				"note":{"type":"string","description":"补充说明，可省略"},
				"draft":{"type":"boolean","description":"缺省 true：只落单据，不生成交易"},
				"stock":{"type":"boolean","description":"缺省 false：为 true 时把行项目入库存（买了实物才开）"},
				"group":{"type":"string","description":"入库到哪个共享群组：群组名或 id；省略=私有。用户说「记到家里/记到 XX 群组」时传"},
				"items":{"type":"array","description":"行项目，可为空数组","items":{
					"type":"object",
					"properties":{
						"phrase":{"type":"string","description":"用户原话里的物品名"},
						"qty":{"type":"number"},
						"unit":{"type":"string"},
						"unit_price":{"type":"number","description":"单价，单位元"},
						"amount":{"type":"number","description":"行金额，单位元；省略时按 qty×unit_price"},
						"expires_at":{"type":"string","description":"该行到期日 YYYY-MM-DD，仅在 stock=true 时生效"},
						"location":{"type":"string","description":"该行存放位置，如 厨房/橱柜；用用户当前语言，仅在 stock=true 时生效"}
					},
					"required":["phrase"]
				}}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()

			draft := call.BoolOr("draft", true)

			req := &native.ReceiptCreateReq{}
			if amount, ok := call.Number("amount"); ok {
				if amount < 0 {
					return errorf("amount 不能为负"), nil
				}
				req.Amount = ptrInt64(cents(amount))
			}
			if raw := call.StrOr("occurred_at", ""); raw != "" {
				date, ok := parseWhen(raw)
				if !ok {
					return errorf("occurred_at 格式不对: %s", raw), nil
				}
				req.OccurredAt = strPtr(date.Format("2006-01-02"))
			}
			if merchant := call.StrOr("merchant", ""); merchant != "" {
				req.Merchant = &merchant
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			req.Draft = &draft
			req.Source = strPtr("voice")

			// 分类/账户：草稿可以只给人能看懂的文本，但我们要转成 ID 才能落库
			categoryName, accountName := "", ""
			if spec := call.StrOr("category", ""); spec != "" {
				id, name, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &id
				categoryName = name
			}
			if spec := call.StrOr("account", ""); spec != "" {
				id, name, _, err := resolveAccount(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.AssetAccountId = &id
				accountName = name
			}

			rawItems, _ := call.Args["items"].([]any)
			for _, raw := range rawItems {
				entry, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				phrase, _ := entry["phrase"].(string)
				if strings.TrimSpace(phrase) == "" {
					return errorf("items 里每一项都要有 phrase"), nil
				}
				item := &native.LineItemInput{Phrase: &phrase}
				if qty, ok := entry["qty"].(float64); ok {
					item.Qty = &qty
				}
				if unit, ok := entry["unit"].(string); ok && unit != "" {
					item.Unit = &unit
				}
				if price, ok := entry["unit_price"].(float64); ok {
					item.UnitPrice = ptrInt64(cents(price))
				}
				if amount, ok := entry["amount"].(float64); ok {
					item.Amount = ptrInt64(cents(amount))
				}
				req.Items = append(req.Items, item)
			}

			receiptId, e := services.ReceiptCreate(ctx, userId, req)
			if e != nil {
				// 单据可能已落库（交易失败），把 id 一并告诉调用方，便于重试或撤销
				if receiptId > 0 {
					return jsonResult(map[string]any{
						"ok":            false,
						"receipt_id":    receiptId,
						"error":         e.E.Error(),
						"human_summary": fmt.Sprintf("单据 #%d 已建，但生成交易失败：%v", receiptId, e.E),
					}), nil
				}
				return errorf("记录失败: %v", e.E), nil
			}

			total := float64(req.GetAmount()) / 100
			state := "草稿，待确认"
			if !draft {
				state = "已入账"
			}
			summary := fmt.Sprintf("已记单据 #%d：%.2f 元，%d 项（%s）", receiptId, total, len(req.Items), state)
			payload := map[string]any{
				"ok":            true,
				"receipt_id":    receiptId,
				"amount":        total,
				"item_count":    len(req.Items),
				"draft":         draft,
				"human_summary": summary,
			}

			// 入库是独立开关：买了实物才开（打车、服务类不进库存）
			if call.BoolOr("stock", false) {
				groupID, groupName, perm, groupErr := groupRef(ctx, userId, call.StrOr("group", ""))
				if groupErr != nil {
					payload["stock_error"] = groupErr.Error()
					payload["human_summary"] = summary + "；入库失败：" + groupErr.Error()
					return jsonResult(payload), nil
				}
				if groupID > 0 && (perm == nil || *perm != native.GroupPermission_GROUP_PERMISSION_WRITE) {
					payload["stock_error"] = "你在该群组是只读权限，不能往里面加物品"
					payload["human_summary"] = summary + "；入库失败：该群组只读"
					return jsonResult(payload), nil
				}
				added, stockErr := services.InventoryStockFromReceiptInGroup(ctx, userId, receiptId, groupID)
				if groupErr == nil && groupID > 0 && added > 0 {
					payload["group_id"] = groupID
					payload["group_name"] = groupName
				}
				if stockErr != nil {
					payload["stock_error"] = stockErr.E.Error()
				} else {
					payload["stock_added"] = added
					if added > 0 {
						summary += fmt.Sprintf("，已入库 %d 项", added)
					}
				}
				payload["human_summary"] = summary

				// 行项目上的到期日/位置：入库后再补，避免把这两个字段塞进 receipt 的模型
				for _, raw := range rawItems {
					entry, ok := raw.(map[string]any)
					if !ok {
						continue
					}
					phrase, _ := entry["phrase"].(string)
					if phrase == "" {
						continue
					}
					if expires, ok := entry["expires_at"].(string); ok && expires != "" {
						if _, expErr := services.InventorySetExpiry(ctx, userId, phrase, expires, 0); expErr != nil {
							payload["expiry_error"] = expErr.E.Error()
						}
					}
					if location, ok := entry["location"].(string); ok && location != "" {
						if _, moveErr := services.InventoryMove(ctx, userId, phrase, location, 0); moveErr != nil {
							payload["location_error"] = moveErr.E.Error()
						}
					}
				}
			}
			if categoryName != "" {
				payload["category"] = categoryName
			}
			if accountName != "" {
				payload["account"] = accountName
			}
			return jsonResult(payload), nil
		},
	}
}

func ptrInt64(v int64) *int64 { return &v }

// ===== list_receipts / confirm_receipt =====

func toolListReceipts() *Tool {
	return &Tool{
		Name:     "list_receipts",
		Title:    "列出单据",
		ReadOnly: true,
		Description: "列出采购单据，默认只看**待确认**的草稿。用户问『我刚才记的那单呢』『还有哪些没确认』时调用。" +
			"只返回摘要（金额、日期、商家、项数），不含逐行明细。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"draft_only":{"type":"boolean","description":"缺省 true：只看待确认"},
				"limit":{"type":"integer","description":"缺省 10，上限 50"},
				"start_date":{"type":"string","description":"YYYY-MM-DD，可选"},
				"end_date":{"type":"string","description":"YYYY-MM-DD，可选"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			req := &native.ReceiptListReq{
				Page:      ptrInt32(1),
				PageSize:  ptrInt32(int32(call.IntOr("limit", 10, 50))),
				DraftOnly: ptrBool(call.BoolOr("draft_only", true)),
			}
			if raw := call.StrOr("start_date", ""); raw != "" {
				if d, ok := parseWhen(raw); ok {
					req.StartDate = strPtr(d.Format("2006-01-02"))
				}
			}
			if raw := call.StrOr("end_date", ""); raw != "" {
				if d, ok := parseWhen(raw); ok {
					req.EndDate = strPtr(d.Format("2006-01-02"))
				}
			}

			list, total, e := services.ReceiptList(ctx, userId, req)
			if e != nil {
				return errorf("查询失败: %v", e.E), nil
			}

			rows := make([]map[string]any, 0, len(list))
			for _, item := range list {
				row := map[string]any{
					"id":             item.GetId(),
					"amount_yuan":    yuan(item.GetAmount()),
					"occurred_at":    item.GetOccurredAt(),
					"item_count":     item.GetItemCount(),
					"draft":          item.GetDraft(),
					"transaction_id": item.GetTransactionId(),
				}
				if item.GetMerchant() != "" {
					row["merchant"] = item.GetMerchant()
				}
				if item.GetCategoryName() != "" {
					row["category"] = item.GetCategoryName()
				}
				rows = append(rows, row)
			}

			summary := fmt.Sprintf("待确认单据 %d 张", total)
			if !req.GetDraftOnly() {
				summary = fmt.Sprintf("单据 %d 张（返回 %d 张）", total, len(rows))
			}
			if len(rows) == 0 {
				summary = "没有待确认的单据"
			}
			return jsonResult(map[string]any{
				"receipts":      rows,
				"total":         total,
				"human_summary": summary,
			}), nil
		},
	}
}

func toolConfirmReceipt() *Tool {
	return &Tool{
		Name:     "confirm_receipt",
		Title:    "确认单据入账",
		ReadOnly: false,
		Description: "把一张草稿单据确认成一笔交易。用户说『刚才那单确认了』『第 3 单记上』时调用。\n" +
			"id 是单据编号（先用 list_receipts 查）。\n" +
			"草稿常常没有分类/账户：确认时用 category / account 补上；单据上已有的可以不传。\n" +
			"已确认过的单据重复调用不会产生第二笔交易（幂等）。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"id":{"type":"integer","description":"单据 id"},
				"category":{"type":"string","description":"分类名或 ID（草稿没分类时必填）"},
				"account":{"type":"string","description":"账户名或 ID（草稿没账户时必填）"},
				"occurred_at":{"type":"string","description":"覆盖日期，可省略"}
			},
			"required":["id"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			id := call.IntOr("id", 0, 0)
			if id == 0 {
				return errorf("id 必填"), nil
			}

			req := &native.ReceiptConfirmReq{Id: ptrUint32(uint32(id))}
			categoryName, accountName := "", ""
			if spec := call.StrOr("category", ""); spec != "" {
				cid, name, _, err := resolveCategory(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.CategoryId = &cid
				categoryName = name
			}
			if spec := call.StrOr("account", ""); spec != "" {
				aid, name, _, err := resolveAccount(ctx, userId, spec)
				if err != nil {
					return errorf("%v", err), nil
				}
				req.AssetAccountId = &aid
				accountName = name
			}
			if raw := call.StrOr("occurred_at", ""); raw != "" {
				if d, ok := parseWhen(raw); ok {
					req.OccurredAt = strPtr(d.Format("2006-01-02"))
				}
			}

			data, e := services.ReceiptConfirm(ctx, userId, req)
			if e != nil {
				return errorf("确认失败: %v", e.E), nil
			}

			summary := fmt.Sprintf("单据 #%d 已入账（交易 #%d）", data.GetReceiptId(), data.GetTransactionId())
			if categoryName != "" {
				summary += "，分类：" + categoryName
			}
			if accountName != "" {
				summary += "，账户：" + accountName
			}
			return jsonResult(map[string]any{
				"ok":             true,
				"receipt_id":     data.GetReceiptId(),
				"transaction_id": data.GetTransactionId(),
				"human_summary":  summary,
			}), nil
		},
	}
}

func ptrUint32(v uint32) *uint32 { return &v }
func ptrBool(v bool) *bool       { return &v }

// ===== inventory_search / log_consume / expiring_soon =====

func toolInventorySearch() *Tool {
	return &Tool{
		Name:     "inventory_search",
		Title:    "查库存",
		ReadOnly: true,
		Description: "查询家里还有没有某样东西、还剩多少、放在哪、什么时候到期。" +
			"用户问『家里还有牛奶吗』『冰箱里有什么』『上次买的挂面呢』时调用。\n" +
			"keyword 传用户说的名字（可以为空，表示列全部）；category 传分类前缀（如 food、clothing）。\n" +
			"只返回有库存的物品（only_available 默认 true）。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"keyword":{"type":"string","description":"物品名关键词，可省略"},
				"category":{"type":"string","description":"分类前缀，如 food / clothing，可省略"},
				"location":{"type":"string","description":"位置前缀，如 厨房/冰箱；用用户当前语言，可省略"},
				"only_available":{"type":"boolean","description":"缺省 true：只看还有货的"},
				"limit":{"type":"integer","description":"缺省 20，上限 100"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			rows, e := services.InventorySearchAt(ctx, userId,
				call.StrOr("keyword", ""), call.StrOr("category", ""),
				call.StrOr("location", ""), call.BoolOr("only_available", true))
			if e != nil {
				return errorf("查询失败: %v", e.E), nil
			}
			limit := call.IntOr("limit", 20, 100)
			truncated := len(rows) > limit
			if truncated {
				rows = rows[:limit]
			}

			items := make([]map[string]any, 0, len(rows))
			names := groupNames(ctx, userId)
			for _, row := range rows {
				item := map[string]any{
					"item_id":    row.ItemId,
					"name":       row.Name,
					"qty":        row.Qty,
					"unit":       row.BaseUnit,
					"expires_in": row.ExpiresInDays,
					"group_id":   row.GroupId,
					"group_name": scopeWord(row.GroupId, names),
				}
				if row.Location != "" {
					item["location"] = row.Location
				}
				if row.CategoryPath != "" {
					item["category"] = row.CategoryPath
				}
				if row.SoonestExpiry != "" {
					item["expires_at"] = row.SoonestExpiry
				}
				items = append(items, item)
			}

			summary := fmt.Sprintf("库存 %d 项", len(items))
			if len(items) == 0 {
				summary = "没有查到库存"
			}
			payload := map[string]any{
				"items":         items,
				"truncated":     truncated,
				"human_summary": summary,
			}
			// 把已知位置/分类带回去：模型照着填就不会把同一个柜子写成两种叫法
			if locs, cats, vocabErr := services.InventoryVocabulary(ctx, userId, &native.InventoryVocabularyReq{Scope: native.DataScope_DATA_SCOPE_ALL.Enum()}); vocabErr == nil {
				payload["known_locations"] = locs
				payload["known_categories"] = cats
			}
			return jsonResult(payload), nil
		},
	}
}

func toolLogConsume() *Tool {
	return &Tool{
		Name:     "log_consume",
		Title:    "消耗库存",
		ReadOnly: false,
		Description: "记录东西用掉了/吃完了。用户说『馒头没了』『用了两个鸡蛋』时调用。\n" +
			"用户说『没了/吃完了/用光了』时传 all=true，不要自己估数量。\n" +
			"只说数量时传 qty（按物品的计量单位，如 个、瓶）。\n" +
			"工具会按先进先出扣批次，返回实际消耗量和剩余量。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"物品名"},
				"qty":{"type":"number","description":"消耗数量；all=true 时忽略"},
				"all":{"type":"boolean","description":"true = 该物品全部清空"}
			},
			"required":["name"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := call.StrOr("name", "")
			if name == "" {
				return errorf("name 必填"), nil
			}
			all := call.BoolOr("all", false)
			qty, _ := call.Number("qty")
			if !all && qty <= 0 {
				return errorf("要么传 qty，要么传 all=true"), nil
			}

			result, e := services.InventoryConsume(ctx, userId, name, qty, all)
			if e != nil {
				return errorf("%v", e.E), nil
			}
			if result.Consumed == 0 {
				return jsonResult(map[string]any{
					"ok":            false,
					"human_summary": fmt.Sprintf("「%s」没有可消耗的库存", result.ItemName),
				}), nil
			}

			summary := fmt.Sprintf("已消耗 %s %.2f %s，剩余 %.2f %s",
				result.ItemName, result.Consumed, result.Unit, result.Remaining, result.Unit)
			payload := map[string]any{
				"ok":            true,
				"item_id":       result.ItemId,
				"name":          result.ItemName,
				"consumed":      result.Consumed,
				"remaining":     result.Remaining,
				"unit":          result.Unit,
				"human_summary": summary,
			}
			if result.Remaining == 0 {
				payload["now_zero"] = true
			}
			return jsonResult(payload), nil
		},
	}
}

func toolExpiringSoon() *Tool {
	return &Tool{
		Name:     "expiring_soon",
		Title:    "临期物品",
		ReadOnly: true,
		Description: "列出 N 天内到期的东西。用户问『有什么快过期了』时调用；" +
			"days 缺省 7。只返回汇总，不返回逐笔流水。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"days":{"type":"integer","description":"缺省 7，上限 90"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			days := call.IntOr("days", 7, 90)
			rows, e := services.InventoryExpiring(ctx, userId, days)
			if e != nil {
				return errorf("查询失败: %v", e.E), nil
			}
			items := make([]map[string]any, 0, len(rows))
			names := groupNames(ctx, userId)
			for _, row := range rows {
				items = append(items, map[string]any{
					"item_id":    row.ItemId,
					"name":       row.Name,
					"qty":        row.Qty,
					"unit":       row.BaseUnit,
					"expires_at": row.SoonestExpiry,
					"expires_in": row.ExpiresInDays,
					"location":   row.Location,
					"group_id":   row.GroupId,
					"group_name": scopeWord(row.GroupId, names),
				})
			}
			summary := fmt.Sprintf("%d 天内到期 %d 项", days, len(items))
			if len(items) == 0 {
				summary = fmt.Sprintf("%d 天内没有到期的东西", days)
			}
			return jsonResult(map[string]any{
				"items":         items,
				"human_summary": summary,
			}), nil
		},
	}
}

func toolSetExpiry() *Tool {
	return &Tool{
		Name:     "set_expiry",
		Title:    "设置到期日",
		ReadOnly: false,
		Description: "给某样东西设到期日。用户说『这袋米能放半年』『牛奶下周三过期』时调用——" +
			"expires_at 支持 MM-DD 或 YYYY-MM-DD；用户只说「12 月 8 日」就传 12-08，年份由服务端补。\n" +
			"不传 lot_id 时作用于最新买入的那批；同名有多批且用户指的不是最新的，才需要先查批次。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"物品名"},
				"expires_at":{"type":"string","description":"MM-DD 或 YYYY-MM-DD"},
				"lot_id":{"type":"integer","description":"指定批次，可省略"}
			},
			"required":["name","expires_at"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := call.StrOr("name", "")
			raw := call.StrOr("expires_at", "")
			if name == "" || raw == "" {
				return errorf("name 与 expires_at 都必填"), nil
			}
			date, ok := parseWhenAhead(raw)
			if !ok {
				return errorf("expires_at 格式不对: %s（要 YYYY-MM-DD 或 MM-DD）", raw), nil
			}
			expires := date.Format("2006-01-02")

			result, e := services.InventorySetExpiry(ctx, userId, name, expires, uint32(call.IntOr("lot_id", 0, 0)))
			if e != nil {
				return errorf("%v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok":            true,
				"item_id":       result.ItemId,
				"lot_id":        result.LotId,
				"expires_at":    result.ExpiresAt,
				"human_summary": fmt.Sprintf("已设置 %s 的到期日：%s", result.ItemName, result.ExpiresAt),
			}), nil
		},
	}
}

func toolMoveItem() *Tool {
	return &Tool{
		Name:     "move_item",
		Title:    "换位置",
		ReadOnly: false,
		Description: "记录东西放在哪 / 挪到别处。用户说『牛奶放冰箱了』『挂面收到吊柜 B』时调用。\n" +
			"location 用用户当前使用的语言，如「厨房/冰箱」「玄关/左鞋柜/第 2 层」。\n" +
			"**优先用 inventory_search 返回的 known_locations 里已有的值**；只有确实是新地方才自己起名，\n" +
			"并按用户的语言用 / 分层。\n" +
			"设置后该物品的默认位置也会一起更新，下次买同样的东西会直接落这里。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"物品名"},
				"location":{"type":"string","description":"位置路径"},
				"lot_id":{"type":"integer","description":"指定批次，可省略"}
			},
			"required":["name","location"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := call.StrOr("name", "")
			location := call.StrOr("location", "")
			if name == "" || location == "" {
				return errorf("name 与 location 都必填"), nil
			}
			result, e := services.InventoryMove(ctx, userId, name, location, uint32(call.IntOr("lot_id", 0, 0)))
			if e != nil {
				return errorf("%v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok":            true,
				"item_id":       result.ItemId,
				"lot_id":        result.LotId,
				"location":      result.Location,
				"human_summary": fmt.Sprintf("已记：%s 放在 %s", result.ItemName, result.Location),
			}), nil
		},
	}
}

// ===== delete_receipt =====

func toolDeleteReceipt() *Tool {
	return &Tool{
		Name:        "delete_receipt",
		Title:       "删除草稿单据",
		ReadOnly:    false,
		Destructive: true,
		Description: "删除一张**未入账**的单据/小票草稿。只有用户明确说「把小票删了」时才调用；" +
			"已入账的单据会拒绝删除（要先删对应流水）。id 用 list_receipts 查。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"id":{"type":"integer","description":"单据 id"}
			},
			"required":["id"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			id := call.IntOr("id", 0, 0)
			if id == 0 {
				return errorf("id 必填"), nil
			}
			data, e := services.ReceiptGet(ctx, userId, &native.ReceiptGetReq{Id: ptrUint32(uint32(id))})
			if e != nil {
				return errorf("找不到单据: %v", e.E), nil
			}
			receipt := data.GetReceipt()
			if receipt.GetTransactionId() > 0 {
				return errorf("单据 #%d 已入账（交易 #%d），请先删除对应流水", id, receipt.GetTransactionId()), nil
			}
			if e := services.ReceiptDelete(ctx, userId, &native.ReceiptDeleteReq{Id: ptrUint32(uint32(id))}); e != nil {
				return errorf("删除单据失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("已删除草稿单据 #%d", id)
			if merchant := receipt.GetMerchant(); merchant != "" {
				summary += "（" + merchant + "）"
			}
			return jsonResult(map[string]any{
				"ok": true, "receipt_id": id, "human_summary": summary,
			}), nil
		},
	}
}
