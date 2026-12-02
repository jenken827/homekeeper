package mcp

import (
	"context"
	"fmt"
	"strings"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// ===== inventory_detail =====

func toolInventoryDetail() *Tool {
	return &Tool{
		Name:     "inventory_detail",
		Title:    "物品详情",
		ReadOnly: true,
		Description: "查某样东西的批次和最近流水。用户问『挂面是几号买的』『这袋米还有多少、什么时候到期』" +
			"或者要指定某一批做操作（借出/丢弃/设到期日）时调用。\n" +
			"返回值带 lots（每批的数量/到期日/状态/lot_id）和最近 20 条 ledger；数量单位为该物品的计量单位。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"物品名"},
				"item_id":{"type":"integer","description":"物品 id，给了就不用 name"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := call.StrOr("name", "")
			itemId := uint32(call.IntOr("item_id", 0, 0))
			if name == "" && itemId == 0 {
				return errorf("name 或 item_id 至少给一个"), nil
			}

			data, e := services.InventoryGetView(ctx, userId, &native.InventoryGetReq{
				Id: ptrUint32(itemId), Name: strPtr(name),
			})
			if e != nil {
				return errorf("%v", e.E), nil
			}

			item := data.GetItem()
			lots := make([]map[string]any, 0, len(data.GetLots()))
			for _, lot := range data.GetLots() {
				entry := map[string]any{
					"lot_id": lot.GetId(),
					"qty":    lot.GetQty(),
					"unit":   lot.GetUnit(),
					"status": lot.GetStatus(),
				}
				if lot.GetExpiresAt() != "" {
					entry["expires_at"] = lot.GetExpiresAt()
					entry["expires_in"] = lot.GetExpiresInDays()
				}
				if lot.GetLocationPath() != "" {
					entry["location"] = lot.GetLocationPath()
				}
				if lot.GetAcquiredAt() != "" {
					entry["acquired_at"] = lot.GetAcquiredAt()
				}
				if lot.GetNote() != "" {
					entry["note"] = lot.GetNote()
				}
				lots = append(lots, entry)
			}

			ledger := make([]map[string]any, 0, len(data.GetLedger()))
			for i, entry := range data.GetLedger() {
				if i >= 20 {
					break
				}
				ledger = append(ledger, map[string]any{
					"action":      entry.GetAction(),
					"delta":       entry.GetDelta(),
					"unit":        entry.GetUnit(),
					"occurred_at": entry.GetOccurredAt(),
				})
			}

			summary := fmt.Sprintf("%s：还剩 %.2f %s", item.GetName(), item.GetQty(), item.GetBaseUnit())
			if item.GetSoonestExpiry() != "" {
				summary += fmt.Sprintf("，最近到期 %s", item.GetSoonestExpiry())
			}
			return jsonResult(map[string]any{
				"item": map[string]any{
					"item_id":    item.GetId(),
					"name":       item.GetName(),
					"qty":        item.GetQty(),
					"unit":       item.GetBaseUnit(),
					"category":   item.GetCategoryPath(),
					"location":   item.GetDefaultLocation(),
					"expires_at": item.GetSoonestExpiry(),
					"expires_in": item.GetExpiresInDays(),
					"aliases":    item.GetAliases(),
					"zero":       item.GetZero(),
				},
				"lots":          lots,
				"ledger":        ledger,
				"human_summary": summary,
			}), nil
		},
	}
}

// ===== check_before_buy =====

func toolCheckBeforeBuy() *Tool {
	return &Tool{
		Name:     "check_before_buy",
		Title:    "买前查重",
		ReadOnly: true,
		Description: "买东西之前先看家里还有没有、剩多少、什么时候到期。用户说『我想买酸奶』『要买挂面吗』" +
			"或者问『这个还够吗』时**先调用这个工具再回答**。\n" +
			"names 传用户提到的物品名（一次可以多件）。返回每件的存量、位置、最近到期日和一句建议；" +
			"查不到就是家里没有。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"names":{"type":"array","items":{"type":"string"},"description":"要查的物品名，至少一个"}
			},
			"required":["names"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			names := call.StringSlice("names")
			if len(names) == 0 {
				return errorf("names 至少给一个物品名"), nil
			}
			if len(names) > 10 {
				names = names[:10]
			}

			results := make([]map[string]any, 0, len(names))
			for _, name := range names {
				entry := map[string]any{"name": name, "have": false}
				rows, e := services.InventorySearchAt(ctx, userId, name, "", "", true)
				if e == nil && len(rows) > 0 {
					row := rows[0]
					entry["have"] = true
					entry["item_id"] = row.ItemId
					entry["qty"] = row.Qty
					entry["unit"] = row.BaseUnit
					if row.Location != "" {
						entry["location"] = row.Location
					}
					if row.SoonestExpiry != "" {
						entry["expires_at"] = row.SoonestExpiry
						entry["expires_in"] = row.ExpiresInDays
					}
					entry["advice"] = buyAdvice(row.Qty, row.ExpiresInDays, row.SoonestExpiry)
				} else {
					entry["advice"] = "家里没有记录，可以直接买"
				}
				results = append(results, entry)
			}

			return jsonResult(map[string]any{
				"items":         results,
				"human_summary": checkBuySummary(results),
			}), nil
		},
	}
}

