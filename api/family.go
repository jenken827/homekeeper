package api

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/response"
)

// FamilyServer 家庭（共享空间）服务
type FamilyServer struct{}

var _ = (nativeconnect.FamilyServiceHandler)((*FamilyServer)(nil))

func (s *FamilyServer) FamilyCreate(ctx context.Context, req *connect.Request[native.FamilyCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	data, err := services.FamilyCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *FamilyServer) FamilyGet(ctx context.Context, req *connect.Request[native.FamilyGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	data, err := services.FamilyGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *FamilyServer) FamilyUpdate(ctx context.Context, req *connect.Request[native.FamilyUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.FamilyUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *FamilyServer) FamilyAddMember(ctx context.Context, req *connect.Request[native.FamilyAddMemberReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.FamilyAddMember(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	data, err := services.FamilyGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *FamilyServer) FamilyUpdateMember(ctx context.Context, req *connect.Request[native.FamilyUpdateMemberReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.FamilyUpdateMember(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	data, err := services.FamilyGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *FamilyServer) FamilyRemoveMember(ctx context.Context, req *connect.Request[native.FamilyRemoveMemberReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.FamilyRemoveMember(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	data, err := services.FamilyGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *FamilyServer) FamilyLeave(ctx context.Context, req *connect.Request[native.FamilyLeaveReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.FamilyLeave(ctx, userId); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *FamilyServer) FamilyDissolve(ctx context.Context, req *connect.Request[native.FamilyDissolveReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.FamilyDissolve(ctx, userId); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

// notLoggedIn 统一的未登录响应
func notLoggedIn() *models.Err {
	return &models.Err{E: errors.New("用户未登录"), C: native.RespCode_TOKEN_INVALID}
}
