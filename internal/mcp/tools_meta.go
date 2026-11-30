package mcp

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// ===== list_categories / create_category =====

func toolListCategories() *Tool {
	return &Tool{
		Name:     "list_categories",
		Title:    "列出分类",
		ReadOnly: true,
		Description: "列出当前用户的所有分类（id + 名字）。记账前不确定分类名、或用户问「有哪些分类」时调用。" +
			"分类不分收入/支出。",
		Schema: mustSchema(`{"type":"object","properties":{},"additionalProperties":false}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			list, err := categories(ctx, call.Principal.UserIDString())
			if err != nil {
				return errorf("读取分类失败: %v", err), nil
			}
			rows := make([]map[string]any, 0, len(list))
			for _, item := range list {
				rows = append(rows, map[string]any{"id": item.GetId(), "name": item.GetName()})
			}
			return jsonResult(map[string]any{
				"categories":    rows,
				"human_summary": fmt.Sprintf("共 %d 个分类", len(rows)),
			}), nil
		},
	}
}

func toolCreateCategory() *Tool {
	return &Tool{
		Name:     "create_category",
		Title:    "新建分类",
		ReadOnly: false,
		Description: "新建一个分类。**只有用户明确说「加个 XX 分类」时才调用**；普通记账匹配不到分类时，" +
			"应该把现有分类列出来让用户挑，不要自作主张新建。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"分类名，如「宠物」"},
				"color":{"type":"string","description":"颜色 #RRGGBB，可省略"}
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
			list, err := categories(ctx, userId)
			if err != nil {
				return errorf("读取分类失败: %v", err), nil
			}
			for _, item := range list {
				if item.GetName() == name {
					return errorf("已经有叫「%s」的分类了（ID %d）", name, item.GetId()), nil
				}
			}
			req := &native.CategoryCreateReq{Name: &name}
			if color := call.StrOr("color", ""); color != "" {
				req.Color = &color
			}
			id, e := services.CategoryCreate(ctx, userId, req)
			if e != nil {
				return errorf("创建分类失败: %v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok": true, "category_id": id, "name": name,
				"human_summary": "已新建分类「" + name + "」",
			}), nil
		},
	}
}

// ===== list_tags / create_tag / resolveTags =====

func toolListTags() *Tool {
	return &Tool{
		Name:        "list_tags",
		Title:       "列出标签",
		ReadOnly:    true,
		Description: "列出当前用户的标签（id、名字、使用次数）。用户问有哪些标签、或需要按标签筛选时调用。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"keyword":{"type":"string","description":"按名字过滤，可省略"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			req := &native.TagListReq{
				Page: ptrInt32(1), PageSize: ptrInt32(200),
			}
			if keyword := call.StrOr("keyword", ""); keyword != "" {
				req.Keyword = &keyword
			}
			list, _, e := services.TagList(ctx, userId, req)
			if e != nil {
				return errorf("读取标签失败: %v", e.E), nil
			}
			rows := make([]map[string]any, 0, len(list))
			for _, item := range list {
				rows = append(rows, map[string]any{
					"id": item.GetId(), "name": item.GetName(), "usage_count": item.GetUsageCount(),
				})
			}
			return jsonResult(map[string]any{
				"tags": rows, "human_summary": fmt.Sprintf("共 %d 个标签", len(rows)),
			}), nil
		},
	}
}

func toolCreateTag() *Tool {
	return &Tool{
		Name:        "create_tag",
		Title:       "新建标签",
		ReadOnly:    false,
		Description: "新建一个标签。用户明确说「加个 XX 标签」时才调用；记账时匹配不到标签，先列出现有标签让用户挑。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"标签名"},
				"color":{"type":"string","description":"颜色 #RRGGBB，可省略"}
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
			req := &native.TagCreateReq{Name: &name}
			if color := call.StrOr("color", ""); color != "" {
				req.Color = &color
			}
			tag, e := services.TagCreate(ctx, userId, req)
			if e != nil {
				return errorf("创建标签失败: %v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok": true, "tag_id": tag.GetId(), "name": tag.GetName(),
				"human_summary": "已新建标签「" + tag.GetName() + "」",
			}), nil
		},
	}
}

// resolveTags 标签名/ID → ID 列表；未知标签报错并列出候选
func resolveTags(ctx context.Context, userId string, specs []string) ([]uint32, error) {
	if len(specs) == 0 {
		return nil, nil
	}
	req := &native.TagListReq{Page: ptrInt32(1), PageSize: ptrInt32(300)}
	list, _, e := services.TagList(ctx, userId, req)
	if e != nil {
		return nil, e.E
	}
	out := make([]uint32, 0, len(specs))
	for _, spec := range specs {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}
		found := false
		if id, ok := parseInt(spec); ok {
			for _, item := range list {
				if item.GetId() == id {
					out = append(out, id)
					found = true
					break
				}
			}
		}
		if found {
			continue
		}
		for _, item := range list {
			if item.GetName() == spec {
				out = append(out, item.GetId())
				found = true
				break
			}
		}
		if found {
			continue
		}
		names := make([]string, 0, len(list))
		for _, item := range list {
			names = append(names, item.GetName())
		}
		sort.Strings(names)
		return nil, fmt.Errorf("找不到标签 %q，现有标签：%s", spec, strings.Join(names, "、"))
	}
	return out, nil
}

// ===== 周期性记账 =====

func toolListRecurringTasks() *Tool {
	return &Tool{
		Name:     "list_recurring_tasks",
		Title:    "列出周期性记账",
		ReadOnly: true,
		Description: "列出周期性记账任务（房租、工资、订阅等），含周期、金额、下次执行时间。" +
			"用户问「有哪些自动记账」「每月房租设了吗」时调用。",
		Schema: mustSchema(`{"type":"object","properties":{},"additionalProperties":false}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			list, _, e := services.RecurringTaskList(ctx, userId, &native.RecurringTaskListReq{
				Page: ptrInt32(1), PageSize: ptrInt32(100),
			})
			if e != nil {
				return errorf("读取周期任务失败: %v", e.E), nil
			}
			rows := make([]map[string]any, 0, len(list))
			for _, item := range list {
				rows = append(rows, map[string]any{
					"id": item.GetId(), "name": item.GetName(),
					"amount_yuan": yuan(item.GetAmount()),
					"type":        strings.ToLower(item.GetType().String()),
					"category":    item.GetCategoryId(),
					"account":     item.GetAssetAccountId(),
					"cron":        item.GetCronExpr(),
					"enabled":     item.GetEnabled(),
					"next_run":    item.GetNextRunAt().AsTime().Format("2006-01-02 15:04"),
				})
			}
			return jsonResult(map[string]any{
				"tasks": rows, "human_summary": fmt.Sprintf("共 %d 个周期任务", len(rows)),
			}), nil
		},
	}
}

