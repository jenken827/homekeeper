package server

import (
	"fmt"
	"net/http"

	"jenken827.com/jenken827/money-tracker/internal/config"
	"github.com/rs/cors"
)

// Run 启动服务
func Run() {
	mux := http.NewServeMux()
	p := new(http.Protocols)

	p.SetHTTP1(true)

	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)

	cc := config.GetConfig().Cors
	// 创建 CORS 配置
	c := cors.New(cors.Options{
		AllowedOrigins: cc.AllowOrigins,
		AllowedMethods: cc.AllowMethods,
		AllowedHeaders: cc.AllowHeaders,
	})

	// 将 CORS 中间件包装到处理器上
	handlerWithCors := c.Handler(mux)

	route(mux)

	schema := config.GetConfig().Schema
	s := http.Server{
		Addr:      fmt.Sprintf("%s:%d", schema.Addr, schema.Port),
		Handler:   handlerWithCors,
		Protocols: p,
	}
	fmt.Println("Starting server on localhost:", schema.Port, "...")
	if err := s.ListenAndServe(); err != nil {
		panic(err)
	}
}
