package api

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"jenken827.com/jenken827/money-tracker/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/money-tracker/server/response"
)

// CategoryServer 分类服务
type CategoryServer struct{}

var _ = (nativeconnect.CategoryServiceHandler)((*CategoryServer)(nil))

func (s *CategoryServer) CategoryCreate(ctx context.Context, req *connect.Request[native.CategoryCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	id, err := services.CategoryCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.CategoryListRespData{
		List: []*native.Category{{Id: &id}},
	})
}

func (s *CategoryServer) CategoryList(ctx context.Context, req *connect.Request[native.CategoryListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	list, total, err := services.CategoryList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	total32 := int32(total)
	return response.SuccessResp(&native.CategoryListRespData{
		List:  list,
		Total: &total32,
	})
}

func (s *CategoryServer) CategoryUpdate(ctx context.Context, req *connect.Request[native.CategoryUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.CategoryUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *CategoryServer) CategoryDelete(ctx context.Context, req *connect.Request[native.CategoryDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.CategoryDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}
