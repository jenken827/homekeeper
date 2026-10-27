package services

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/entity"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

func AssetAccountCreate(ctx context.Context, userId string, req *native.AssetAccountCreateReq) (uint32, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return 0, &models.Err{E: errors.New("name is required"), C: native.RespCode_PARAMS_ERROR}
	}

	accountType := native.AccountType_NORMAL
	if req.AccountType != nil && *req.AccountType != native.AccountType_ACCOUNT_TYPE_UNSPECIFIED {
		accountType = req.GetAccountType()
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
	if err := db.AssetAccountCreate(orm); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}

func AssetAccountList(ctx context.Context, userId string, req *native.AssetAccountListReq) ([]*native.AssetAccount, int64, *models.Err) {
	page := 1
	pageSize := 100
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	list, total, err := db.AssetAccountList(userId, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.AssetAccount, len(list))
	for i, item := range list {
		pb, err := item.ToPB(ctx)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = pb
	}
	return result, total, nil
}

func AssetAccountUpdate(ctx context.Context, userId string, req *native.AssetAccountUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.AssetAccountGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if existing.UserId != nil && *existing.UserId != userId {
		return &models.Err{E: errors.New("permission denied"), C: native.RespCode_PERMISSION_DENIED}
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
	}
	if err := db.AssetAccountUpdate(orm); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func AssetAccountDelete(ctx context.Context, userId string, req *native.AssetAccountDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	_, err := db.AssetAccountGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("asset account not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	if err := db.AssetAccountDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func AssetAccountSummary(ctx context.Context, userId string) (*native.AssetAccountSummaryRespData, *models.Err) {
	totalAssets, totalIncome, totalExpense, accounts, err := db.AssetAccountSummary(userId)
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

func AssetAccountRecalculateBalance(ctx context.Context, userId string) *models.Err {
	if err := db.RecalculateAssetAccountBalance(userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}
