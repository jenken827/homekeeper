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

// BorrowLendServer 借贷记录服务
type BorrowLendServer struct{}

var _ = (nativeconnect.BorrowLendServiceHandler)((*BorrowLendServer)(nil))

func (s *BorrowLendServer) BorrowLendCreate(ctx context.Context, req *connect.Request[native.BorrowLendCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	id, err := services.BorrowLendCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.BorrowLendListRespData{
		List: []*native.BorrowLendItem{{Id: &id}},
	})
}

func (s *BorrowLendServer) BorrowLendList(ctx context.Context, req *connect.Request[native.BorrowLendListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.BorrowLendListWithData(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *BorrowLendServer) BorrowLendUpdate(ctx context.Context, req *connect.Request[native.BorrowLendUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.BorrowLendUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *BorrowLendServer) BorrowLendDelete(ctx context.Context, req *connect.Request[native.BorrowLendDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.BorrowLendDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *BorrowLendServer) BorrowLendReturn(ctx context.Context, req *connect.Request[native.BorrowLendReturnReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.BorrowLendReturn(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *BorrowLendServer) BorrowLendRepaymentList(ctx context.Context, req *connect.Request[native.BorrowLendRepaymentListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.BorrowLendRepaymentList(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *BorrowLendServer) BorrowLendRepaymentCreate(ctx context.Context, req *connect.Request[native.BorrowLendRepaymentCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.BorrowLendRepaymentCreate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *BorrowLendServer) BorrowLendRepaymentDelete(ctx context.Context, req *connect.Request[native.BorrowLendRepaymentDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	if err := services.BorrowLendRepaymentDelete(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}
