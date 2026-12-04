package api

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/response"
)

// AttachmentServer 图片附件服务
type AttachmentServer struct{}

var _ = (nativeconnect.AttachmentServiceHandler)((*AttachmentServer)(nil))

// AttachmentGet 取图片字节（App 用 Image.memory 渲染，Web 也一样）
func (s *AttachmentServer) AttachmentGet(ctx context.Context, req *connect.Request[native.AttachmentGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if req.Msg.GetId() == 0 {
		return response.ErrResp(&models.Err{E: errors.New("缺少图片 id"), C: native.RespCode_PARAMS_ERROR})
	}
	start := time.Now()
	data, mime, e := services.AttachmentLoad(ctx, userId, req.Msg.GetId(), req.Msg.GetThumb())
	if e != nil {
		return response.ErrResp(e)
	}
	// 一行一个请求：排查「图片加载慢」时能直接看出是哪一步慢、传了多少字节
	llog.L().Infof("attachment served id=%d thumb=%v bytes=%d read=%v",
		req.Msg.GetId(), req.Msg.GetThumb(), len(data), time.Since(start))
	return response.SuccessResp(&native.AttachmentGetRespData{Data: data, Mime: &mime})
}

// AttachmentCreate 手动上传图片（可同时挂到流水 / 物品）
func (s *AttachmentServer) AttachmentCreate(ctx context.Context, req *connect.Request[native.AttachmentCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	id, e := services.AttachmentCreate(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.AttachmentCreateRespData{Id: &id})
}

// AttachmentLink 把已有图片挂到流水 / 物品
func (s *AttachmentServer) AttachmentLink(ctx context.Context, req *connect.Request[native.AttachmentLinkReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.AttachmentLink(userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}
