package mcp

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// ===== 账户自动识别 =====

// accountUsage 账户最近使用情况
type accountUsage struct {
	Count    int
	LastUsed string
}

// recentAccountUsage 统计最近 30 天每个账户被用到的次数（转出/转入都算）
func recentAccountUsage(ctx context.Context, userId string) map[uint32]accountUsage {
	out := map[uint32]accountUsage{}
	start := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	end := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	for page := int32(1); page <= 3; page++ {
		req := &native.TransactionListReq{
			Page:      &page,
			PageSize:  ptrInt32(100),
			StartDate: &start,
			EndDate:   &end,
			Scope:     native.DataScope_DATA_SCOPE_ALL.Enum(),
		}
		list, total, e := services.TransactionList(ctx, userId, req)
		if e != nil {
			return out
		}
		for _, item := range list {
			for _, accountId := range []uint32{item.GetAssetAccountId(), item.GetTransferAccountId()} {
				if accountId == 0 {
					continue
				}
				stat := out[accountId]
				stat.Count++
				if item.GetRecordDate() > stat.LastUsed {
					stat.LastUsed = item.GetRecordDate()
				}
				out[accountId] = stat
			}
		}
		if int64(page*100) >= total || len(list) < 100 {
			break
		}
	}
	return out
}

// resolveAccountSmart 账户识别：
//  1. 明确的 account 优先；
//  2. 其次 account_hint（「用微信」「刷信用卡」这类原话片段，靠包含关系匹配）；
//  3. 都没给时按最近 30 天使用次数猜一个（只有一个账户就直接用）；
//  4. 猜不出来或并列第一时把候选返回给模型，让它反问用户。
func resolveAccountSmart(ctx context.Context, userId, spec, hint string) (uint32, string, bool, []string, error) {
	list, err := accounts(ctx, userId)
	if err != nil {
		return 0, "", false, nil, err
	}
	if len(list) == 0 {
		return 0, "", false, nil, fmt.Errorf("还没有资产账户，请先在 App 里创建一个")
	}

	spec = strings.TrimSpace(spec)
	hint = strings.TrimSpace(hint)
	if spec != "" {
		// 模型明确给了账户：匹配不上就把候选还给它，不要按 hint 或用量悄悄换一个
		id, name, _, matchErr := resolveAccount(ctx, userId, spec)
		if matchErr != nil {
			_, _, candidates, _ := resolveAccount(ctx, userId, spec)
			return 0, "", false, candidates, matchErr
		}
		return id, name, false, nil, nil
	}
	if hint != "" {
		if id, name, _, matchErr := resolveAccount(ctx, userId, hint); matchErr == nil {
			return id, name, false, nil, nil
		}
	}
	if len(list) == 1 {
		return list[0].GetId(), list[0].GetName(), false, nil, nil
	}

	usage := recentAccountUsage(ctx, userId)
	var top *native.AssetAccountView
	topCount, secondCount := 0, 0
	for _, item := range list {
		count := usage[item.GetId()].Count
		if count > topCount {
			secondCount = topCount
			topCount = count
			top = item
		} else if count > secondCount {
			secondCount = count
		}
	}
	if top != nil && topCount > 0 && topCount > secondCount {
		return top.GetId(), top.GetName(), true, nil, nil
	}

	names := make([]string, 0, len(list))
	for _, item := range list {
		names = append(names, item.GetName())
	}
	sort.Strings(names)
	return 0, "", false, names, fmt.Errorf("有多个账户、无法确定是哪一个，请指定 account（可选：%s）", strings.Join(names, "、"))
}

// ===== create_account =====

