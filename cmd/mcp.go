package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/mcp"
)

// mcpCmd MCP 令牌与工具管理
var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP 服务管理",
	Long: `MCP 服务管理（给 AI 客户端用的接口）。

子命令:
  token add --user <id> --name <名字> [--write]   签发令牌（明文只显示这一次）
  token list [--user <id>]                        列出令牌
  token revoke <id>                               撤销令牌
  tools                                           列出已注册的工具`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

var mcpTokenCmd = &cobra.Command{
	Use:   "token",
	Short: "令牌管理",
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

var mcpTokenAddCmd = &cobra.Command{
	Use:   "add",
	Short: "签发令牌",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}
		userID, _ := cmd.Flags().GetUint32("user")
		name, _ := cmd.Flags().GetString("name")
		write, _ := cmd.Flags().GetBool("write")
		read, _ := cmd.Flags().GetBool("read")

		if userID == 0 {
			return fmt.Errorf("--user 必填（用户 ID，可用 `money-tracker user list` 查）")
		}
		if _, err := db.UserGetById(userID); err != nil {
			return fmt.Errorf("用户 %d 不存在: %w", userID, err)
		}
		if name == "" {
			name = "default"
		}

		plain, row, err := db.McpTokenCreate(name, userID, read, write)
		if err != nil {
			return err
		}
		fmt.Printf("令牌已创建（明文只显示这一次，请立刻保存）：\n\n  %s\n\n", plain)
		fmt.Printf("id=%d name=%s user=%d read=%v write=%v\n", row.Id, row.Name, row.UserId, row.AllowRead, row.AllowWrite)
		cfg := config.GetConfig()
		fmt.Printf("\n客户端配置示例（HTTP）：\n")
		fmt.Printf("  URL:    http://%s:%d%s\n", cfg.Schema.Addr, cfg.Schema.Port, mcp.EndpointPath())
		fmt.Printf("  Header: Authorization: Bearer <上面的令牌>\n")
		return nil
	},
}

var mcpTokenListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出令牌",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}
		userID, _ := cmd.Flags().GetUint32("user")
		rows, err := db.McpTokenList(userID)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			fmt.Println("没有令牌")
			return nil
		}
		fmt.Printf("%-6s %-20s %-6s %-6s %-6s %-6s %s\n", "ID", "NAME", "USER", "READ", "WRITE", "REVOKED", "LAST_USED")
		for _, row := range rows {
			revoked := "-"
			if row.RevokedAt != nil {
				revoked = "yes"
			}
			lastUsed := "-"
			if row.LastUsedAt != nil {
				lastUsed = row.LastUsedAt.Format("2006-01-02 15:04")
			}
			fmt.Printf("%-6d %-20s %-6d %-6v %-6v %-6s %s\n", row.Id, row.Name, row.UserId, row.AllowRead, row.AllowWrite, revoked, lastUsed)
		}
		return nil
	},
}

var mcpTokenRevokeCmd = &cobra.Command{
	Use:   "revoke <id>",
	Short: "撤销令牌",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}
		id, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			return fmt.Errorf("id 不合法: %s", args[0])
		}
		if err := db.McpTokenRevoke(uint32(id)); err != nil {
			return err
		}
		fmt.Printf("令牌 %d 已撤销\n", id)
		return nil
	},
}

var mcpToolsCmd = &cobra.Command{
	Use:   "tools",
	Short: "列出已注册的 MCP 工具",
	RunE: func(cmd *cobra.Command, args []string) error {
		srv := mcp.NewServer(mcp.Settings{CallTimeout: 30e9, TokenPerMin: 120})
		for _, tool := range srv.DescribeTools() {
			fmt.Printf("%-18v readonly=%v\n", tool["name"], tool["annotations"].(map[string]any)["readOnlyHint"])
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(mcpCmd)
	mcpCmd.AddCommand(mcpTokenCmd, mcpToolsCmd)
	mcpTokenCmd.AddCommand(mcpTokenAddCmd, mcpTokenListCmd, mcpTokenRevokeCmd)

	mcpTokenAddCmd.Flags().Uint32("user", 0, "用户 ID")
	mcpTokenAddCmd.Flags().String("name", "default", "令牌名字（客户端标识）")
	mcpTokenAddCmd.Flags().Bool("read", true, "允许读工具")
	mcpTokenAddCmd.Flags().Bool("write", false, "允许写工具")
	mcpTokenListCmd.Flags().Uint32("user", 0, "只看某个用户的令牌（0 = 全部）")
}
