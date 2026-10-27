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

func TagCreate(ctx context.Context, userId string, req *native.TagCreateReq) (*native.Tag, *models.Err) {
	if req.Name == nil || req.GetName() == "" {
		return nil, &models.Err{E: errors.New("name is required"), C: native.RespCode_PARAMS_ERROR}
	}

	// 检查是否已存在
	existing, err := db.TagGetByName(req.GetName(), userId)
	if err == nil && existing != nil {
		pb, _ := existing.ToPB(ctx)
		return pb, nil
	}

	orm := &entity.TagORM{
		Name:       req.Name,
		Color:      req.Color,
		UserId:     &userId,
		UsageCount: func() *uint32 { u := uint32(0); return &u }(),
	}
	if err := db.TagCreate(orm); err != nil {
		// 并发下可能撞上 (user_id, name) 部分唯一索引：回查一次，按「同名标签复用」处理
		if existing, e := db.TagGetByName(req.GetName(), userId); e == nil && existing != nil {
			pb, _ := existing.ToPB(ctx)
			return pb, nil
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	pb, _ := orm.ToPB(ctx)
	return pb, nil
}

func TagList(ctx context.Context, userId string, req *native.TagListReq) ([]*native.Tag, int64, *models.Err) {
	page := 1
	pageSize := 100
	if req.Page != nil && req.PageSize != nil {
		page = int(req.GetPage())
		pageSize = int(req.GetPageSize())
	}

	list, total, err := db.TagList(userId, req.GetKeyword(), page, pageSize)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	result := make([]*native.Tag, len(list))
	for i, item := range list {
		pb, err := item.ToPB(ctx)
		if err != nil {
			return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
		}
		result[i] = pb
	}
	return result, total, nil
}

func TagDelete(ctx context.Context, userId string, req *native.TagDeleteReq) *models.Err {
	if req.Id == nil || *req.Id == 0 {
		return &models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR}
	}

	_, err := db.TagGetById(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: errors.New("tag not found"), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	if err := db.TagDelete(req.GetId(), userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}
