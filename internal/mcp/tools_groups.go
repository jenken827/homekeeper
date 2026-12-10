package mcp

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// ===== list_groups =====
//
// 群组（家庭/合租这类共享小组）是记账范围的一部分：物品和账户可以属于某个群组，
// 群组成员按权限读写。模型必须先知道「用户有哪些群组」，才可能把东西记对地方——
// 没有这个工具时它只能把一切都记成私有。

func toolListGroups() *Tool {
	return &Tool{
		Name:     "list_groups",
		Title:    "列出共享群组",
		ReadOnly: true,
		Description: "列出用户加入的共享群组（家庭、合租这类共享小组）以及自己在组里的权限。\n" +
			"用户提到「家里/群组/共享」或说出某个群组名（如「记到物品清单」）时，先调用它确认群组名与 id；" +
			"返回空列表表示用户只有私有空间，按私有记录即可。",
		Schema: mustSchema(`{
			"type":"object",
			"properties":{},
			"additionalProperties":false
		}`),
		Handler: func(ctx context.Context, call *Call) (*Result, error) {
			userId := call.Principal.UserIDString()
			data, e := services.GroupGet(ctx, userId)
			if e != nil {
				return errorf("读取群组失败: %v", e.E), nil
			}
			groups := make([]map[string]any, 0, len(data.GetGroups()))
			names := make([]string, 0, len(data.GetGroups()))
			for _, group := range data.GetGroups() {
				groups = append(groups, map[string]any{
					"id":            group.GetId(),
					"name":          group.GetName(),
					"my_role":       groupRoleWord(group.GetMyRole()),
					"my_permission": groupPermissionWord(group.GetMyPermission()),
					"member_count":  len(group.GetMembers()),
				})
				names = append(names, group.GetName())
			}
			summary := "还没有共享群组，所有东西都记在私有空间"
			if len(groups) > 0 {
				summary = fmt.Sprintf("共 %d 个共享群组：%s", len(groups), strings.Join(names, "、"))
			}
			return jsonResult(map[string]any{
				"groups":        groups,
				"human_summary": summary,
			}), nil
		},
	}
}

func groupRoleWord(role native.GroupRole) string {
	if role == native.GroupRole_GROUP_ROLE_OWNER {
		return "owner"
	}
	return "member"
}

func groupPermissionWord(permission native.GroupPermission) string {
	if permission == native.GroupPermission_GROUP_PERMISSION_WRITE {
		return "write"
	}
	return "read"
}

// groupRef 把模型给的 group 参数（群组名 / 群组 id / 「私有」）解析成群组 id 与名字。
//
// 空值表示「没说」→ 返回 0（私有）。找不到群组时把候选名字还回去，让模型反问用户，
// 不要自己挑一个。
func groupRef(ctx context.Context, userId, spec string) (uint32, string, *native.GroupPermission, error) {
	spec = strings.TrimSpace(spec)
	switch strings.ToLower(spec) {
	case "", "0", "private", "私有", "我的", "个人":
		return 0, "", nil, nil
	}
	data, e := services.GroupGet(ctx, userId)
	if e != nil {
		return 0, "", nil, e.E
	}
	groups := data.GetGroups()
	if len(groups) == 0 {
		return 0, "", nil, fmt.Errorf("用户还没有加入任何共享群组，只能记私有")
	}
	if id, ok := parseInt(spec); ok {
		for _, group := range groups {
			if group.GetId() == id {
				permission := group.GetMyPermission()
				return group.GetId(), group.GetName(), &permission, nil
			}
		}
		return 0, "", nil, fmt.Errorf("没有 id=%d 的群组", id)
	}
	for _, group := range groups {
		if group.GetName() == spec {
			permission := group.GetMyPermission()
			return group.GetId(), group.GetName(), &permission, nil
		}
	}
	names := make([]string, 0, len(groups))
	for _, group := range groups {
		names = append(names, group.GetName())
	}
	sort.Strings(names)
	return 0, "", nil, fmt.Errorf("没有叫「%s」的群组，可选：%s", spec, strings.Join(names, "、"))
}

// groupNames 群组 id → 名字，给账户/物品行补 group_name
func groupNames(ctx context.Context, userId string) map[uint32]string {
	data, e := services.GroupGet(ctx, userId)
	if e != nil || data == nil {
		return map[uint32]string{}
	}
	out := make(map[uint32]string, len(data.GetGroups()))
	for _, group := range data.GetGroups() {
		out[group.GetId()] = group.GetName()
	}
	return out
}

// scopeWord 给模型看的「这条数据在哪个范围」
func scopeWord(groupId uint32, names map[uint32]string) string {
	if groupId == 0 {
		return "私有"
	}
	if name, ok := names[groupId]; ok && name != "" {
		return name
	}
	return fmt.Sprintf("群组%d", groupId)
}
