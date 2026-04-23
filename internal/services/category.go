package services

import (
	"context"
	"errors"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

func CategoryCreate(ctx context.Context, userId string, req *native.CategoryCreateReq) (uint32, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return 0, &models.Err{E: errors.New("name is required"), C: native.RespCode_PARAMS_ERROR}
	}
	if req.Type == nil || *req.Type == native.TransactionType_TRANSACTION_TYPE_UNSPECIFIED {
		return 0, &models.Err{E: errors.New("type is required"), C: native.RespCode_PARAMS_ERROR}
	}

	orm := &native.CategoryORM{
		Name:     req.Name,
		Type:     (*int32)(req.Type),
		Icon:     req.Icon,
		Color:    req.Color,
		UserId:   &userId,
		IsSystem: func() *bool { b := false; return &b }(),
	}
	if err := db.CategoryCreate(orm); err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}

func CategoryList(ctx context.Context, userId string, req *native.CategoryListReq) ([]*native.Category, int64, *models.Err) {
	page := 1
	pageSize := 100
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	list, total, err := db.CategoryList(userId, req.Type, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.Category, len(list))
	for i, item := range list {
		pb, err := item.ToPB(ctx)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = &pb
	}
	return result, total, nil
}

func CategoryUpdate(ctx context.Context, userId string, req *native.CategoryUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.CategoryGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if existing.IsSystem != nil && *existing.IsSystem {
		return &models.Err{E: errors.New("cannot update system category"), C: native.RespCode_PERMISSION_DENIED}
	}
	if existing.UserId != nil && *existing.UserId != userId {
		return &models.Err{E: errors.New("permission denied"), C: native.RespCode_PERMISSION_DENIED}
	}

	orm := &native.CategoryORM{
		Id:    req.Id,
		Name:  req.Name,
		Icon:  req.Icon,
		Color: req.Color,
	}
	if err := db.CategoryUpdate(orm); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

func CategoryDelete(ctx context.Context, userId string, req *native.CategoryDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	existing, err := db.CategoryGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if existing.IsSystem != nil && *existing.IsSystem {
		return &models.Err{E: errors.New("cannot delete system category"), C: native.RespCode_PERMISSION_DENIED}
	}

	if err := db.CategoryDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}
