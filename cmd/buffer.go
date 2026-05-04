package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"blood-bank-queue/pkg/calculator"
	"blood-bank-queue/pkg/config"
	"blood-bank-queue/pkg/data"
	"blood-bank-queue/pkg/inventory"
	"blood-bank-queue/pkg/progress"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var bufferCmd = &cobra.Command{
	Use:   "buffer",
	Short: "计算最优缓冲库存建议",
	Long: `整合排队论与血液有效期管理，计算最优缓冲库存建议。

输入排队论参数（到达率、服务率、窗口数）和当前库存，
输出安全库存、最优库存、缺货概率、浪费率等服务水平指标。`,
	Run: RunBuffer,
}

var (
	bufferLambda        float64
	bufferMu            float64
	bufferServers       int
	bufferInventoryFile string
	bufferOutput        string
)

func init() {
	rootCmd.AddCommand(bufferCmd)

	bufferCmd.Flags().Float64VarP(&bufferLambda, "lambda", "l", 4.0, "到达率 (申请/小时)")
	bufferCmd.Flags().Float64VarP(&bufferMu, "mu", "m", 1.0, "服务率 (服务/小时/窗口)")
	bufferCmd.Flags().IntVarP(&bufferServers, "servers", "c", 3, "服务窗口数量")
	bufferCmd.Flags().StringVarP(&bufferInventoryFile, "inventory-file", "i", "", "库存数据文件 (JSON格式)")
	bufferCmd.Flags().StringVarP(&bufferOutput, "output", "o", "", "输出文件路径 (可选)")

	viper.BindPFlag("buffer.lambda", bufferCmd.Flags().Lookup("lambda"))
	viper.BindPFlag("buffer.mu", bufferCmd.Flags().Lookup("mu"))
	viper.BindPFlag("buffer.servers", bufferCmd.Flags().Lookup("servers"))
	viper.BindPFlag("buffer.inventory-file", bufferCmd.Flags().Lookup("inventory-file"))
	viper.BindPFlag("buffer.output", bufferCmd.Flags().Lookup("output"))
}

func RunBuffer(cmd *cobra.Command, args []string) {
	// Create buffer config
	cfg := &calculator.Config{
		Lambda:             bufferLambda,
		Mu:                 bufferMu,
		C:                  bufferServers,
		LeadTimeDays:       2,
		AvgDailyUsage:      10.0,
		TargetServiceLevel: 0.95,
		SafetyFactor:       0.3,
	}

	var inv *inventory.Inventory

	// Load inventory if file provided
	if bufferInventoryFile != "" {
		loadedInv, err := data.LoadInventory(bufferInventoryFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "加载库存文件失败: %v\n", err)
			os.Exit(1)
		}
		inv = loadedInv
	}

	// Check output format from flags or config
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "" {
		outputFormat = config.GetConfig().Output.Format
	}

	// Show progress indicator for Monte Carlo simulation
	showProgress := config.GetConfig().Progress
	var spinner *progress.Spinner
	if showProgress {
		spinner = progress.NewSpinner("计算缓冲库存中...")
		spinner.Start()
	}

	// Calculate buffer
	result, err := calculator.CalculateBuffer(cfg, inv)
	if err != nil {
		if spinner != nil {
			spinner.Stop()
		}
		fmt.Fprintf(os.Stderr, "缓冲库存计算失败: %v\n", err)
		os.Exit(1)
	}

	if spinner != nil {
		spinner.Stop()
	}

	// Output results
	OutputBufferReport(result, cfg, outputFormat)

	// Write to file if output path specified
	if bufferOutput != "" {
		if err := writeBufferToFile(bufferOutput, result); err != nil {
			fmt.Fprintf(os.Stderr, "写入输出文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\n结果已保存到: %s\n", bufferOutput)
	}
}

