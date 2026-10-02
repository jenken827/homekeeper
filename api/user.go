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

// UserServer 用户服务
type UserServer struct{}

var _ = (nativeconnect.UserServiceHandler)((*UserServer)(nil))

// UserLogin 登录（无需鉴权）
func (s *UserServer) UserLogin(ctx context.Context, req *connect.Request[native.UserLoginReq]) (*connect.Response[native.BaseResp], error) {
	data, err := services.UserLogin(ctx, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// UserProfile 当前用户资料
func (s *UserServer) UserProfile(ctx context.Context, req *connect.Request[native.UserProfileReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.UserProfile(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// UserChangePassword 修改密码
func (s *UserServer) UserChangePassword(ctx context.Context, req *connect.Request[native.UserChangePasswordReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(&models.Err{E: errors.New("no user"), C: native.RespCode_TOKEN_INVALID})
	}
	data, err := services.UserChangePassword(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}
