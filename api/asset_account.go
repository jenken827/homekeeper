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

// AssetAccountServer 资产账户服务
type AssetAccountServer struct{}

var _ = (nativeconnect.AssetAccountServiceHandler)((*AssetAccountServer)(nil))

func (s *AssetAccountServer) AssetAccountCreate(ctx context.Context, req *connect.Request[native.AssetAccountCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	id, err := services.AssetAccountCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.AssetAccountListRespData{
		List: []*native.AssetAccount{{Id: &id}},
	})
}

func (s *AssetAccountServer) AssetAccountList(ctx context.Context, req *connect.Request[native.AssetAccountListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	list, total, err := services.AssetAccountList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	total32 := int32(total)
	return response.SuccessResp(&native.AssetAccountListRespData{
		List:  list,
		Total: &total32,
	})
}

func (s *AssetAccountServer) AssetAccountUpdate(ctx context.Context, req *connect.Request[native.AssetAccountUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.AssetAccountUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *AssetAccountServer) AssetAccountDelete(ctx context.Context, req *connect.Request[native.AssetAccountDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.AssetAccountDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *AssetAccountServer) AssetAccountSummary(ctx context.Context, req *connect.Request[native.AssetAccountListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.AssetAccountSummary(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *AssetAccountServer) AssetAccountRecalculateBalance(ctx context.Context, req *connect.Request[native.AssetAccountListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.AssetAccountRecalculateBalance(ctx, userId); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}
