package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func gpStr(v string) *string { return &v }
func gpU32(v uint32) *uint32 { return &v }

// newGroupWorld 建库：owner + member 两个用户，一个群组「我们家」，member 只读；
// 另外给 owner 建一个私有账户「微信」。
type groupWorld struct {
	ctx     context.Context
	owner   *Call
	member  *Call
	groupId uint32
	ownerId string
}

func newGroupWorld(t *testing.T, memberPerm native.GroupPermission) *groupWorld {
	t.Helper()
	if _, err := db.NewTestDB(fmt.Sprintf("mcp_group_%d", time.Now().UnixNano())); err != nil {
		t.Fatalf("init test db: %v", err)
	}
	ctx := context.Background()

	newUser := func(username string) (string, uint32) {
		hash := "x"
		u := &entity.UserORM{Username: gpStr(username), PasswordHash: &hash}
		if err := db.UserCreate(u); err != nil {
			t.Fatalf("create user %s: %v", username, err)
		}
		return username, *u.Id
	}
	ownerName, ownerNum := newUser("owner")
	ownerId := strconv.FormatUint(uint64(ownerNum), 10)
	_ = ownerName
	memberName, memberNum := newUser("member")

	view, e := services.GroupCreate(ctx, ownerId, &native.GroupCreateReq{Name: gpStr("我们家")})
	if e != nil {
		t.Fatalf("create group: %v", e)
	}
	groupId := view.Groups[0].GetId()
	if e := services.GroupAddMember(ctx, ownerId, &native.GroupAddMemberReq{
		GroupId:    gpU32(groupId),
		Username:   gpStr(memberName),
		Permission: &memberPerm,
	}); e != nil {
		t.Fatalf("add member: %v", e)
	}

	// 私有账户，方便测「同名跨范围」
	if _, e := services.AssetAccountCreate(ctx, ownerId, &native.AssetAccountCreateReq{
		Name: gpStr("微信"),
	}); e != nil {
		t.Fatalf("create private account: %v", e)
	}

	call := func(userId uint32) *Call {
		return &Call{
			Principal: &Principal{TokenID: 1, UserID: userId, AllowRead: true, AllowWrite: true},
			Settings:  Settings{AllowWrite: true},
		}
	}
	return &groupWorld{
		ctx:     ctx,
		owner:   call(ownerNum),
		member:  call(memberNum),
		groupId: groupId,
		ownerId: ownerId,
	}
}

func decodePayload(t *testing.T, result *Result) map[string]any {
	t.Helper()
	if result == nil || len(result.Content) == 0 {
		t.Fatalf("empty result: %+v", result)
	}
	text := ""
	for _, c := range result.Content {
		text += c.Text
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("result is not json: %v (%s)", err, text)
	}
	return out
}

func TestListGroupsPayload(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_READ)
	call := w.member
	call.Args = map[string]any{}

	payload := runTool(t, toolListGroups(), w.ctx, call)
	groups, _ := payload["groups"].([]any)
	if len(groups) != 1 {
		t.Fatalf("want 1 group, got %v", payload)
	}
	got, _ := groups[0].(map[string]any)
	if got["name"] != "我们家" {
		t.Fatalf("name = %v", got["name"])
	}
	if got["my_role"] != "member" || got["my_permission"] != "read" {
		t.Fatalf("member 视角应看到 member/read，实际 %v / %v", got["my_role"], got["my_permission"])
	}
	if got["member_count"] != float64(2) {
		t.Fatalf("member_count = %v", got["member_count"])
	}
	if got["id"] != float64(w.groupId) {
		t.Fatalf("id = %v, want %d", got["id"], w.groupId)
	}
}