func OutputBufferReport(result *calculator.BufferResult, cfg *calculator.Config, outputFormat string) {
	// Check if JSON output requested
	if outputFormat == "json" {
		// Build a map for JSON marshaling
		jsonResult := map[string]interface{}{
			"input": map[string]interface{}{
				"arrival_rate":         cfg.Lambda,
				"service_rate":         cfg.Mu,
				"servers":              cfg.C,
				"target_service_level": cfg.TargetServiceLevel,
			},
			"queue_metrics": map[string]interface{}{
				"delay_probability": result.DelayProb,
				"avg_queue_length":  result.AvgQueueLength,
				"avg_wait_time":     result.AvgWaitTime,
			},
			"inventory_metrics": map[string]interface{}{
				"safety_stock":      result.SafetyStock,
				"optimal_inventory": result.OptimalInventory,
				"stockout_prob":     result.StockoutProb,
				"waste_rate":        result.WasteRate,
				"service_level":     result.ServiceLevel,
			},
			"replenishment": map[string]interface{}{
				"reorder_point":    result.ReorderPoint,
				"reorder_quantity": result.ReorderQuantity,
			},
			"recommendations": result.Recommendations,
		}
		data, err := json.MarshalIndent(jsonResult, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "JSON序列化失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
		return
	}

	// Text format (default)
	fmt.Println("========================================")
	fmt.Println("       缓冲库存计算报告")
	fmt.Println("========================================")
	fmt.Printf("输入参数:\n")
	fmt.Printf("  到达率 λ = %.2f (申请/小时)\n", cfg.Lambda)
	fmt.Printf("  服务率 μ = %.2f (服务/小时/窗口)\n", cfg.Mu)
	fmt.Printf("  窗口数 c = %d\n", cfg.C)
	fmt.Printf("  目标服务水平 = %.0f%%\n", cfg.TargetServiceLevel*100)
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("排队系统指标:")
	fmt.Printf("  延误概率 = %.2f%%\n", result.DelayProb*100)
	fmt.Printf("  平均排队长度 = %.2f 人\n", result.AvgQueueLength)
	fmt.Printf("  平均等待时间 = %.2f 小时\n", result.AvgWaitTime)
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("库存指标:")
	fmt.Printf("  安全库存 = %d 单位\n", result.SafetyStock)
	fmt.Printf("  最优库存 = %d 单位\n", result.OptimalInventory)
	fmt.Printf("  缺货概率 = %.2f%%\n", result.StockoutProb*100)
	fmt.Printf("  浪费率 = %.2f%%\n", result.WasteRate)
	fmt.Printf("  服务水平 = %.2f%%\n", result.ServiceLevel*100)
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("补货建议:")
	fmt.Printf("  补货点 = %.1f 单位\n", result.ReorderPoint)
	fmt.Printf("  补货量 = %.1f 单位\n", result.ReorderQuantity)
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("优化建议:")
	for _, rec := range result.Recommendations {
		fmt.Printf("  %s\n", rec)
	}
	fmt.Println("========================================")
}

func writeBufferToFile(filename string, result *calculator.BufferResult) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	// Simple JSON output
	fmt.Fprintln(f, "{")
	fmt.Fprintf(f, "  \"safety_stock\": %d,\n", result.SafetyStock)
	fmt.Fprintf(f, "  \"optimal_inventory\": %d,\n", result.OptimalInventory)
	fmt.Fprintf(f, "  \"stockout_prob\": %.4f,\n", result.StockoutProb)
	fmt.Fprintf(f, "  \"waste_rate\": %.4f,\n", result.WasteRate)
	fmt.Fprintf(f, "  \"service_level\": %.4f,\n", result.ServiceLevel)
	fmt.Fprintf(f, "  \"reorder_point\": %.2f,\n", result.ReorderPoint)
	fmt.Fprintf(f, "  \"reorder_quantity\": %.2f,\n", result.ReorderQuantity)
	fmt.Fprintf(f, "  \"delay_prob\": %.4f,\n", result.DelayProb)
	fmt.Fprintf(f, "  \"avg_queue_length\": %.2f,\n", result.AvgQueueLength)
	fmt.Fprintf(f, "  \"avg_wait_time\": %.2f,\n", result.AvgWaitTime)

	fmt.Fprintln(f, "  \"recommendations\": [")
	for i, rec := range result.Recommendations {
		if i > 0 {
			fmt.Fprintln(f, ",")
		}
		fmt.Fprintf(f, "    \"%s\"", rec)
	}
	fmt.Fprintln(f, "")
	fmt.Fprintln(f, "  ]")
	fmt.Fprintln(f, "}")

	return nil
}
