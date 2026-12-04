package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/services"
)

// pfmCmd PFM 文件后端相关维护命令
var pfmCmd = &cobra.Command{
	Use:   "pfm",
	Short: "PFM 文件后端维护",
	Long: `PFM 文件后端维护。

子命令:
  migrate   把本地存量附件迁到 PFM（--purge-local 删本地副本）`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(pfmCmd)
	pfmCmd.AddCommand(pfmMigrateCmd, pfmPruneLocalCmd)
	pfmMigrateCmd.Flags().String("user", "", "用户名（必填）")
	pfmMigrateCmd.Flags().Int("limit", 0, "最多处理多少条（0 = 全部）")
	pfmMigrateCmd.Flags().Bool("purge-local", false, "入库成功后删除本地副本（默认保留）")
	pfmMigrateCmd.Flags().Bool("dry-run", false, "只统计，不修改数据")
	pfmPruneLocalCmd.Flags().String("user", "", "用户名（必填）")
	pfmPruneLocalCmd.Flags().Int("limit", 0, "最多处理多少条（0 = 全部）")
	pfmPruneLocalCmd.Flags().Bool("dry-run", false, "只统计，不删除")
}

// pfmPruneLocalCmd 删掉已进 PFM 的附件的本地副本（迁移时没加 --purge-local 的收尾）
var pfmPruneLocalCmd = &cobra.Command{
	Use:   "prune-local",
	Short: "删除已进 PFM 的附件的本地副本",
	RunE: func(cmd *cobra.Command, args []string) error {
		user, _ := cmd.Flags().GetString("user")
		if user == "" {
			return fmt.Errorf("必须指定 --user")
		}
		limit, _ := cmd.Flags().GetInt("limit")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		if err := initUserEnv(); err != nil {
			return err
		}
		u, err := db.UserGetByUsername(user)
		if err != nil || u == nil || u.Id == nil {
			return fmt.Errorf("用户 %q 不存在", user)
		}
		userID := strconv.FormatUint(uint64(*u.Id), 10)
		stats, err := services.AttachmentPruneLocal(cmd.Context(), userID, limit, dryRun)
		if err != nil {
			return err
		}
		if dryRun {
			fmt.Printf("可清理 %d 条（dry-run，未删除）\n", stats.Scanned)
			return nil
		}
		fmt.Printf("清理 %d 条本地副本（失败 %d 条）\n", stats.Purged, stats.Failed)
		return nil
	},
}

// pfmMigrateCmd 存量附件迁移：可分批、可重跑、失败不影响本地读取
var pfmMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "把本地存量附件迁到 PFM",
	RunE: func(cmd *cobra.Command, args []string) error {
		user, _ := cmd.Flags().GetString("user")
		if user == "" {
			return fmt.Errorf("必须指定 --user")
		}
		limit, _ := cmd.Flags().GetInt("limit")
		purge, _ := cmd.Flags().GetBool("purge-local")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		if err := initUserEnv(); err != nil {
			return err
		}
		u, err := db.UserGetByUsername(user)
		if err != nil || u == nil || u.Id == nil {
			return fmt.Errorf("用户 %q 不存在", user)
		}
		userID := strconv.FormatUint(uint64(*u.Id), 10)
		stats, err := services.AttachmentMigrateToPfm(cmd.Context(), userID, limit, purge, dryRun)
		if err != nil {
			return err
		}
		fmt.Printf("扫描 %d 条 / 上传 %d 条 / 清理本地 %d 条 / 失败 %d 条\n",
			stats.Scanned, stats.Uploaded, stats.Purged, stats.Failed)
		if dryRun {
			fmt.Println("（dry-run：未做任何修改）")
		}
		if stats.Failed > 0 {
			fmt.Println("失败的行保持原样，可直接重跑本命令继续")
		}
		return nil
	},
}
