// Package cmd 定义 homekeeper 命令行入口
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"jenken827.com/jenken827/homekeeper/globals"
)

// rootCmd 根命令
//
// 不带子命令时等同于 `server`，兼容部署脚本里直接 `./homekeeper -d ./data` 的启动方式。
var rootCmd = &cobra.Command{
	Use:   "homekeeper",
	Short: "生活管家（homekeeper）服务端：记账、库存与日常事务",
	Long: `生活管家（homekeeper）服务端：家庭记账、物品库存与日常事务。

子命令:
  server                   启动服务器（不带子命令时的默认行为）
  user add <用户名>         创建用户
  user reset-password <用户名>  重置密码
  user delete <用户名>      删除用户
  pfm migrate --user <用户名>  把存量附件迁到 PFM
  version                  显示版本信息`,
	Version:      globals.Version,
	SilenceUsage: true,
	// 错误统一由 Execute 打印，避免 cobra 重复输出
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServer()
	},
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&globals.DataDir, "dir", "d", "", "数据目录")
	rootCmd.PersistentFlags().StringVarP(&globals.ConfigPath, "config", "c", "", "配置文件路径（默认 <数据目录>/config.yaml）")
	rootCmd.SetVersionTemplate("homekeeper version {{.Version}}\n")
}
