package api

import (
	"context"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/response"
)

// InventoryServer 库存服务（App 与 Web 页共用）
type InventoryServer struct{}

var _ = (nativeconnect.InventoryServiceHandler)((*InventoryServer)(nil))

// InventoryList 库存列表
func (s *InventoryServer) InventoryList(ctx context.Context, req *connect.Request[native.InventoryListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list, total, err := services.InventoryListView(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.InventoryListRespData{List: list, Total: &total})
}

// InventoryGet 物品详情（批次 + 流水）
func (s *InventoryServer) InventoryGet(ctx context.Context, req *connect.Request[native.InventoryGetReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventoryGetView(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventoryCreate 新建物品
func (s *InventoryServer) InventoryCreate(ctx context.Context, req *connect.Request[native.InventoryCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventoryCreateItem(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventoryUpdate 修改档案
func (s *InventoryServer) InventoryUpdate(ctx context.Context, req *connect.Request[native.InventoryUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if err := services.InventoryUpdateItem(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

// InventoryDelete 删除物品
func (s *InventoryServer) InventoryDelete(ctx context.Context, req *connect.Request[native.InventoryDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if err := services.InventoryDeleteItem(ctx, userId, req.Msg); err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(nil)
}

// InventoryConsume 消耗库存
func (s *InventoryServer) InventoryConsume(ctx context.Context, req *connect.Request[native.InventoryConsumeReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventoryConsumeById(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventoryAdjust 盘点纠偏
func (s *InventoryServer) InventoryAdjust(ctx context.Context, req *connect.Request[native.InventoryAdjustReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventoryAdjust(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventorySetLotState 批次状态（借出/归还/丢弃/送人/退役）
func (s *InventoryServer) InventorySetLotState(ctx context.Context, req *connect.Request[native.InventoryLotStateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventoryChangeLotState(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventoryMove 换位置
func (s *InventoryServer) InventoryMove(ctx context.Context, req *connect.Request[native.InventoryMoveReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventoryMoveById(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventorySetExpiry 设置到期日
func (s *InventoryServer) InventorySetExpiry(ctx context.Context, req *connect.Request[native.InventorySetExpiryReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	data, err := services.InventorySetExpiryById(ctx, userId, req.Msg)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(data)
}

// InventoryExpiring 临期列表
func (s *InventoryServer) InventoryExpiring(ctx context.Context, req *connect.Request[native.InventoryExpiringReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list, err := services.InventoryExpiringView(ctx, userId, req.Msg.GetDays())
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.InventoryExpiringRespData{List: list})
}

// InventoryVocabulary 分类/位置候选
func (s *InventoryServer) InventoryVocabulary(ctx context.Context, req *connect.Request[native.InventoryVocabularyReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	locations, categories, err := services.InventoryVocabulary(ctx, userId)
	if err != nil {
		return response.ErrResp(err)
	}
	return response.SuccessResp(&native.InventoryVocabularyRespData{
		Locations: locations, Categories: categories,
	})
}
