package cmd

import (
	"jenken827.com/jenken827/money-tracker/bootstrap"
	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"jenken827.com/jenken827/money-tracker/server"
	"github.com/spf13/cobra"
)

// serverCmd 启动服务器
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "启动服务器",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServer()
	},
}

// runServer 初始化基础设施、按需创建首个账号后启动 HTTP 服务
func runServer() error {
	if err := globals.ValidateConfig(); err != nil {
		return err
	}
	globals.NormalizePath()

	bootstrap.Init()

	// users 表为空且配置了 auth.admin_username 时创建首个账号（并接管历史数据）
	services.EnsureSeedUser()

	server.Run()
	return nil
}

func init() {
	rootCmd.AddCommand(serverCmd)
}
