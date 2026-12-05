package db

import (
	"strconv"
	"strings"
)

// DataScope 数据作用域：私有（本人私有账户）与家庭共享（family_id）两类
//
// 账户/库存的列表用 IncludePrivate + IncludeFamily 组合出「我的 / 共享 / 全部」；
// 统计只允许其中一种。SQL 里一律通过本文件的条件生成，避免各查询口径漂移。
type DataScope struct {
	UserId         string
	FamilyId       uint32
	IncludePrivate bool
	IncludeFamily  bool
}

// PrivateScope 只要本人的私有数据
func PrivateScope(userId string) DataScope {
	return DataScope{UserId: userId, IncludePrivate: true}
}

// FamilyScope 只要某个家庭的共享数据
func FamilyScope(familyId uint32) DataScope {
	return DataScope{FamilyId: familyId, IncludeFamily: true}
}

// AllScope 私有 + 共享
func AllScope(userId string, familyId uint32) DataScope {
	return DataScope{
		UserId:         userId,
		FamilyId:       familyId,
		IncludePrivate: true,
		IncludeFamily:  familyId > 0,
	}
}

// IsFamily 是否是共享作用域（统计缓存键用）
func (s DataScope) IsFamily() bool { return s.FamilyId > 0 && s.IncludeFamily && !s.IncludePrivate }

// StatsKey 统计缓存键的账户维度：个人按用户、家庭按家庭（成员共享同一份缓存）
func (s DataScope) StatsKey() string {
	if s.IsFamily() {
		return "f" + strconv.FormatUint(uint64(s.FamilyId), 10)
	}
	return "u" + s.UserId
}

// privateAccountCond 某行的资金账户属于「本人私有账户」
//
// 账户可能已被删除：此时子查询不命中，仍按私有流水处理（与删除账户前的可见性一致）。
func privateAccountCond(alias string) string {
	return `(` + alias + `.user_id = ? AND NOT EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE COALESCE(a.family_id, 0) > 0 AND a.id = ` + alias + `.asset_account_id))`
}

// familyAccountCond 某行的资金账户属于指定家庭
func familyAccountCond(alias string) string {
	return `EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE a.family_id = ? AND a.id = ` + alias + `.asset_account_id)`
}

// anyAccountCond 该笔流水涉及的任一账户（转出或转入）属于对应作用域
//
// 转账是双边业务：从家庭账户转到个人账户时，家庭侧也应该看到这笔流水。
func anyAccountCond(alias string, family bool) string {
	if family {
		return `EXISTS (
			SELECT 1 FROM asset_accounts a
			WHERE a.family_id = ? AND (a.id = ` + alias + `.asset_account_id OR a.id = ` + alias + `.transfer_account_id))`
	}
	return `(` + alias + `.user_id = ? AND NOT EXISTS (
		SELECT 1 FROM asset_accounts a
		WHERE COALESCE(a.family_id, 0) > 0 AND (a.id = ` + alias + `.asset_account_id OR a.id = ` + alias + `.transfer_account_id)))`
}

// TxWhere 流水的可见性条件（含转入/转出账户）
func (s DataScope) TxWhere(alias string) (string, []any) {
	var parts []string
	var args []any
	if s.IncludePrivate {
		parts = append(parts, anyAccountCond(alias, false))
		args = append(args, s.UserId)
	}
	if s.IncludeFamily {
		parts = append(parts, anyAccountCond(alias, true))
		args = append(args, s.FamilyId)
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
	if s.IncludeFamily {
		parts = append(parts, familyAccountCond(alias))
		args = append(args, s.FamilyId)
	}
	if len(parts) == 0 {
		return "1 = 0", nil
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}
