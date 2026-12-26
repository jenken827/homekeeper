package api

import (
	"context"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/homekeeper/internal/services"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/response"
)

// NoteServer 随手记服务
type NoteServer struct{}

var _ = (nativeconnect.NoteServiceHandler)((*NoteServer)(nil))

func (s *NoteServer) NoteNotebookList(ctx context.Context, req *connect.Request[native.NoteNotebookListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list, total, e := services.NoteNotebookListView(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.NoteNotebookListRespData{List: list, Total: &total})
}

func (s *NoteServer) NoteNotebookCreate(ctx context.Context, req *connect.Request[native.NoteNotebookCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	id, e := services.NoteNotebookCreate(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.NoteNotebookCreateRespData{Id: &id})
}

func (s *NoteServer) NoteNotebookUpdate(ctx context.Context, req *connect.Request[native.NoteNotebookUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.NoteNotebookUpdate(ctx, userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}

func (s *NoteServer) NoteNotebookDelete(ctx context.Context, req *connect.Request[native.NoteNotebookDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.NoteNotebookDelete(ctx, userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}

func (s *NoteServer) NoteReminderList(ctx context.Context, req *connect.Request[native.NoteReminderListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list, _, e := services.NoteReminderListView(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.NoteReminderListRespData{List: list})
}

func (s *NoteServer) NoteEntryList(ctx context.Context, req *connect.Request[native.NoteEntryListReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	list, total, e := services.NoteEntryListView(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.NoteEntryListRespData{List: list, Total: &total})
}

func (s *NoteServer) NoteEntryCreate(ctx context.Context, req *connect.Request[native.NoteEntryCreateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	id, e := services.NoteEntryCreate(ctx, userId, req.Msg)
	if e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(&native.NoteEntryCreateRespData{Id: &id})
}

func (s *NoteServer) NoteEntryUpdate(ctx context.Context, req *connect.Request[native.NoteEntryUpdateReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.NoteEntryUpdate(ctx, userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}

func (s *NoteServer) NoteEntryDelete(ctx context.Context, req *connect.Request[native.NoteEntryDeleteReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.NoteEntryDelete(ctx, userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}

func (s *NoteServer) NoteEntryRestore(ctx context.Context, req *connect.Request[native.NoteEntryRestoreReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.NoteEntryRestore(ctx, userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}

func (s *NoteServer) NoteEntryPurge(ctx context.Context, req *connect.Request[native.NoteEntryPurgeReq]) (*connect.Response[native.BaseResp], error) {
	userId := getUserId(ctx)
	if userId == "" {
		return response.ErrResp(noUserErr())
	}
	if e := services.NoteEntryPurge(ctx, userId, req.Msg); e != nil {
		return response.ErrResp(e)
	}
	return response.SuccessResp(nil)
}
