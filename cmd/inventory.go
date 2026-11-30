package cmd

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"jenken827.com/jenken827/money-tracker/internal/services"
)

// inventoryCmd 库存在终端里看一眼（App 还没有库存页，先给个能看的入口）
var inventoryCmd = &cobra.Command{
	Use:   "inventory",
	Short: "查看库存",
	Long: `查看库存（服务端命令行）。

子命令:
  list [--user 1] [--all]        列出库存（默认只看还有货的）
  expiring [--days 7] [--user 1] 列出临期物品`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

var inventoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出库存",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}
		userID, _ := cmd.Flags().GetUint32("user")
		showAll, _ := cmd.Flags().GetBool("all")
		userId := fmt.Sprint(userID)

		rows, e := services.InventorySearch(context.Background(), userId, "", "", !showAll)
		if e != nil {
			return e.E
		}
		if len(rows) == 0 {
			fmt.Println("库存是空的")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "名称\t数量\t单位\t位置\t最早到期\t剩余天数")
		for _, row := range rows {
			expires := row.SoonestExpiry
			days := "-"
			if expires == "" {
				expires = "-"
			} else {
				days = fmt.Sprintf("%d", row.ExpiresInDays)
			}
			location := row.Location
			if location == "" {
				location = "-"
			}
			fmt.Fprintf(w, "%s\t%.2f\t%s\t%s\t%s\t%s\n",
				row.Name, row.Qty, row.BaseUnit, location, expires, days)
		}
		return w.Flush()
	},
}

var inventoryExpiringCmd = &cobra.Command{
	Use:   "expiring",
	Short: "列出临期物品",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := initUserEnv(); err != nil {
			return err
		}
		userID, _ := cmd.Flags().GetUint32("user")
		days, _ := cmd.Flags().GetInt("days")
		userId := fmt.Sprint(userID)

		rows, e := services.InventoryExpiring(context.Background(), userId, days)
		if e != nil {
			return e.E
		}
		if len(rows) == 0 {
			fmt.Printf("%d 天内没有到期的东西\n", days)
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "名称\t数量\t单位\t到期日\t剩余天数\t位置")
		for _, row := range rows {
			location := row.Location
			if location == "" {
				location = "-"
			}
			fmt.Fprintf(w, "%s\t%.2f\t%s\t%s\t%d\t%s\n",
				row.Name, row.Qty, row.BaseUnit, row.SoonestExpiry, row.ExpiresInDays, location)
		}
		return w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(inventoryCmd)
	inventoryCmd.AddCommand(inventoryListCmd, inventoryExpiringCmd)

	inventoryListCmd.Flags().Uint32("user", 1, "用户 ID")
	inventoryListCmd.Flags().Bool("all", false, "包含已用完的物品")
	inventoryExpiringCmd.Flags().Uint32("user", 1, "用户 ID")
	inventoryExpiringCmd.Flags().Int("days", 7, "天数窗口")
}
