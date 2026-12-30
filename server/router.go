package server

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"jenken827.com/jenken827/homekeeper/api"
	"jenken827.com/jenken827/homekeeper/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/homekeeper/server/middleware"
)

var vanguardServices []*vanguard.Service = make([]*vanguard.Service, 0)

func route(mux *http.ServeMux) {
	healthRoute(mux)
	oidcRoute(mux)
	pfmBindingRoute(mux)
	userRoute(mux)
	groupRoute(mux)
	assetAccountRoute(mux)
	categoryRoute(mux)
	tagRoute(mux)
	transactionRoute(mux)
	recurringTaskRoute(mux)
	dealRoute(mux)
	receiptRoute(mux)
	inventoryRoute(mux)
	attachmentRoute(mux)
	noteRoute(mux)
	locationRoute(mux)
	agentRoute(mux)
	mcpRoute(mux)
	webRoute(mux)

	// Then create transcoder with all registered services
	transcoder, err := vanguard.NewTranscoder(vanguardServices)
	if err != nil {
		panic(err)
	}
	// Register transcoder to handle both Connect and RESTful requests
	mux.Handle("/", transcoder)
}

// healthRoute 健康检查路由
func healthRoute(mux *http.ServeMux) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
}
func newInterceptors() connect.Option {
	return connect.WithInterceptors(
		middleware.GInterceptor(),
		middleware.RateLimitInterceptor(),
		validate.NewInterceptor(),
		middleware.AuthInterceptor(),
	)
}

// UserRoute 用户服务路由（UserLogin 为公开接口，见 middleware.publicProcedures）
func userRoute(mux *http.ServeMux) {
	s := &api.UserServer{}
	path, handler := nativeconnect.NewUserServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// GroupRoute 群组（共享空间）服务路由
func groupRoute(mux *http.ServeMux) {
	s := &api.GroupServer{}
	path, handler := nativeconnect.NewGroupServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// AssetAccountRoute 资产账户服务路由
func assetAccountRoute(mux *http.ServeMux) {
	s := &api.AssetAccountServer{}
	path, handler := nativeconnect.NewAssetAccountServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// CategoryRoute 分类服务路由
func categoryRoute(mux *http.ServeMux) {
	s := &api.CategoryServer{}
	path, handler := nativeconnect.NewCategoryServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// TagRoute 标签服务路由
func tagRoute(mux *http.ServeMux) {
	s := &api.TagServer{}
	path, handler := nativeconnect.NewTagServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// TransactionRoute 交易服务路由
func transactionRoute(mux *http.ServeMux) {
	s := &api.TransactionServer{}
	path, handler := nativeconnect.NewTransactionServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// RecurringTaskRoute 周期性任务服务路由
func recurringTaskRoute(mux *http.ServeMux) {
	s := &api.RecurringTaskServer{}
	path, handler := nativeconnect.NewRecurringTaskServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// ReceiptRoute 单据服务路由
func receiptRoute(mux *http.ServeMux) {
	s := &api.ReceiptServer{}
	path, handler := nativeconnect.NewReceiptServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// InventoryRoute 库存服务路由
func inventoryRoute(mux *http.ServeMux) {
	s := &api.InventoryServer{}
	path, handler := nativeconnect.NewInventoryServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// attachmentRoute 图片附件路由
func attachmentRoute(mux *http.ServeMux) {
	s := &api.AttachmentServer{}
	path, handler := nativeconnect.NewAttachmentServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// AgentRoute AI 助手服务路由
func agentRoute(mux *http.ServeMux) {
	s := &api.AgentServer{}
	path, handler := nativeconnect.NewAgentServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// DealRoute 往来服务路由
func dealRoute(mux *http.ServeMux) {
	s := &api.DealServer{}
	path, handler := nativeconnect.NewDealServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// NoteRoute 随手记服务路由
func noteRoute(mux *http.ServeMux) {
	s := &api.NoteServer{}
	path, handler := nativeconnect.NewNoteServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}

// LocationRoute 位置轨迹服务路由
func locationRoute(mux *http.ServeMux) {
	s := &api.LocationServer{}
	path, handler := nativeconnect.NewLocationServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}