func toolCreateRecurringTask() *Tool {
	return &Tool{
		Name:     "create_recurring_task",
		Title:    "新建周期性记账",
		ReadOnly: false,
		Description: "设置周期性自动记账（房租、工资、订阅、还款提醒）。用户说「每月 5 号房租 2000」" +
			"「每周一给零花钱 100」时调用。\n" +
			"schedule：daily / weekly / monthly；weekly 用 weekday 1-7（周一=1），monthly 用 day 1-31；" +
			"time 是 HH:MM，缺省 12:00。金额单位元。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"任务名，如「房租」"},
				"amount":{"type":"number","description":"金额，单位元"},
				"type":{"type":"string","enum":["expense","income"],"description":"缺省 expense"},
				"category":{"type":"string","description":"分类名或 ID"},
				"account":{"type":"string","description":"账户名或 ID"},
				"schedule":{"type":"string","enum":["daily","weekly","monthly"],"description":"周期"},
				"weekday":{"type":"integer","description":"weekly 时的星期（1=周一…7=周日）"},
				"day":{"type":"integer","description":"monthly 时的日（1-31）"},
				"time":{"type":"string","description":"HH:MM，缺省 12:00"},
				"note":{"type":"string","description":"备注，可省略"},
				"tags":{"type":"array","items":{"type":"string"},"description":"标签名列表，可省略"}
			},
			"required":["name","amount","category","account","schedule"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := strings.TrimSpace(call.StrOr("name", ""))
			amount, ok := call.Number("amount")
			if name == "" || !ok || amount <= 0 {
				return errorf("name 和 amount（正数，单位元）都要填"), nil
			}
			categoryId, categoryName, _, err := resolveCategory(ctx, userId, call.StrOr("category", ""))
			if err != nil {
				return errorf("%v", err), nil
			}
			accountId, accountName, _, err := resolveAccount(ctx, userId, call.StrOr("account", ""))
			if err != nil {
				return errorf("%v", err), nil
			}

			timePart := call.StrOr("time", "12:00")
			if !validClock(timePart) {
				return errorf("time 格式应为 HH:MM"), nil
			}
			schedule := call.StrOr("schedule", "monthly")
			cronExpr := ""
			switch schedule {
			case "daily":
				cronExpr = "daily@" + timePart
			case "weekly":
				weekday := call.IntOr("weekday", 1, 7)
				if weekday < 1 {
					weekday = 1
				}
				cronExpr = fmt.Sprintf("weekly:%d@%s", weekday, timePart)
			case "monthly":
				day := call.IntOr("day", 1, 31)
				if day < 1 {
					day = 1
				}
				cronExpr = fmt.Sprintf("monthly:%d@%s", day, timePart)
			default:
				return errorf("schedule 只能是 daily / weekly / monthly"), nil
			}

			txType := native.TransactionType_EXPENSE
			if call.StrOr("type", "expense") == "income" {
				txType = native.TransactionType_INCOME
			}
			centsValue := cents(amount)
			req := &native.RecurringTaskCreateReq{
				Name:           &name,
				Amount:         &centsValue,
				Type:           txType.Enum(),
				CategoryId:     &categoryId,
				AssetAccountId: &accountId,
				CronExpr:       &cronExpr,
			}
			if note := call.StrOr("note", ""); note != "" {
				req.Note = &note
			}
			if tagIds, tagErr := resolveTags(ctx, userId, call.StringSlice("tags")); tagErr == nil {
				req.TagIds = tagIds
			}
			id, e := services.RecurringTaskCreate(ctx, userId, req)
			if e != nil {
				return errorf("创建周期任务失败: %v", e.E), nil
			}
			summary := fmt.Sprintf("已创建周期任务 #%d：%s %.2f 元（%s，%s）",
				id, name, amount, categoryName, accountName)
			return jsonResult(map[string]any{
				"ok": true, "task_id": id, "cron": cronExpr, "human_summary": summary,
			}), nil
		},
	}
}

