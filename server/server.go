package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/cors"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/pfm"
	"jenken827.com/jenken827/homekeeper/internal/services"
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
	// 服务重启后恢复未完成的 PFM 授权轮询
	pfm.ResumePending()

	// 启动周期性任务调度器
	startRecurringTaskScheduler()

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

// startRecurringTaskScheduler 启动周期性任务定时调度器，每分钟检查一次到期任务
func startRecurringTaskScheduler() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		// 启动时立即执行一次
		ctx := context.Background()
		services.AutoRunRecurringTasks(ctx)

		for range ticker.C {
			services.AutoRunRecurringTasks(ctx)
		}
	}()
	fmt.Println("Recurring task scheduler started (checking every 1 minute)")
}
