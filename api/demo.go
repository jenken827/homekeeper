package api

import (
	"context"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"jenken827.com/jenken827/money-tracker/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/money-tracker/server/response"
	"jenken827.com/jenken827/money-tracker/utils"
)

// DemoServer 示例服务
type DemoServer struct{}

var _ = (nativeconnect.DemoServiceHandler)((*DemoServer)(nil))

// DemoCreate 示例接口
func (d *DemoServer) DemoCreate(ctx context.Context, req *connect.Request[native.DemoReq]) (*connect.Response[native.BaseResp], error) {
	r := req.Msg
	if r.Email == nil || r.Name == nil || r.GetEmail() == "" || r.GetName() == "" {
		return response.ErrResp(&models.Err{C: native.RespCode_PARAMS_ERROR})
	}
	id, err := services.DemoCreate(ctx, r)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.DemoRespData{Id: utils.Uint32Ptr(id)})
}