// buyAdvice 给模型的买前建议：只看「有没有 + 临期」，不做消耗预测
func buyAdvice(qty float64, expiresIn int, expiresAt string) string {
	switch {
	case qty <= 0:
		return "家里没有，可以买"
	case expiresIn >= 0 && expiresIn <= 3:
		return fmt.Sprintf("家里还有 %.2f，但 %s 就到期了，先用完再买", qty, expiresAt)
	case expiresIn >= 0 && expiresIn <= 14:
		return fmt.Sprintf("家里还有 %.2f，%d 天后到期，少量补就行", qty, expiresIn)
	default:
		return fmt.Sprintf("家里还有 %.2f，先别买", qty)
	}
}

func checkBuySummary(items []map[string]any) string {
	have, missing := 0, 0
	for _, item := range items {
		if item["have"] == true {
			have++
		} else {
			missing++
		}
	}
	return fmt.Sprintf("查了 %d 件：家里有 %d 件，没有记录 %d 件", len(items), have, missing)
}

// ===== log_adjust =====

func toolLogAdjust() *Tool {
	return &Tool{
		Name:     "log_adjust",
		Title:    "盘点纠偏",
		ReadOnly: false,
		Description: "盘点后把数量改成实际值。用户说『其实盐只剩两包』『盘点了一下鸡蛋还有 6 个』时调用。\n" +
			"actual_qty 是**用户说的实际数量**，不是增减量；工具会算出差额并调整。\n" +
			"用户说『多了/少了多少』时，请先查现状再换算成实际数量，不要自己估。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"物品名"},
				"item_id":{"type":"integer","description":"物品 id，给了就优先用它"},
				"actual_qty":{"type":"number","description":"实际盘点数量，按该物品的计量单位"},
				"reason":{"type":"string","description":"原因，如「盘点」「记错了」，可省略"}
			},
			"required":["actual_qty"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := call.StrOr("name", "")
			itemId := uint32(call.IntOr("item_id", 0, 0))
			if name == "" && itemId == 0 {
				return errorf("name 或 item_id 至少给一个"), nil
			}
			actual, ok := call.Number("actual_qty")
			if !ok {
				return errorf("actual_qty 必填"), nil
			}
			reason := call.StrOr("reason", "")
			if reason == "" {
				reason = "盘点"
			}

			data, e := services.InventoryAdjust(ctx, userId, &native.InventoryAdjustReq{
				ItemId: ptrUint32(itemId), Name: strPtr(name),
				ActualQty: &actual, Reason: &reason,
			})
			if e != nil {
				return errorf("%v", e.E), nil
			}

			summary := fmt.Sprintf("%s 盘点：%.2f → %.2f %s",
				data.GetName(), data.GetBefore(), data.GetAfter(), data.GetUnit())
			if data.GetDelta() > 0 {
				summary += fmt.Sprintf("（补记 %.2f）", data.GetDelta())
			} else if data.GetDelta() < 0 {
				summary += fmt.Sprintf("（扣减 %.2f）", -data.GetDelta())
			}
			return jsonResult(map[string]any{
				"ok":            true,
				"item_id":       data.GetItemId(),
				"before":        data.GetBefore(),
				"after":         data.GetAfter(),
				"delta":         data.GetDelta(),
				"human_summary": summary,
			}), nil
		},
	}
}

// ===== set_lot_state =====

// lotStateAliases 把用户口语映射到批次状态
var lotStateAliases = map[string]string{
	"借出": "lent", "借出去": "lent", "借给": "lent", "lent": "lent",
	"归还": "active", "还回来": "active", "还了": "active", "returned": "active",
	"在用": "in_use", "穿着": "in_use", "用着": "in_use", "in_use": "in_use",
	"待洗": "laundry", "要洗": "laundry", "洗衣": "laundry", "laundry": "laundry",
	"丢弃": "discarded", "扔了": "discarded", "坏了": "discarded", "discarded": "discarded",
	"送人": "donated", "捐了": "donated", "donated": "donated",
	"用完": "consumed", "消耗": "consumed", "consumed": "consumed",
	"过期": "expired", "expired": "expired",
	"丢了": "lost", "找不到": "lost", "lost": "lost",
	"退役": "retired", "不用了": "retired", "淘汰": "retired", "retired": "retired",
}

