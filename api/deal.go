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

// DealServer 往来服务（借贷 / 垫付报销 / 先用后付）
type DealServer struct{}

var _ = (nativeconnect.DealServiceHandler)((*DealServer)(nil))

func (s *DealServer) DealEntryCreate(ctx context.Context, req *connect.Request[native.DealEntryCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	id, err := services.DealEntryCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.DealEntryListRespData{
		List: []*native.DealEntryItem{{Id: &id}},
	})
}

func (s *DealServer) DealEntryList(ctx context.Context, req *connect.Request[native.DealEntryListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.DealEntryList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *DealServer) DealEntryGroupList(ctx context.Context, req *connect.Request[native.DealEntryGroupListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.DealEntryGroupList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *DealServer) DealEntryUpdate(ctx context.Context, req *connect.Request[native.DealEntryUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.DealEntryUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *DealServer) DealEntryDelete(ctx context.Context, req *connect.Request[native.DealEntryDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.DealEntryDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *DealServer) DealSettlementCreate(ctx context.Context, req *connect.Request[native.DealSettlementCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.DealSettlementCreate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *DealServer) DealSettlementList(ctx context.Context, req *connect.Request[native.DealSettlementListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.DealSettlementList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *DealServer) DealSettlementDelete(ctx context.Context, req *connect.Request[native.DealSettlementDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.DealSettlementDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *DealServer) DealSummary(ctx context.Context, req *connect.Request[native.DealSummaryReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.DealSummary(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}