func toolDeleteRecurringTask() *Tool {
	return &Tool{
		Name:        "delete_recurring_task",
		Title:       "删除周期性记账",
		ReadOnly:    false,
		Destructive: true,
		Description: "删除一个周期性记账任务。用户明确说要停掉某个任务时调用；需要 task_id（先 list_recurring_tasks）。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"task_id":{"type":"integer","description":"周期任务 ID"}
			},
			"required":["task_id"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			idValue, ok := call.Number("task_id")
			if !ok || idValue <= 0 {
				return errorf("task_id 必须是正整数"), nil
			}
			id := uint32(idValue)
			if e := services.RecurringTaskDelete(ctx, userId, &native.RecurringTaskDeleteReq{Id: &id}); e != nil {
				return errorf("删除失败: %v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok": true, "task_id": id,
				"human_summary": fmt.Sprintf("已删除周期任务 #%d", id),
			}), nil
		},
	}
}

// validClock 校验 HH:MM
func validClock(raw string) bool {
	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 {
		return false
	}
	hour, minute := 0, 0
	if _, err := fmt.Sscanf(parts[0], "%d", &hour); err != nil {
		return false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &minute); err != nil {
		return false
	}
	return hour >= 0 && hour <= 23 && minute >= 0 && minute <= 59
}

// ===== update_category =====