func TestGroupRef(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_WRITE)

	// 没说群组 → 私有
	if id, _, _, err := groupRef(w.ctx, w.ownerId, ""); err != nil || id != 0 {
		t.Fatalf("空串应为私有：id=%d err=%v", id, err)
	}
	if id, _, _, err := groupRef(w.ctx, w.ownerId, "私有"); err != nil || id != 0 {
		t.Fatalf("「私有」应为私有：id=%d err=%v", id, err)
	}
	// 群组名 / id 都能解析
	if id, name, perm, err := groupRef(w.ctx, w.ownerId, "我们家"); err != nil ||
		id != w.groupId || name != "我们家" ||
		perm == nil || *perm != native.GroupPermission_GROUP_PERMISSION_WRITE {
		t.Fatalf("按名字解析失败：id=%d name=%s perm=%v err=%v", id, name, perm, err)
	}
	if id, _, _, err := groupRef(w.ctx, w.ownerId, fmt.Sprint(w.groupId)); err != nil || id != w.groupId {
		t.Fatalf("按 id 解析失败：id=%d err=%v", id, err)
	}
	// 不存在的群组名 → 报错并给出候选，别静悄悄记到私有
	_, _, _, err := groupRef(w.ctx, w.ownerId, "婆婆家")
	if err == nil || !strings.Contains(err.Error(), "我们家") {
		t.Fatalf("未知群组应报错并列出候选，实际 %v", err)
	}
}

func TestCreateAccountInGroup(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_WRITE)
	w.owner.Args = map[string]any{
		"name":    "微信",
		"group":   "我们家",
		"balance": 123.0,
	}

	payload := runTool(t, toolCreateAccount(), w.ctx, w.owner)
	if payload["ok"] != true {
		t.Fatalf("create_account 失败：%v", payload)
	}
	if payload["group_name"] != "我们家" {
		t.Fatalf("group_name = %v", payload["group_name"])
	}

	// 同名私有 + 同名群组可以共存；list_accounts 要让模型看得出区别
	w.owner.Args = map[string]any{}
	listed := runTool(t, toolListAccounts(), w.ctx, w.owner)
	accounts, _ := listed["accounts"].([]any)
	if len(accounts) != 2 {
		t.Fatalf("want 2 accounts, got %v", accounts)
	}
	scopes := map[string]bool{}
	for _, raw := range accounts {
		row, _ := raw.(map[string]any)
		scopes[fmt.Sprint(row["group_name"])] = true
	}
	if !scopes["私有"] || !scopes["我们家"] {
		t.Fatalf("list_accounts 应区分私有和群组账户，实际 %v", scopes)
	}

	// 同一范围里的同名：仍然要拦下来（跨范围同名则允许，上面已经建成功）
	w.owner.Args = map[string]any{"name": "微信", "group": "我们家"}
	text := runToolText(t, toolCreateAccount(), w.ctx, w.owner)
	if !strings.Contains(text, "已经有叫") {
		t.Fatalf("群组里重复建同名账户没被拦：%s", text)
	}
}

func TestResolveAccountDetectsDuplicateNamesAcrossScopes(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_WRITE)
	if _, e := services.AssetAccountCreate(w.ctx, w.ownerId, &native.AssetAccountCreateReq{
		Name:    gpStr("微信"),
		Scope:   native.DataScope_DATA_SCOPE_GROUP.Enum(),
		GroupId: gpU32(w.groupId),
	}); e != nil {
		t.Fatalf("create group account: %v", e)
	}

	if _, _, _, err := resolveAccount(w.ctx, w.ownerId, "微信"); err == nil {
		t.Fatal("同名跨范围时应报错，实际静默选中了一个")
	}

	// 指定群组范围后能唯一命中
	id, _, _, err := resolveAccountIn(w.ctx, w.ownerId, "微信", w.groupId, true)
	if err != nil {
		t.Fatalf("指定群组仍解析失败：%v", err)
	}
	// 命中的是群组那个账户，不是私有那个
	list, _, e := services.AssetAccountList(w.ctx, w.ownerId, &native.AssetAccountListReq{})
	if e != nil {
		t.Fatalf("list accounts: %v", e)
	}
	for _, item := range list {
		if item.GetId() == id && item.GetGroupId() != w.groupId {
			t.Fatalf("指定群组却解析到 %s 范围的账户（group_id=%d）",
				scopeWord(item.GetGroupId(), nil), item.GetGroupId())
		}
	}
}

