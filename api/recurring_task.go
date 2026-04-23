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

// RecurringTaskServer 周期性任务服务
type RecurringTaskServer struct{}

var _ = (nativeconnect.RecurringTaskServiceHandler)((*RecurringTaskServer)(nil))

func (s *RecurringTaskServer) RecurringTaskCreate(ctx context.Context, req *connect.Request[native.RecurringTaskCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	id, err := services.RecurringTaskCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.RecurringTaskListRespData{
		List: []*native.RecurringTask{{Id: &id}},
	})
}

func (s *RecurringTaskServer) RecurringTaskList(ctx context.Context, req *connect.Request[native.RecurringTaskListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	list, total, err := services.RecurringTaskList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	total32 := int32(total)
	return response.SuccessResp(&native.RecurringTaskListRespData{
		List:  list,
		Total: &total32,
	})
}

func (s *RecurringTaskServer) RecurringTaskUpdate(ctx context.Context, req *connect.Request[native.RecurringTaskUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.RecurringTaskUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *RecurringTaskServer) RecurringTaskDelete(ctx context.Context, req *connect.Request[native.RecurringTaskDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.RecurringTaskDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *RecurringTaskServer) RecurringTaskToggle(ctx context.Context, req *connect.Request[native.RecurringTaskToggleReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.RecurringTaskToggle(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *RecurringTaskServer) RecurringTaskRunNow(ctx context.Context, req *connect.Request[native.RecurringTaskDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if req.Msg.Id == nil || *req.Msg.Id == 0 {
		return response.ErrResp(&models.Err{E: errors.New("id is required"), C: native.RespCode_PARAMS_ERROR})
	}
	if err := services.RunRecurringTaskNow(ctx, userId, req.Msg.GetId()); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}