func toolUpdateCategory() *Tool {
	return &Tool{
		Name:     "update_category",
		Title:    "修改分类",
		ReadOnly: false,
		Description: "修改分类的名字、颜色或图标。用户说「把餐饮改成吃饭」「宠物分类换个颜色」时调用；" +
			"按名字或 ID 匹配，至少传一项要改的内容。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"category":{"type":"string","description":"原分类名或 ID"},
				"new_name":{"type":"string","description":"新名字，可省略"},
				"color":{"type":"string","description":"颜色 #RRGGBB，可省略"},
				"icon":{"type":"string","description":"图标名，可省略"}
			},
			"required":["category"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			id, oldName, _, err := resolveCategory(ctx, userId, call.StrOr("category", ""))
			if err != nil {
				return errorf("%v", err), nil
			}
			req := &native.CategoryUpdateReq{Id: &id}
			display := oldName
			if name := strings.TrimSpace(call.StrOr("new_name", "")); name != "" {
				req.Name = &name
				display = name
			}
			if color := strings.TrimSpace(call.StrOr("color", "")); color != "" {
				req.Color = &color
			}
			if icon := strings.TrimSpace(call.StrOr("icon", "")); icon != "" {
				req.Icon = &icon
			}
			if req.Name == nil && req.Color == nil && req.Icon == nil {
				return errorf("没有要修改的字段"), nil
			}
			if e := services.CategoryUpdate(ctx, userId, req); e != nil {
				return errorf("修改分类失败: %v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok": true, "category_id": id, "name": display,
				"human_summary": "已更新分类「" + display + "」",
			}), nil
		},
	}
}

// ===== delete_category / delete_tag =====

func toolDeleteCategory() *Tool {
	return &Tool{
		Name:        "delete_category",
		Title:       "删除分类",
		ReadOnly:    false,
		Destructive: true,
		Description: "删除一个分类（硬删除）。只有用户明确说「删掉 XX 分类」时才调用；" +
			"删除后引用它的流水/定期任务分类会置空，不会删流水。先确认分类名唯一。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"category":{"type":"string","description":"分类名或 ID"}
			},
			"required":["category"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			id, name, _, err := resolveCategory(ctx, userId, call.StrOr("category", ""))
			if err != nil {
				return errorf("%v", err), nil
			}
			if e := services.CategoryDelete(ctx, userId, &native.CategoryDeleteReq{Id: &id}); e != nil {
				return errorf("删除分类失败: %v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok": true, "category_id": id, "name": name,
				"human_summary": "已删除分类「" + name + "」，原流水的分类已置空",
			}), nil
		},
	}
}

func toolDeleteTag() *Tool {
	return &Tool{
		Name:        "delete_tag",
		Title:       "删除标签",
		ReadOnly:    false,
		Destructive: true,
		Description: "删除一个标签（硬删除）。只有用户明确说「删掉 XX 标签」时才调用；" +
			"删除后流水上的该标签关联会一并清理，不会删流水。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"tag":{"type":"string","description":"标签名或 ID"}
			},
			"required":["tag"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			id, name, err := findTag(ctx, userId, call.StrOr("tag", ""))
			if err != nil {
				return errorf("%v", err), nil
			}
			if e := services.TagDelete(ctx, userId, &native.TagDeleteReq{Id: &id}); e != nil {
				return errorf("删除标签失败: %v", e.E), nil
			}
			return jsonResult(map[string]any{
				"ok": true, "tag_id": id, "name": name,
				"human_summary": "已删除标签「" + name + "」，流水上的关联已清理",
			}), nil
		},
	}
}

// findTag 标签名/ID → 标签；模糊匹配只在唯一命中时采用
func findTag(ctx context.Context, userId, spec string) (uint32, string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return 0, "", fmt.Errorf("缺少标签名")
	}
	list, _, e := services.TagList(ctx, userId, &native.TagListReq{
		Page: ptrInt32(1), PageSize: ptrInt32(500),
	})
	if e != nil {
		return 0, "", e.E
	}
	if id, ok := parseInt(spec); ok {
		for _, item := range list {
			if item.GetId() == id {
				return id, item.GetName(), nil
			}
		}
	}
	for _, item := range list {
		if item.GetName() == spec {
			return item.GetId(), item.GetName(), nil
		}
	}
	var matched []*native.Tag
	for _, item := range list {
		if strings.Contains(item.GetName(), spec) || strings.Contains(spec, item.GetName()) {
			matched = append(matched, item)
		}
	}
	if len(matched) == 1 {
		return matched[0].GetId(), matched[0].GetName(), nil
	}
	names := make([]string, 0, len(list))
	for _, item := range list {
		names = append(names, item.GetName())
	}
	sort.Strings(names)
	if len(matched) > 1 {
		return 0, "", fmt.Errorf("标签 %q 匹配到多个，请说完整名字（可选：%s）", spec, strings.Join(names, "、"))
	}
	return 0, "", fmt.Errorf("找不到标签 %q，现有标签：%s", spec, strings.Join(names, "、"))
}
