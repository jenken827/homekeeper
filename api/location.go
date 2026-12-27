package api

import (
	"context"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/response"
)

// LocationServer 位置轨迹服务
type LocationServer struct{}

var _ = (nativeconnect.LocationServiceHandler)((*LocationServer)(nil))

func (s *LocationServer) LocationPointUpload(ctx context.Context, req *connect.Request[native.LocationPointUploadReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	accepted, skipped, e := services.LocationPointUpload(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.LocationPointUploadRespData{
		Accepted: &accepted,
		Skipped:  &skipped,
	})
}

func (s *LocationServer) LocationPointList(ctx context.Context, req *connect.Request[native.LocationPointListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list, total, e := services.LocationPointListView(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.LocationPointListRespData{
		List:  list,
		Total: &total,
	})
}

func (s *LocationServer) LocationPointGeocode(ctx context.Context, req *connect.Request[native.LocationPointGeocodeReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, e := services.LocationPointGeocode(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(data)
}
