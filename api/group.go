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

// GroupServer 群组（共享空间）服务
type GroupServer struct{}

var _ = (nativeconnect.GroupServiceHandler)((*GroupServer)(nil))

func (s *GroupServer) GroupCreate(ctx context.Context, req *connect.Request[native.GroupCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	data, err := services.GroupCreate(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *GroupServer) GroupGet(ctx context.Context, req *connect.Request[native.GroupGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	data, err := services.GroupGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *GroupServer) GroupUpdate(ctx context.Context, req *connect.Request[native.GroupUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.GroupUpdate(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *GroupServer) GroupAddMember(ctx context.Context, req *connect.Request[native.GroupAddMemberReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.GroupAddMember(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	data, err := services.GroupGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *GroupServer) GroupUpdateMember(ctx context.Context, req *connect.Request[native.GroupUpdateMemberReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.GroupUpdateMember(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	data, err := services.GroupGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *GroupServer) GroupRemoveMember(ctx context.Context, req *connect.Request[native.GroupRemoveMemberReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.GroupRemoveMember(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	data, err := services.GroupGet(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

func (s *GroupServer) GroupLeave(ctx context.Context, req *connect.Request[native.GroupLeaveReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.GroupLeave(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

func (s *GroupServer) GroupDissolve(ctx context.Context, req *connect.Request[native.GroupDissolveReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(notLoggedIn())
	}
	if err := services.GroupDissolve(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

// notLoggedIn 统一的未登录响应
func notLoggedIn() *models.Err {
	return &models.Err{E: errors.New("用户未登录"), C: native.RespCode_TOKEN_INVALID}
}
