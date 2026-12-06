package services

import (
	"context"
	"errors"
	"strconv"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// assetAccountAccess 读取账户并算出当前用户的权限
//
// 账户创建者：可读写可管理；群组成员：按成员权限读写，不能改资料/删除/切换归属。
func assetAccountAccess(userId string, accountId uint32) (*entity.AssetAccountORM, *GroupAccess, bool, bool, *models.Err) {
	account, err := db.AssetAccountGetByIdAny(accountId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, false, false, &models.Err{E: errors.New("账户不存在"), C: native.RespCode_NOT_FOUND}
		}
		return nil, nil, false, false, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if account.UserId != nil && *account.UserId == userId {
		return account, nil, true, true, nil
	}
	access, aerr := GroupAccessFor(userId, derefUint32(account.GroupId))
	if aerr != nil {
		return nil, nil, false, false, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	if account.GroupId != nil && *account.GroupId > 0 && access != nil {
		return account, access, access.CanWrite(), false, nil
	}
	return nil, nil, false, false, &models.Err{E: errors.New("没有权限操作这个账户"), C: native.RespCode_PERMISSION_DENIED}
}

// AssetAccountCreate 新建账户（私有或群组共享）
func AssetAccountCreate(ctx context.Context, userId string, req *native.AssetAccountCreateReq) (uint32, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return 0, &models.Err{E: errors.New("名字不能为空"), C: native.RespCode_PARAMS_ERROR}
	}

	accountType := native.AccountType_NORMAL
	if req.AccountType != nil && *req.AccountType != native.AccountType_ACCOUNT_TYPE_UNSPECIFIED {
		accountType = req.GetAccountType()
	}

	groupId, e := accountGroupForCreate(userId, req.GetScope(), req.GetGroupId(), accountType)
	if e != nil {
		return 0, e
	}

	orm := &entity.AssetAccountORM{
		Name:           req.Name,
		Icon:           req.Icon,
		Color:          req.Color,
		CurrentBalance: req.CurrentBalance,
		UserId:         &userId,
		Note:           req.Note,
		AccountType:    servicesInt32Ptr(int32(accountType)),
	}
	if groupId > 0 {
		orm.GroupId = &groupId
	}
	if err := db.AssetAccountCreate(orm); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}

// accountGroupForCreate 解析新账户归属；共享账户要求群组成员且有写权限
func accountGroupForCreate(userId string, raw native.DataScope, groupId uint32, accountType native.AccountType) (uint32, *models.Err) {
	switch raw {
	case native.DataScope_DATA_SCOPE_GROUP:
		access, e := mustGroupFor(userId, groupId)
		if e != nil {
			return 0, e
		}
		if !access.CanWrite() {
			return 0, &models.Err{E: errors.New("你在群组里是只读权限，不能新建共享账户"), C: native.RespCode_PERMISSION_DENIED}
		}
		if accountType == native.AccountType_DEAL {
			return 0, &models.Err{E: errors.New("往来型账户暂不支持共享，请先建成普通账户"), C: native.RespCode_PARAMS_ERROR}
		}
		return access.GroupId, nil
	case native.DataScope_DATA_SCOPE_ALL:
		return 0, &models.Err{E: errors.New("新建账户只能选私有或群组共享"), C: native.RespCode_PARAMS_ERROR}
	default:
		return 0, nil
	}
}

// AssetAccountList 列表；scope 支持 PRIVATE / GROUP / ALL
func AssetAccountList(ctx context.Context, userId string, req *native.AssetAccountListReq) ([]*native.AssetAccountView, int64, *models.Err) {
	page := 1
	pageSize := 100
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return nil, 0, e
	}
	list, total, err := db.AssetAccountListScoped(scope, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	accesses, aerr := GroupAccessMap(userId)
	if aerr != nil {
		return nil, 0, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	ownerNames, nerr := accountOwnerNames(list)
	if nerr != nil {
		return nil, 0, &models.Err{E: nerr, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.AssetAccountView, len(list))
	for i, item := range list {
		result[i] = toAssetAccountView(item, userId, accesses[derefUint32(item.GroupId)], ownerNames)
	}
	return result, total, nil
}

// accountOwnerNames 批量取账户创建者昵称（共享账户展示用）
func accountOwnerNames(list []*entity.AssetAccountORM) (map[string]string, error) {
	ids := make([]uint32, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, a := range list {
		raw := derefStr(a.UserId)
		if raw == "" || seen[raw] {
			continue
		}
		seen[raw] = true
		if id, err := strconv.ParseUint(raw, 10, 32); err == nil {
			ids = append(ids, uint32(id))
		}
	}
	users, err := db.UsersByIds(ids)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(users))
	for _, u := range users {
		name := derefStr(u.Nickname)
		if name == "" {
			name = derefStr(u.Username)
		}
		names[strconv.FormatUint(uint64(derefUint32(u.Id)), 10)] = name
	}
	return names, nil
}

// toAssetAccountView 组装展示行（含当前用户权限）
func toAssetAccountView(a *entity.AssetAccountORM, userId string, access *GroupAccess, ownerNames map[string]string) *native.AssetAccountView {
	canManage := derefStr(a.UserId) == userId
	canWrite := canManage
	if !canWrite && a.GroupId != nil && *a.GroupId > 0 && access != nil && access.GroupId == *a.GroupId {
		canWrite = access.CanWrite()
	}
	view := &native.AssetAccountView{
		Id:             a.Id,
		Name:           a.Name,
		Icon:           a.Icon,
		Color:          a.Color,
		CurrentBalance: a.CurrentBalance,
		Income:         a.Income,
		Expense:        a.Expense,
		SortOrder:      a.SortOrder,
		Note:           a.Note,
		AccountType:    (*native.AccountType)(a.AccountType),
		GroupId:        a.GroupId,
		OwnerUserId:    a.UserId,
		CanWrite:       &canWrite,
		CanManage:      &canManage,
	}
	if name, ok := ownerNames[derefStr(a.UserId)]; ok && name != "" {
		view.OwnerName = &name
	}
	return view
}

// AssetAccountUpdate 更新账户资料；只有创建者能改
func AssetAccountUpdate(ctx context.Context, userId string, req *native.AssetAccountUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, _, _, canManage, e := assetAccountAccess(userId, req.GetId())
	if e != nil {
		return e
	}
	if !canManage {
		return &models.Err{E: errors.New("只有账户创建者可以修改资料"), C: native.RespCode_PERMISSION_DENIED}
	}

	newGroupId, changed, e := accountGroupForUpdate(userId, existing, req)
	if e != nil {
		return e
	}

	orm := &entity.AssetAccountORM{
		Id:             req.Id,
		Name:           req.Name,
		Icon:           req.Icon,
		Color:          req.Color,
		CurrentBalance: req.CurrentBalance,
		Note:           req.Note,
	}
	if req.AccountType != nil && *req.AccountType != native.AccountType_ACCOUNT_TYPE_UNSPECIFIED {
		orm.AccountType = servicesInt32Ptr(int32(req.GetAccountType()))
		if groupIdOfAccount(existing) > 0 && req.GetAccountType() == native.AccountType_DEAL {
			return &models.Err{E: errors.New("往来型账户暂不支持共享，请先切回私有"), C: native.RespCode_PARAMS_ERROR}
		}
	}
	if err := db.AssetAccountUpdate(orm); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if changed {
		if err := db.AssetAccountSetGroup(req.GetId(), newGroupId); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		// 账户归属变了，个人/群组统计口径都跟着变
		db.ClearAllStatsCache()
	}
	return nil
}

// accountGroupForUpdate 解析归属切换；返回新 group_id 与是否变化
func accountGroupForUpdate(userId string, account *entity.AssetAccountORM, req *native.AssetAccountUpdateReq) (uint32, bool, *models.Err) {
	if req.Scope == nil || req.GetScope() == native.DataScope_DATA_SCOPE_UNSPECIFIED {
		return groupIdOfAccount(account), false, nil
	}
	switch req.GetScope() {
	case native.DataScope_DATA_SCOPE_PRIVATE:
		return 0, groupIdOfAccount(account) > 0, nil
	case native.DataScope_DATA_SCOPE_GROUP:
		access, e := mustGroupFor(userId, req.GetGroupId())
		if e != nil {
			return 0, false, e
		}
		if !access.CanWrite() {
			return 0, false, &models.Err{E: errors.New("你在群组里是只读权限"), C: native.RespCode_PERMISSION_DENIED}
		}
		accountType := native.AccountType_NORMAL
		if account.AccountType != nil {
			accountType = native.AccountType(*account.AccountType)
		}
		if req.AccountType != nil && *req.AccountType != native.AccountType_ACCOUNT_TYPE_UNSPECIFIED {
			accountType = req.GetAccountType()
		}
		if accountType == native.AccountType_DEAL {
			return 0, false, &models.Err{E: errors.New("往来型账户暂不支持共享"), C: native.RespCode_PARAMS_ERROR}
		}
		return access.GroupId, groupIdOfAccount(account) != access.GroupId, nil
	default:
		return 0, false, &models.Err{E: errors.New("归属只能选私有或群组共享"), C: native.RespCode_PARAMS_ERROR}
	}
}

// groupIdOfAccount 账户的群组 ID（0 = 私有）
func groupIdOfAccount(a *entity.AssetAccountORM) uint32 {
	if a == nil || a.GroupId == nil {
		return 0
	}
	return *a.GroupId
}

// AssetAccountDelete 删除账户；只有创建者能删
func AssetAccountDelete(ctx context.Context, userId string, req *native.AssetAccountDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("缺少 id"), C: native.RespCode_PARAMS_ERROR}
	}

	_, _, _, canManage, e := assetAccountAccess(userId, req.GetId())
	if e != nil {
		return e
	}
	if !canManage {
		return &models.Err{E: errors.New("只有账户创建者可以删除"), C: native.RespCode_PERMISSION_DENIED}
	}

	if err := db.AssetAccountDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// AssetAccountSummary 资产汇总；scope 支持 PRIVATE / GROUP
func AssetAccountSummary(ctx context.Context, userId string, req *native.AssetAccountListReq) (*native.AssetAccountSummaryRespData, *models.Err) {
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return nil, e
	}
	totalAssets, totalIncome, totalExpense, accounts, err := db.AssetAccountSummaryScoped(scope)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return &native.AssetAccountSummaryRespData{
		TotalAssets:  &totalAssets,
		TotalIncome:  &totalIncome,
		TotalExpense: &totalExpense,
		Accounts:     accounts,
	}, nil
}

// AssetAccountRecalculateBalance 重算账户累计收支
func AssetAccountRecalculateBalance(ctx context.Context, userId string, req *native.AssetAccountListReq) *models.Err {
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), false)
	if e != nil {
		return e
	}
	if scope.IsGroup() {
		if err := db.RecalculateAssetAccountBalanceGroup(scope.GroupId); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		return nil
	}
	if err := db.RecalculateAssetAccountBalance(userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}
