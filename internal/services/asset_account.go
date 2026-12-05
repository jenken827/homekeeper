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
// 账户创建者：可读写可管理；家庭成员：按成员权限读写，不能改资料/删除/切换归属。
func assetAccountAccess(userId string, accountId uint32) (*entity.AssetAccountORM, *FamilyAccess, bool, bool, *models.Err) {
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
	access, aerr := FamilyAccessOf(userId)
	if aerr != nil {
		return nil, nil, false, false, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	if account.FamilyId != nil && *account.FamilyId > 0 && access != nil && access.FamilyId == *account.FamilyId {
		return account, access, access.CanWrite(), false, nil
	}
	return nil, nil, false, false, &models.Err{E: errors.New("没有权限操作这个账户"), C: native.RespCode_PERMISSION_DENIED}
}

// AssetAccountCreate 新建账户（私有或家庭共享）
func AssetAccountCreate(ctx context.Context, userId string, req *native.AssetAccountCreateReq) (uint32, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return 0, &models.Err{E: errors.New("名字不能为空"), C: native.RespCode_PARAMS_ERROR}
	}

	accountType := native.AccountType_NORMAL
	if req.AccountType != nil && *req.AccountType != native.AccountType_ACCOUNT_TYPE_UNSPECIFIED {
		accountType = req.GetAccountType()
	}

	familyId, e := accountFamilyForCreate(userId, req.GetScope(), accountType)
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
	if familyId > 0 {
		orm.FamilyId = &familyId
	}
	if err := db.AssetAccountCreate(orm); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}

// accountFamilyForCreate 解析新账户归属；共享账户要求家庭成员且有写权限
func accountFamilyForCreate(userId string, raw native.DataScope, accountType native.AccountType) (uint32, *models.Err) {
	switch raw {
	case native.DataScope_DATA_SCOPE_FAMILY:
		access, e := mustFamily(userId)
		if e != nil {
			return 0, e
		}
		if !access.CanWrite() {
			return 0, &models.Err{E: errors.New("你在家庭里是只读权限，不能新建共享账户"), C: native.RespCode_PERMISSION_DENIED}
		}
		if accountType == native.AccountType_DEAL {
			return 0, &models.Err{E: errors.New("往来型账户暂不支持共享，请先建成普通账户"), C: native.RespCode_PARAMS_ERROR}
		}
		return access.FamilyId, nil
	case native.DataScope_DATA_SCOPE_ALL:
		return 0, &models.Err{E: errors.New("新建账户只能选私有或家庭共享"), C: native.RespCode_PARAMS_ERROR}
	default:
		return 0, nil
	}
}

// AssetAccountList 列表；scope 支持 PRIVATE / FAMILY / ALL
func AssetAccountList(ctx context.Context, userId string, req *native.AssetAccountListReq) ([]*native.AssetAccountView, int64, *models.Err) {
	page := 1
	pageSize := 100
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	scope, e := resolveDataScope(userId, req.GetScope(), true)
	if e != nil {
		return nil, 0, e
	}
	list, total, err := db.AssetAccountListScoped(scope.UserId, scope.FamilyId, scope.IncludePrivate, scope.IncludeFamily, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	access, aerr := FamilyAccessOf(userId)
	if aerr != nil {
		return nil, 0, &models.Err{E: aerr, C: native.RespCode_DB_ERROR}
	}
	ownerNames, nerr := accountOwnerNames(list)
	if nerr != nil {
		return nil, 0, &models.Err{E: nerr, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.AssetAccountView, len(list))
	for i, item := range list {
		result[i] = toAssetAccountView(item, userId, access, ownerNames)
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
func toAssetAccountView(a *entity.AssetAccountORM, userId string, access *FamilyAccess, ownerNames map[string]string) *native.AssetAccountView {
	canManage := derefStr(a.UserId) == userId
	canWrite := canManage
	if !canWrite && a.FamilyId != nil && *a.FamilyId > 0 && access != nil && access.FamilyId == *a.FamilyId {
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
		FamilyId:       a.FamilyId,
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

	newFamilyId, changed, e := accountFamilyForUpdate(userId, existing, req)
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
		if familyIdOfAccount(existing) > 0 && req.GetAccountType() == native.AccountType_DEAL {
			return &models.Err{E: errors.New("往来型账户暂不支持共享，请先切回私有"), C: native.RespCode_PARAMS_ERROR}
		}
	}
	if err := db.AssetAccountUpdate(orm); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if changed {
		if err := db.AssetAccountSetFamily(req.GetId(), newFamilyId); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		// 账户归属变了，个人/家庭统计口径都跟着变
		db.ClearAllStatsCache()
	}
	return nil
}

// accountFamilyForUpdate 解析归属切换；返回新 family_id 与是否变化
func accountFamilyForUpdate(userId string, account *entity.AssetAccountORM, req *native.AssetAccountUpdateReq) (uint32, bool, *models.Err) {
	if req.Scope == nil || req.GetScope() == native.DataScope_DATA_SCOPE_UNSPECIFIED {
		return familyIdOfAccount(account), false, nil
	}
	switch req.GetScope() {
	case native.DataScope_DATA_SCOPE_PRIVATE:
		return 0, familyIdOfAccount(account) > 0, nil
	case native.DataScope_DATA_SCOPE_FAMILY:
		access, e := mustFamily(userId)
		if e != nil {
			return 0, false, e
		}
		if !access.CanWrite() {
			return 0, false, &models.Err{E: errors.New("你在家庭里是只读权限"), C: native.RespCode_PERMISSION_DENIED}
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
		return access.FamilyId, familyIdOfAccount(account) != access.FamilyId, nil
	default:
		return 0, false, &models.Err{E: errors.New("归属只能选私有或家庭共享"), C: native.RespCode_PARAMS_ERROR}
	}
}

// familyIdOfAccount 账户的家庭 ID（0 = 私有）
func familyIdOfAccount(a *entity.AssetAccountORM) uint32 {
	if a == nil || a.FamilyId == nil {
		return 0
	}
	return *a.FamilyId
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

// AssetAccountSummary 资产汇总；scope 支持 PRIVATE / FAMILY
func AssetAccountSummary(ctx context.Context, userId string, req *native.AssetAccountListReq) (*native.AssetAccountSummaryRespData, *models.Err) {
	scope, e := resolveDataScope(userId, req.GetScope(), false)
	if e != nil {
		return nil, e
	}
	totalAssets, totalIncome, totalExpense, accounts, err := db.AssetAccountSummaryScoped(
		scope.UserId, scope.FamilyId, scope.IncludePrivate, scope.IncludeFamily)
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
	scope, e := resolveDataScope(userId, req.GetScope(), false)
	if e != nil {
		return e
	}
	if scope.IsFamily() {
		if err := db.RecalculateAssetAccountBalanceFamily(scope.FamilyId); err != nil {
			return &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		return nil
	}
	if err := db.RecalculateAssetAccountBalance(userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}
