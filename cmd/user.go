package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"jenken827.com/jenken827/money-tracker/bootstrap"
	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/internal/services"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// userCmd 本地用户管理
var userCmd = &cobra.Command{
	Use:   "user",
	Short: "本地用户管理",
	Long: `本地用户管理（注册接口已关闭，账号只能通过命令行创建）。

子命令:
  add <用户名>             创建用户（交互输入密码；首个用户会自动接管历史数据）
  reset-password <用户名>  重置密码（不需要旧密码）
  delete <用户名>          删除用户（--force 允许删除最后一个用户）`,
	// 无子命令时显示帮助
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(userCmd)
	userCmd.AddCommand(userAddCmd, userResetPasswordCmd, userDeleteCmd)
	userDeleteCmd.Flags().Bool("force", false, "允许删除最后一个用户")
}

// initUserEnv 用户管理命令的最小初始化（配置 + 日志 + 数据库）
func initUserEnv() error {
	if err := globals.ValidateConfig(); err != nil {
		return err
	}
	globals.NormalizePath()
	bootstrap.Init()
	return nil
}

// stdinReader 非终端（管道）输入时的共享读取器：
// 必须复用同一个 reader，否则 bufio 预读缓冲会吞掉后续行
var stdinReader *bufio.Reader

// promptPassword 交互式输入密码（终端不回显）；管道输入时降级为普通行读取
func promptPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		// 非终端环境（管道输入）降级为普通行读取
		if stdinReader == nil {
			stdinReader = bufio.NewReader(os.Stdin)
		}
		line, rerr := stdinReader.ReadString('\n')
		if rerr != nil {
			return "", fmt.Errorf("读取密码失败: %w", rerr)
		}
		return strings.TrimSpace(line), nil
	}
	return string(pw), nil
}

// readPasswordTwice 两次输入密码并校验一致性与长度
func readPasswordTwice() (string, error) {
	pw1, err := promptPassword("密码: ")
	if err != nil {
		return "", err
	}
	if len(pw1) < 6 {
		return "", fmt.Errorf("密码长度至少 6 位")
	}
	pw2, err := promptPassword("再次输入密码: ")
	if err != nil {
		return "", err
	}
	if pw1 != pw2 {
		return "", fmt.Errorf("两次输入的密码不一致")
	}
	return pw1, nil
}

// derefStr 安全解引用 string 指针（ORM 字段均为可选字段）
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// derefUint32 安全解引用 uint32 指针
func derefUint32(v *uint32) uint32 {
	if v == nil {
		return 0
	}
	return *v
}

var userAddCmd = &cobra.Command{
	Use:   "add <用户名>",
	Short: "创建用户（交互输入密码）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}

		username := strings.TrimSpace(args[0])
		password, err := readPasswordTwice()
		if err != nil {
			return err
		}

		user, adopted, e := services.UserCreate(username, password, "")
		if e != nil {
			return e.E
		}

		fmt.Printf("✅ 用户 %s 创建成功，id=%d\n", derefStr(user.Username), derefUint32(user.Id))
		if adopted > 0 {
			fmt.Printf("📦 已接管历史数据 %d 行（原 Casdoor 账号遗留数据）\n", adopted)
		}
		return nil
	},
}

var userResetPasswordCmd = &cobra.Command{
	Use:   "reset-password <用户名>",
	Short: "重置密码（不需要旧密码）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}

		username := strings.TrimSpace(args[0])
		password, err := readPasswordTwice()
		if err != nil {
			return err
		}

		if e := services.UserResetPassword(username, password); e != nil {
			return e.E
		}
		fmt.Printf("✅ 用户 %s 密码已重置\n", username)
		return nil
	},
}

var userDeleteCmd = &cobra.Command{
	Use:   "delete <用户名>",
	Short: "删除用户并清理其全部业务数据",
	Long: `删除用户，并硬删除其全部业务数据（交易/账户/分类/标签/周期任务/借贷/标签关联），不可恢复。

系统预设分类（user_id 为空）不受影响；删除最后一个用户需加 --force。`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}

		username := strings.TrimSpace(args[0])
		force, _ := cmd.Flags().GetBool("force")

		user, counts, e := services.UserDelete(username, force)
		if e != nil {
			return e.E
		}

		fmt.Printf("✅ 用户 %s 已删除，id=%d\n", derefStr(user.Username), derefUint32(user.Id))

		var total int64
		for _, name := range []string{
			"transactions", "asset_accounts", "categories", "tags",
			"recurring_tasks", "deal_entries", "deal_settlements", "deal_allocations",
			"transaction_tags", "recurring_task_tags",
		} {
			if n := counts[name]; n > 0 {
				fmt.Printf("   - %-24s %d 行\n", name, n)
				total += n
			}
		}
		fmt.Printf("🧹 已清理该用户的业务数据，共 %d 行（不可恢复）\n", total)
		return nil
	},
}
