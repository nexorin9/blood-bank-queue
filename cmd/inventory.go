package cmd

import (
	"fmt"
	"os"
	"sort"
	"time"

	"blood-bank-queue/pkg/inventory"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var inventoryCmd = &cobra.Command{
	Use:   "inventory",
	Short: "管理血液库存（添加、消耗、查询过期）",
	Long: `血液库存管理命令，支持以下操作：
- add: 添加血液单位到库存
- consume: 按FIFO消耗血液（优先消耗最早入库）
- list: 列出当前库存状态
- expire: 检查并标记过期血液`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var (
	invBloodType   string
	invUnits       int
	invCollectedAt string
	invValidDays   int
)

func init() {
	rootCmd.AddCommand(inventoryCmd)

	// Subcommands
	inventoryCmd.AddCommand(inventoryAddCmd)
	inventoryCmd.AddCommand(inventoryConsumeCmd)
	inventoryCmd.AddCommand(inventoryListCmd)
	inventoryCmd.AddCommand(inventoryExpireCmd)

	// Shared flags for add
	inventoryAddCmd.Flags().StringVarP(&invBloodType, "blood-type", "t", "", "血型 (如 A+, AB-, O+)")
	inventoryAddCmd.Flags().IntVarP(&invUnits, "units", "u", 1, "血液单位数")
	inventoryAddCmd.Flags().StringVarP(&invCollectedAt, "collected", "c", "", "采集日期 (YYYY-MM-DD)")
	inventoryAddCmd.Flags().IntVarP(&invValidDays, "valid-days", "d", 35, "有效期天数")

	viper.BindPFlag("blood-type", inventoryAddCmd.Flags().Lookup("blood-type"))
	viper.BindPFlag("units", inventoryAddCmd.Flags().Lookup("units"))
	viper.BindPFlag("valid-days", inventoryAddCmd.Flags().Lookup("valid-days"))
}

// Global inventory state (simplified for CLI)
var globalInventory = make(map[string]*inventory.Inventory)

func getInventoryByType(bloodTypeStr string) (*inventory.Inventory, error) {
	bt, err := inventory.ParseBloodType(bloodTypeStr)
	if err != nil {
		return nil, fmt.Errorf("无效的血型 %s: %w", bloodTypeStr, err)
	}

	key := bt.String()
	if globalInventory[key] == nil {
		globalInventory[key] = inventory.NewInventory(bt)
	}
	return globalInventory[key], nil
}

// ============ add subcommand ============
var inventoryAddCmd = &cobra.Command{
	Use:   "add",
	Short: "添加血液单位到库存",
	Run:   RunInventoryAdd,
}

func RunInventoryAdd(cmd *cobra.Command, args []string) {
	if invBloodType == "" {
		fmt.Fprintln(os.Stderr, "错误: 必须指定血型 (--blood-type)")
		os.Exit(1)
	}

	bt, err := inventory.ParseBloodType(invBloodType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无效的血型 %s: %v\n", invBloodType, err)
		os.Exit(1)
	}

	var collected time.Time
	if invCollectedAt != "" {
		collected, err = time.Parse("2006-01-02", invCollectedAt)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 无效的日期格式 %s (需要 YYYY-MM-DD)\n", invCollectedAt)
			os.Exit(1)
		}
	} else {
		collected = time.Now()
	}

	unit := inventory.NewBloodUnit(bt, collected, invValidDays, invUnits)
	inv, err := getInventoryByType(invBloodType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	inv.AddUnit(unit)

	fmt.Printf("已添加: %s 型血液 %d 单位 (采集日期: %s, 有效期: %d 天)\n",
		bt.String(), invUnits, collected.Format("2006-01-02"), invValidDays)
}

// ============ consume subcommand ============
var inventoryConsumeCmd = &cobra.Command{
	Use:   "consume",
	Short: "消耗血液（FIFO）",
	Run:   RunInventoryConsume,
}

var (
	consumeBloodType string
	consumeUnits     int
)

func init() {
	inventoryConsumeCmd.Flags().StringVarP(&consumeBloodType, "blood-type", "t", "", "血型 (如 A+, AB-, O+)")
	inventoryConsumeCmd.Flags().IntVarP(&consumeUnits, "units", "u", 1, "消耗单位数")
}

func RunInventoryConsume(cmd *cobra.Command, args []string) {
	if consumeBloodType == "" {
		fmt.Fprintln(os.Stderr, "错误: 必须指定血型 (--blood-type)")
		os.Exit(1)
	}

	inv, err := getInventoryByType(consumeBloodType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	consumed, err := inv.Consume(consumeUnits)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("已消耗: %s 型血液 %d 单位 (请求 %d 单位)\n",
		consumeBloodType, consumed, consumeUnits)
}

// ============ list subcommand ============
var inventoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出当前库存",
	Run:   RunInventoryList,
}

var listAll bool

func init() {
	inventoryListCmd.Flags().BoolVarP(&listAll, "all", "a", false, "显示所有血型库存")
}

func RunInventoryList(cmd *cobra.Command, args []string) {
	if listAll {
		if len(globalInventory) == 0 {
			fmt.Println("库存为空")
			return
		}
		fmt.Println("========================================")
		fmt.Println("       血液库存一览")
		fmt.Println("========================================")

		// Sort blood types
		types := make([]string, 0, len(globalInventory))
		for k := range globalInventory {
			types = append(types, k)
		}
		sort.Strings(types)

		for _, key := range types {
			inv := globalInventory[key]
			fmt.Printf("\n血型: %s\n", key)
			fmt.Printf("  总单位数: %d\n", inv.TotalUnits())
			fmt.Printf("  有效单位: %d\n", inv.ValidUnits())

			if inv.IsExpiringSoon(7) {
				fmt.Printf("  ⚠️  警告: 7天内有过期风险\n")
			}
			if days, found := inv.DaysUntilNextExpiry(); found {
				fmt.Printf("  下一过期: %d 天后\n", days)
			}

			// Show units detail
			fmt.Printf("  批次明细:\n")
			for _, unit := range inv.Units {
				daysLeft := int(unit.ExpiresAt.Sub(time.Now()).Hours() / 24)
				expireStr := "已过期"
				if daysLeft > 0 {
					expireStr = fmt.Sprintf("%d 天后", daysLeft)
				}
				fmt.Printf("    - %s: %d 单位 (采集: %s, 过期: %s [%s])\n",
					unit.Type.String(),
					unit.Units,
					unit.CollectedAt.Format("2006-01-02"),
					unit.ExpiresAt.Format("2006-01-02"),
					expireStr)
			}
		}
		fmt.Println("========================================")
	} else {
		if invBloodType == "" {
			fmt.Fprintln(os.Stderr, "错误: 必须指定血型 (--blood-type) 或使用 --all")
			os.Exit(1)
		}

		inv, err := getInventoryByType(invBloodType)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("%s 型血液库存:\n", invBloodType)
		fmt.Printf("  总单位数: %d\n", inv.TotalUnits())
		fmt.Printf("  有效单位: %d\n", inv.ValidUnits())

		if days, found := inv.DaysUntilNextExpiry(); found {
			fmt.Printf("  下一过期: %d 天后\n", days)
		}

		if inv.IsExpiringSoon(7) {
			fmt.Printf("  ⚠️  警告: 7天内有过期风险\n")
		}
	}
}

// ============ expire subcommand ============
var inventoryExpireCmd = &cobra.Command{
	Use:   "expire",
	Short: "检查并标记过期血液",
	Run:   RunInventoryExpire,
}

var expireBloodType string

func init() {
	inventoryExpireCmd.Flags().StringVarP(&expireBloodType, "blood-type", "t", "", "血型 (如 A+, AB-, O+)")
}

func RunInventoryExpire(cmd *cobra.Command, args []string) {
	if expireBloodType != "" {
		inv, err := getInventoryByType(expireBloodType)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}

		wasted, err := inv.Expire()
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("已处理过期血液: %s 型 %d 单位\n", expireBloodType, wasted)
	} else {
		// Expire all blood types
		totalWasted := 0
		for key, inv := range globalInventory {
			wasted, err := inv.Expire()
			if err != nil {
				continue
			}
			if wasted > 0 {
				fmt.Printf("%s 型过期: %d 单位\n", key, wasted)
			}
			totalWasted += wasted
		}
		fmt.Printf("总计处理过期血液: %d 单位\n", totalWasted)
	}
}
