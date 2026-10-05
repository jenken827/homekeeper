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

// TransactionServer 交易服务
type TransactionServer struct{}

var _ = (nativeconnect.TransactionServiceHandler)((*TransactionServer)(nil))

func (s *TransactionServer) TransactionCreate(ctx context.Context, req *connect.Request[native.TransactionCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	id, err := services.TransactionCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.TransactionListRespData{
		List: []*native.TransactionItem{{Id: &id}},
	})
}

func (s *TransactionServer) TransactionUpdate(ctx context.Context, req *connect.Request[native.TransactionUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.TransactionUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *TransactionServer) TransactionDelete(ctx context.Context, req *connect.Request[native.TransactionDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.TransactionDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *TransactionServer) TransactionGet(ctx context.Context, req *connect.Request[native.TransactionGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	item, err := services.TransactionGet(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(item)
}

func (s *TransactionServer) TransactionList(ctx context.Context, req *connect.Request[native.TransactionListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	list, total, err := services.TransactionList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	total32 := int32(total)
	return response.SuccessResp(&native.TransactionListRespData{
		List:  list,
		Total: &total32,
	})
}

func (s *TransactionServer) TransactionSummary(ctx context.Context, req *connect.Request[native.TransactionSummaryReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.TransactionSummary(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *TransactionServer) TransactionCategoryStats(ctx context.Context, req *connect.Request[native.TransactionCategoryStatsReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.TransactionCategoryStats(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.TransactionCategoryStatsRespData{List: data})
}

func (s *TransactionServer) TransactionAssetAccountStats(ctx context.Context, req *connect.Request[native.TransactionAssetAccountStatsReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.TransactionAssetAccountStats(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.TransactionAssetAccountStatsRespData{List: data})
}

func (s *TransactionServer) TransactionTagStats(ctx context.Context, req *connect.Request[native.TransactionTagStatsReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.TransactionTagStats(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.TransactionTagStatsRespData{List: data})
}

func (s *TransactionServer) TransactionStatsBatch(ctx context.Context, req *connect.Request[native.TransactionStatsBatchReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.TransactionStatsBatch(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *TransactionServer) TransactionTrend(ctx context.Context, req *connect.Request[native.TransactionTrendReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.TransactionTrend(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}
