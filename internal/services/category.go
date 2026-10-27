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

func CategoryCreate(ctx context.Context, userId string, req *native.CategoryCreateReq) (uint32, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return 0, &models.Err{E: errors.New("name is required"), C: native.RespCode_PARAMS_ERROR}
	}

	orm := &entity.CategoryORM{
		Name:   req.Name,
		Icon:   req.Icon,
		Color:  req.Color,
		UserId: &userId,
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

	list, total, err := db.CategoryList(userId, page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.Category, len(list))
	for i, item := range list {
		pb, err := item.ToPB(ctx)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = pb
	}
	return result, total, nil
}

func CategoryUpdate(ctx context.Context, userId string, req *native.CategoryUpdateReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	// CategoryGetById 已按 user_id 过滤，只能改到自己的分类
	if _, err := db.CategoryGetById(req.GetId(), userId); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	orm := &entity.CategoryORM{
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

	if err := db.CategoryDelete(req.GetId(), userId); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("category not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}
