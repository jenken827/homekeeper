package server

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"jenken827.com/jenken827/project-name/api"
	"jenken827.com/jenken827/project-name/proto/gen/native/nativeconnect"
	"jenken827.com/jenken827/project-name/server/middleware"
)

var vanguardServices []*vanguard.Service = make([]*vanguard.Service, 0)

func route(mux *http.ServeMux) {

	demoRoute(mux)

	// Then create transcoder with all registered services
	transcoder, err := vanguard.NewTranscoder(vanguardServices)
	if err != nil {
		panic(err)
	}
	// Register transcoder to handle both Connect and RESTful requests
	mux.Handle("/", transcoder)
}

// DemoRoute demo服务路由
func demoRoute(mux *http.ServeMux) {
	nav := &api.DemoServer{}
	path, handler := nativeconnect.NewDemoServiceHandler(
		nav,
		// Validation via Protovalidate is almost always recommended
		connect.WithInterceptors(middleware.GInterceptor(), middleware.RateLimitInterceptor(), validate.NewInterceptor(), middleware.AuthInterceptor()),
	)

	// 1. 注册 Connect RPC handler
	mux.Handle(path, handler)

	// 2. 创建 Vanguard Service 用于 RESTful 支持
	service := vanguard.NewService(path, handler)
	vanguardServices = append(vanguardServices, service)
}
