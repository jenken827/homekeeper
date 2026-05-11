package server

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"jenken827.com/jenken827/money-tracker/api"
	"jenken827.com/jenken827/money-tracker/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/money-tracker/server/middleware"
)

var vanguardServices []*vanguard.Service = make([]*vanguard.Service, 0)

func route(mux *http.ServeMux) {
	healthRoute(mux)
	assetAccountRoute(mux)
	categoryRoute(mux)
	tagRoute(mux)
	transactionRoute(mux)
	recurringTaskRoute(mux)
	borrowLendRoute(mux)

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

// BorrowLendRoute 借贷记录服务路由
func borrowLendRoute(mux *http.ServeMux) {
	s := &api.BorrowLendServer{}
	path, handler := nativeconnect.NewBorrowLendServiceHandler(s, newInterceptors())
	mux.Handle(path, handler)
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}