func TestLogPurchaseStockIntoGroup(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_WRITE)
	w.owner.Args = map[string]any{
		"amount": 58.0,
		"group":  "我们家",
		"stock":  true,
		"items": []any{
			map[string]any{"phrase": "挂面", "qty": 2.0, "unit": "袋", "unit_price": 29.0},
		},
	}

	payload := runTool(t, toolLogPurchase(), w.ctx, w.owner)
	if payload["ok"] != true {
		t.Fatalf("log_purchase 失败：%v", payload)
	}
	if payload["stock_added"] != float64(1) {
		t.Fatalf("stock_added = %v（%v）", payload["stock_added"], payload["stock_error"])
	}

	items, err := db.InventoryItemListScoped(db.GroupScope(w.groupId))
	if err != nil {
		t.Fatalf("list group items: %v", err)
	}
	if len(items) != 1 || items[0].Name == nil || *items[0].Name != "挂面" {
		t.Fatalf("物品没进群组库存：%+v", items)
	}
	if items[0].GroupId == nil || *items[0].GroupId != w.groupId {
		t.Fatalf("物品 group_id 不对：%+v", items[0].GroupId)
	}

	// 群组成员（有写权限）能看到这件物品
	w.member.Args = map[string]any{"keyword": "挂面"}
	found := runTool(t, toolInventorySearch(), w.ctx, w.member)
	rows, _ := found["items"].([]any)
	if len(rows) != 1 {
		t.Fatalf("成员应该能搜到共享物品，实际 %v", found)
	}
	row, _ := rows[0].(map[string]any)
	if row["group_name"] != "我们家" {
		t.Fatalf("inventory_search 行的 group_name = %v", row["group_name"])
	}
}

func TestLogPurchaseStockIntoGroupNeedsWrite(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_READ)
	w.owner.Args = map[string]any{
		"amount": 10.0,
		"group":  "我们家",
		"stock":  true,
		"items":  []any{map[string]any{"phrase": "鸡蛋"}},
	}

	// member 是只读：入库要被挡
	w.member.Args = w.owner.Args
	payload := runTool(t, toolLogPurchase(), w.ctx, w.member)
	if payload["stock_error"] == nil {
		t.Fatalf("只读成员不该能往群组入库：%v", payload)
	}
}

func TestLogExpenseIntoGroupAccount(t *testing.T) {
	w := newGroupWorld(t, native.GroupPermission_GROUP_PERMISSION_WRITE)
	if _, e := services.AssetAccountCreate(w.ctx, w.ownerId, &native.AssetAccountCreateReq{
		Name:    gpStr("饭卡"),
		Scope:   native.DataScope_DATA_SCOPE_GROUP.Enum(),
		GroupId: gpU32(w.groupId),
	}); e != nil {
		t.Fatalf("create group account: %v", e)
	}

	w.owner.Args = map[string]any{
		"amount":   66.0,
		"category": "餐饮",
		"account":  "饭卡",
		"group":    "我们家",
	}
	payload := runTool(t, toolLogExpense(), w.ctx, w.owner)
	if payload["ok"] != true {
		t.Fatalf("log_expense 失败：%v", payload)
	}

	// 成员能查到这笔（流水范围由账户决定）
	w.member.Args = map[string]any{"days": 7.0}
	spent := runTool(t, toolQuerySpending(), w.ctx, w.member)
	if spent["total_expense"] != float64(66) {
		t.Fatalf("成员应能看到群组账户的消费：%v", spent)
	}
}

// runTool 调一次工具并把 JSON 结果解出来
func runTool(t *testing.T, tool *Tool, ctx context.Context, call *Call) map[string]any {
	t.Helper()
	result, err := tool.Handler(ctx, call)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result == nil {
		t.Fatal("handler returned nil result")
	}
	return decodePayload(t, result)
}

// runToolText 调一次工具，返回原始文本（错误分支不是 JSON）
func runToolText(t *testing.T, tool *Tool, ctx context.Context, call *Call) string {
	t.Helper()
	result, err := tool.Handler(ctx, call)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result == nil {
		t.Fatal("handler returned nil result")
	}
	text := ""
	for _, c := range result.Content {
		text += c.Text
	}
	return text
}

func mustResult(t *testing.T, result *Result, err error) *Result {
	t.Helper()
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result == nil {
		t.Fatal("handler returned nil result")
	}
	return result
}
