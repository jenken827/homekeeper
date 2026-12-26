package db

import (
	"strconv"
	"strings"
)

// DataScope 数据作用域：私有（本人私有账户）与群组共享（group_id）两类
//
// 账户/库存的列表用 IncludePrivate + IncludeGroup 组合出「我的 / 共享 / 全部」；
// 统计只允许其中一种。SQL 里一律通过本文件的条件生成，避免各查询口径漂移。
type DataScope struct {
	UserId         string
	GroupId        uint32   // 单群组场景（GROUP 统计/缓存键）
	GroupIds       []uint32 // 多群组场景（ALL 跨群组）
	IncludePrivate bool
	IncludeGroup   bool
}

// PrivateScope 只要本人的私有数据
func PrivateScope(userId string) DataScope {
	return DataScope{UserId: userId, IncludePrivate: true}
}

// GroupScope 只要某个群组的共享数据
func GroupScope(groupId uint32) DataScope {
	if groupId == 0 {
		return DataScope{}
	}
	return DataScope{GroupId: groupId, GroupIds: []uint32{groupId}, IncludeGroup: true}
}

// GroupsScope 只要若干群组的共享数据
func GroupsScope(groupIds []uint32) DataScope {
	ids := uniqueIDs(groupIds)
	return DataScope{GroupIds: ids, IncludeGroup: len(ids) > 0}
}

// AllScope 私有 + 共享；不传 groupIds 表示本人可访问的全部群组
func AllScope(userId string, groupIds ...uint32) DataScope {
	ids := uniqueIDs(groupIds)
	scope := DataScope{
		UserId:         userId,
		GroupIds:       ids,
		IncludePrivate: true,
		IncludeGroup:   len(ids) > 0,
	}
	if len(ids) == 1 {
		scope.GroupId = ids[0]
	}
	return scope
}

func uniqueIDs(ids []uint32) []uint32 {
	out := make([]uint32, 0, len(ids))
	seen := make(map[uint32]bool, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// Groups 本次作用域覆盖的群组 ID
func (s DataScope) Groups() []uint32 {
	if len(s.GroupIds) > 0 {
		return s.GroupIds
	}
	if s.GroupId > 0 {
		return []uint32{s.GroupId}
	}
	return nil
}

// IsGroup 是否是共享作用域（统计缓存键用）
func (s DataScope) IsGroup() bool { return len(s.Groups()) > 0 && s.IncludeGroup && !s.IncludePrivate }

// StatsKey 统计缓存键的账户维度：个人按用户、群组按群组（成员共享同一份缓存）
//
// 统计接口只允许 PRIVATE / 单群组，不会出现多群组 key。
func (s DataScope) StatsKey() string {
	if groups := s.Groups(); s.IsGroup() && len(groups) == 1 {
		return "g" + strconv.FormatUint(uint64(groups[0]), 10)
	}
	return "u" + s.UserId
}

// inPlaceholders 生成 IN (?,?,?) 的占位符
func inPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// groupCond 生成 `<column> IN (...)` 条件
func groupCond(column string, ids []uint32) (string, []any) {
	ids = uniqueIDs(ids)
	if len(ids) == 0 {
		return "1 = 0", nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return column + " IN (" + inPlaceholders(len(ids)) + ")", args
}

// privateAccountCond 某行的资金账户属于「本人私有账户」
//
// 账户可能已被删除：此时子查询不命中，仍按私有流水处理（与删除账户前的可见性一致）。
func privateAccountCond(alias string) string {
	return `(` + alias + `.user_id = ? AND NOT EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE COALESCE(a.group_id, 0) > 0 AND a.id = ` + alias + `.asset_account_id))`
}

// familyAccountCond 某行的资金账户属于指定群组
func familyAccountCond(alias string, ids []uint32) (string, []any) {
	cond, args := groupCond("a.group_id", ids)
	return `EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE ` + cond + ` AND a.id = ` + alias + `.asset_account_id)`, args
}

// anyAccountCond 该笔流水涉及的任一账户（转出或转入）属于对应作用域
//
// 转账是双边业务：从群组账户转到个人账户时，群组侧也应该看到这笔流水。
func anyAccountCond(alias string, ids []uint32) (string, []any) {
	cond, args := groupCond("a.group_id", ids)
	return `EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE ` + cond + ` AND (a.id = ` + alias + `.asset_account_id OR a.id = ` + alias + `.transfer_account_id))`, args
}

func privateAnyAccountCond(alias string) string {
	return `(` + alias + `.user_id = ? AND NOT EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE COALESCE(a.group_id, 0) > 0 AND (a.id = ` + alias + `.asset_account_id OR a.id = ` + alias + `.transfer_account_id)))`
}

// TxWhere 流水的可见性条件（含转入/转出账户）
func (s DataScope) TxWhere(alias string) (string, []any) {
	var parts []string
	var args []any
	if s.IncludePrivate {
		parts = append(parts, privateAnyAccountCond(alias))
		args = append(args, s.UserId)
	}
	if s.IncludeGroup {
		cond, groupArgs := anyAccountCond(alias, s.Groups())
		parts = append(parts, cond)
		args = append(args, groupArgs...)
	}
	if len(parts) == 0 {
		return "1 = 0", nil
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// TxAssetWhere 流水「记在哪个资金账户」的可见性条件（统计用；转账本来就不计收支）
func (s DataScope) TxAssetWhere(alias string) (string, []any) {
	var parts []string
	var args []any
	if s.IncludePrivate {
		parts = append(parts, privateAccountCond(alias))
		args = append(args, s.UserId)
	}
	if s.IncludeGroup {
		cond, groupArgs := familyAccountCond(alias, s.Groups())
		parts = append(parts, cond)
		args = append(args, groupArgs...)
	}
	if len(parts) == 0 {
		return "1 = 0", nil
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// NoteNotebookWhere 随手记日记本的可见性条件
//
// 私有本按 user_id，共享本按 notebook 自己的 group_id；日记本是权限的最小单位，
// 记录继承所属日记本的可见性。
func (s DataScope) NoteNotebookWhere(alias string) (string, []any) {
	var parts []string
	var args []any
	if s.IncludePrivate {
		parts = append(parts, "("+alias+".user_id = ? AND COALESCE("+alias+".group_id, 0) = 0)")
		args = append(args, s.UserId)
	}
	if s.IncludeGroup {
		cond, groupArgs := groupCond(alias+".group_id", s.Groups())
		parts = append(parts, cond)
		args = append(args, groupArgs...)
	}
	if len(parts) == 0 {
		return "1 = 0", nil
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}
