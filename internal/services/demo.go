package services

import (
	"context"

	"jenken827.com/jenken827/project-name/internal/db"
	"jenken827.com/jenken827/project-name/internal/models"
	"jenken827.com/jenken827/project-name/proto/gen/native"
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
