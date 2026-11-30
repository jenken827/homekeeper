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

// ReceiptServer 单据服务
type ReceiptServer struct{}

var _ = (nativeconnect.ReceiptServiceHandler)((*ReceiptServer)(nil))

// ReceiptList 分页列单据
func (s *ReceiptServer) ReceiptList(ctx context.Context, req *connect.Request[native.ReceiptListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	list, total, err := services.ReceiptList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	totalInt32 := int32(total)
	return response.SuccessResp(&native.ReceiptListRespData{List: list, Total: &totalInt32})
}

// ReceiptGet 单据详情
func (s *ReceiptServer) ReceiptGet(ctx context.Context, req *connect.Request[native.ReceiptGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.ReceiptGet(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// ReceiptConfirm 确认草稿，生成交易
func (s *ReceiptServer) ReceiptConfirm(ctx context.Context, req *connect.Request[native.ReceiptConfirmReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.ReceiptConfirm(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// ReceiptDelete 删除草稿
func (s *ReceiptServer) ReceiptDelete(ctx context.Context, req *connect.Request[native.ReceiptDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.ReceiptDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}
