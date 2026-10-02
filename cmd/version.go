package cmd

import (
	"fmt"

	"jenken827.com/jenken827/money-tracker/globals"
	"github.com/spf13/cobra"
)

// versionCmd 显示版本信息（版本号由 dev.sh 通过 -ldflags -X 注入）
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		version := globals.Version
		if version == "" {
			version = "unknown（编译时未注入版本号）"
		}
		fmt.Printf("money-tracker version: %s\n", version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
