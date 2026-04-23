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

// TagServer 标签服务
type TagServer struct{}

var _ = (nativeconnect.TagServiceHandler)((*TagServer)(nil))

func (s *TagServer) TagCreate(ctx context.Context, req *connect.Request[native.TagCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	tag, err := services.TagCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(tag)
}

func (s *TagServer) TagList(ctx context.Context, req *connect.Request[native.TagListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	list, total, err := services.TagList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	total32 := int32(total)
	return response.SuccessResp(&native.TagListRespData{
		List:  list,
		Total: &total32,
	})
}

func (s *TagServer) TagDelete(ctx context.Context, req *connect.Request[native.TagDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.TagDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}