func toolCreateAccount() *Tool {
	return &Tool{
		Name:     "create_account",
		Title:    "新建资产账户",
		ReadOnly: false,
		Description: "新建一个资产账户（钱包、银行卡、微信/支付宝、信用卡/白条等）。" +
			"用户说「我还有个招行卡」「新开一张信用卡」「加个现金账户」时调用。\n" +
			"金额口径：balance 是**当前余额，单位元**，可为 0；信用卡这类欠款账户可以传负数。\n" +
			"类型口径：account_type=normal（普通）/ deal（往来/先用后付，余额可为负）。\n" +
			"已存在同名账户时会报错并把现有账户列出来，不要重复创建。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"账户名，如「招商银行」「现金」"},
				"account_type":{"type":"string","enum":["normal","deal"],"description":"缺省 normal"},
				"balance":{"type":"number","description":"当前余额，单位元，缺省 0"},
				"note":{"type":"string","description":"备注，可省略"}
			},
			"required":["name"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := strings.TrimSpace(call.StrOr("name", ""))
			if name == "" {
				return errorf("name 不能为空"), nil
			}

			existing, err := accounts(ctx, userId)
			if err != nil {
				return errorf("读取账户失败: %v", err), nil
			}
			for _, item := range existing {
				if item.GetName() == name {
					return errorf("已经有叫「%s」的账户了（ID %d），不用重复创建", name, item.GetId()), nil
				}
			}

			accountType := native.AccountType_NORMAL
			if call.StrOr("account_type", "normal") == "deal" {
				accountType = native.AccountType_DEAL
			}
			balance := int64(0)
			if amount, ok := call.Number("balance"); ok {
				balance = cents(amount)
			}

			req := &native.AssetAccountCreateReq{
				Name:           &name,
				CurrentBalance: &balance,
				AccountType:    accountType.Enum(),
				Color:          strPtr("#50c495"),
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			id, e := services.AssetAccountCreate(ctx, userId, req)
			if e != nil {
				return errorf("创建账户失败: %v", e.E), nil
			}

			kind := "普通账户"
			if accountType == native.AccountType_DEAL {
				kind = "往来账户"
			}
			summary := fmt.Sprintf("已新建%s「%s」，余额 %.2f 元", kind, name, yuan(balance))
			return jsonResult(map[string]any{
				"ok":            true,
				"account_id":    id,
				"name":          name,
				"account_type":  strings.ToLower(accountType.String()),
				"balance_yuan":  yuan(balance),
				"human_summary": summary,
			}), nil
		},
	}
}

// ===== update_account =====

func toolUpdateAccount() *Tool {
	return &Tool{
		Name:     "update_account",
		Title:    "修改资产账户",
		ReadOnly: false,
		Description: "修改账户名称、余额、备注或类型。用户说「把现金改成 500」「招行卡改名」时调用。\n" +
			"余额口径：balance 是**改后的当前余额，单位元**（不是增量）。\n" +
			"账户按名字或 ID 匹配；匹配不到会返回候选。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"account":{"type":"string","description":"账户名或 ID"},
				"new_name":{"type":"string","description":"新名字，可省略"},
				"balance":{"type":"number","description":"改后的当前余额，单位元，可省略"},
				"account_type":{"type":"string","enum":["normal","deal"],"description":"可省略"},
				"note":{"type":"string","description":"备注，可省略"}
			},
			"required":["account"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			id, name, _, err := resolveAccount(ctx, userId, call.StrOr("account", ""))
			if err != nil {
				return errorf("%v", err), nil
			}
			req := &native.AssetAccountUpdateReq{Id: &id}
			if newName := strings.TrimSpace(call.StrOr("new_name", "")); newName != "" {
				req.Name = &newName
			}
			if balance, ok := call.Number("balance"); ok {
				value := cents(balance)
				req.CurrentBalance = &value
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			if call.StrOr("account_type", "") == "deal" {
				req.AccountType = native.AccountType_DEAL.Enum()
			} else if call.StrOr("account_type", "") == "normal" {
				req.AccountType = native.AccountType_NORMAL.Enum()
			}
			if e := services.AssetAccountUpdate(ctx, userId, req); e != nil {
				return errorf("修改账户失败: %v", e.E), nil
			}
			displayName := name
			if req.Name != nil {
				displayName = *req.Name
			}
			summary := "已更新账户「" + displayName + "」"
			return jsonResult(map[string]any{
				"ok": true, "account_id": id, "account": name, "human_summary": summary,
			}), nil
		},
	}
}