func toolSetLotState() *Tool {
	return &Tool{
		Name:     "set_lot_state",
		Title:    "批次状态（借出/归还/丢弃）",
		ReadOnly: false,
		Description: "记录东西借出、归还、丢弃、送人、退役、在用、待洗。用户说『洗衣液借给对门了』" +
			"『毛衣还回来了』『这瓶过期扔了』『旧电钻不要了』时调用。\n" +
			"state 用英文状态或中文口语都行：lent 借出 / active 归还回库 / in_use 在用 / laundry 待洗 / " +
			"discarded 丢弃 / donated 送人 / expired 过期 / lost 丢失 / retired 退役。\n" +
			"丢弃/送人/过期/丢失/退役会**把该批次余量清零**并记一笔流水；借出只改状态不动数量，归还后还能继续消耗。\n" +
			"note 写借给谁、为什么扔，不要省略——半年后只靠它回忆。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"name":{"type":"string","description":"物品名"},
				"item_id":{"type":"integer","description":"物品 id，给了就优先用它"},
				"lot_id":{"type":"integer","description":"指定批次，可省略（默认最新一批）"},
				"state":{"type":"string","description":"目标状态：lent/active/in_use/laundry/discarded/donated/expired/lost/retired"},
				"note":{"type":"string","description":"借给谁 / 原因"}
			},
			"required":["state"],
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			name := call.StrOr("name", "")
			itemId := uint32(call.IntOr("item_id", 0, 0))
			if name == "" && itemId == 0 {
				return errorf("name 或 item_id 至少给一个"), nil
			}
			raw := strings.TrimSpace(call.StrOr("state", ""))
			state, ok := lotStateAliases[raw]
			if !ok {
				state = raw
			}

			data, e := services.InventoryChangeLotState(ctx, userId, &native.InventoryLotStateReq{
				ItemId: ptrUint32(itemId), Name: strPtr(name),
				LotId: ptrUint32(uint32(call.IntOr("lot_id", 0, 0))),
				State: &state, Note: strPtr(call.StrOr("note", "")),
			})
			if e != nil {
				return errorf("%v", e.E), nil
			}

			summary := fmt.Sprintf("%s 已标记为「%s」", data.GetName(), stateLabel(state))
			if note := call.StrOr("note", ""); note != "" {
				summary += "：" + note
			}
			return jsonResult(map[string]any{
				"ok":            true,
				"item_id":       data.GetItemId(),
				"lot_id":        data.GetLotId(),
				"state":         data.GetState(),
				"qty":           data.GetQty(),
				"unit":          data.GetUnit(),
				"human_summary": summary,
			}), nil
		},
	}
}

// stateLabel 状态 → 中文（只用于 human_summary）
func stateLabel(state string) string {
	switch state {
	case "lent":
		return "借出"
	case "active":
		return "已归库"
	case "in_use":
		return "在用"
	case "laundry":
		return "待洗"
	case "discarded":
		return "丢弃"
	case "donated":
		return "送人"
	case "consumed":
		return "用完"
	case "expired":
		return "过期"
	case "lost":
		return "丢失"
	case "retired":
		return "退役"
	default:
		return state
	}
}

// toolAttachImage 把本轮图片挂到已有物品/流水
//
// 场景：用户先拍一张物品照片（没有 ocr 指令，不会被识别），再说「这是蓝牙键盘的照片」，
// 或「把这张小票挂到最后那笔账上」。图已经在 ctx 里，工具只负责建立关联。
func toolAttachImage() *Tool {
	return &Tool{
		Name:     "attach_image",
		Title:    "把图片挂到物品或流水",
		ReadOnly: false,
		Description: "用户发来物品照片、或要给已有的流水补一张小票/截图时调用。\n" +
			"只能关联**这一轮**随消息发来的图片；图片内容不会被识别（要识别请在消息里写 ocr:n）。\n" +
			"参数二选一：item（物品名，库里已有）或 transaction_id（流水 id）。\n" +
			"用户只是单纯发了张图、没说要挂到哪，就不要调用，先问清楚。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{
				"item":{"type":"string","description":"物品名，如「蓝牙键盘」"},
				"transaction_id":{"type":"number","description":"流水 id"}
			},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			ids := services.AttachmentIDsFrom(ctx)
			if len(ids) == 0 {
				return errorf("这一轮没有图片，没法关联"), nil
			}

			if itemName := strings.TrimSpace(call.StrOr("item", "")); itemName != "" {
				item, e := services.InventoryResolveItem(ctx, userId, 0, itemName)
				if e != nil || item == nil || item.Id == nil {
					return errorf("库存里没有「%s」", itemName), nil
				}
				itemId := *item.Id
				if e := services.AttachImagesToItem(userId, itemId, ids); e != nil {
					return errorf("关联失败：%v", e.E), nil
				}
				name := itemName
				if item.Name != nil {
					name = *item.Name
				}
				return jsonResult(map[string]any{
					"ok":            true,
					"item_id":       itemId,
					"item":          name,
					"image_count":   len(ids),
					"human_summary": fmt.Sprintf("已把 %d 张图片挂到「%s」", len(ids), name),
				}), nil
			}

			txNumber, _ := call.Number("transaction_id")
			if txId := uint32(txNumber); txId != 0 {
				if e := services.AttachImagesToTransaction(userId, txId, ids); e != nil {
					return errorf("关联失败：%v", e.E), nil
				}
				return jsonResult(map[string]any{
					"ok":             true,
					"transaction_id": txId,
					"image_count":    len(ids),
					"human_summary":  fmt.Sprintf("已把 %d 张图片挂到这笔流水上", len(ids)),
				}), nil
			}
			return errorf("要么给 item（物品名），要么给 transaction_id"), nil
		},
	}
}
