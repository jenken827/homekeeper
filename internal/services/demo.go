package services

import (
	"context"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

func DemoCreate(ctx context.Context, req *native.DemoReq) (uint32, *models.Err) {
	orm := &native.DemoORM{
		Email: req.Email,
		Name:  req.Name,
	}
	err := db.DemoCreate(orm)
	if err != nil {
		return 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return *orm.Id, nil
}
