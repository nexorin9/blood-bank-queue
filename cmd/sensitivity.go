package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"blood-bank-queue/pkg/config"
	"blood-bank-queue/pkg/progress"
	"blood-bank-queue/pkg/queue"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var sensitivityCmd = &cobra.Command{
	Use:   "sensitivity",
	Short: "参数敏感性分析",
	Long: `对到达率、服务率和窗口数进行敏感性分析，
展示参数变化对排队论结果的影响，找出最优窗口配置。`,
	Run: RunSensitivity,
}

var (
	sensLambdaMin     float64
	sensLambdaMax     float64
	sensLambdaStep    float64
	sensMu            float64
	sensServersMin    int
	sensServersMax    int
	sensCostPerWait   float64 // 单位等待成本
	sensCostPerServer float64 // 单位窗口成本
)

func init() {
	rootCmd.AddCommand(sensitivityCmd)

	sensitivityCmd.Flags().Float64VarP(&sensLambdaMin, "lambda-min", "l", 2.0, "最小到达率")
	sensitivityCmd.Flags().Float64VarP(&sensLambdaMax, "lambda-max", "L", 6.0, "最大到达率")
	sensitivityCmd.Flags().Float64VarP(&sensLambdaStep, "lambda-step", "d", 1.0, "到达率步长")
	sensitivityCmd.Flags().Float64VarP(&sensMu, "mu", "m", 1.0, "服务率 (mu)")
	sensitivityCmd.Flags().IntVarP(&sensServersMin, "servers-min", "c", 2, "最小窗口数")
	sensitivityCmd.Flags().IntVarP(&sensServersMax, "servers-max", "C", 6, "最大窗口数")
	sensitivityCmd.Flags().Float64VarP(&sensCostPerWait, "cost-wait", "w", 100.0, "单位等待成本 (元/人)")
	sensitivityCmd.Flags().Float64VarP(&sensCostPerServer, "cost-server", "s", 500.0, "单位窗口成本 (元/小时)")

	viper.BindPFlag("lambda-min", sensitivityCmd.Flags().Lookup("lambda-min"))
	viper.BindPFlag("lambda-max", sensitivityCmd.Flags().Lookup("lambda-max"))
	viper.BindPFlag("lambda-step", sensitivityCmd.Flags().Lookup("lambda-step"))
	viper.BindPFlag("mu", sensitivityCmd.Flags().Lookup("mu"))
	viper.BindPFlag("servers-min", sensitivityCmd.Flags().Lookup("servers-min"))
	viper.BindPFlag("servers-max", sensitivityCmd.Flags().Lookup("servers-max"))
}

type SensitivityResult struct {
	Lambda      float64 `json:"lambda"`
	Servers     int     `json:"servers"`
	Utilization float64 `json:"utilization"`
	Lq          float64 `json:"expected_queue_length"`
	Wq          float64 `json:"expected_wait_time"`
	DelayProb   float64 `json:"delay_probability"`
	TotalCost   float64 `json:"total_cost"`
}

func RunSensitivity(cmd *cobra.Command, args []string) {
	mu := sensMu
	serverRange := sensServersMax - sensServersMin + 1

	// Check output format from flags or config
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "" {
		outputFormat = config.GetConfig().Output.Format
	}

	// 计算总行数（用于进度）
	lambdaSteps := int((sensLambdaMax - sensLambdaMin) / sensLambdaStep)
	if sensLambdaMax-sensLambdaMin < sensLambdaStep {
		lambdaSteps = 1
	}
	totalRows := lambdaSteps * serverRange

	fmt.Println("开始敏感性分析...")
	fmt.Printf("到达率范围: %.1f - %.1f (步长: %.1f)\n", sensLambdaMin, sensLambdaMax, sensLambdaStep)
	fmt.Printf("窗口数范围: %d - %d\n", sensServersMin, sensServersMax)
	fmt.Printf("服务率 μ = %.1f\n", mu)
	fmt.Println()

	// Create progress bar if enabled
	showProgress := config.GetConfig().Progress
	var bar *progress.Bar
	if showProgress {
		bar = progress.NewBar(totalRows, 40, "分析进度")
	}

	results := make([]SensitivityResult, 0, totalRows)
	optimalByLambda := make(map[float64]SensitivityResult)

	for lambda := sensLambdaMin; lambda <= sensLambdaMax+0.001; lambda += sensLambdaStep {
		if lambda > sensLambdaMax {
			lambda = sensLambdaMax // 确保不超出上限
		}

		bestCost := 1e30
		var bestResult SensitivityResult

		for c := sensServersMin; c <= sensServersMax; c++ {
			mmc, err := queue.NewMMC(lambda, mu, c)
			if err != nil {
				continue
			}

			rho, _ := mmc.Utilization()
			Lq, _ := mmc.ExpectedQueueLength()
			Wq, _ := mmc.ExpectedWaitTime()
			pDelay, _ := mmc.DelayProbability()

			// 计算总成本：窗口成本 + 等待成本
			// 等待成本 = 期望等待人数 * 单位等待成本 * 时间
			waitCost := Lq * sensCostPerWait
			serverCost := float64(c) * sensCostPerServer
			totalCost := waitCost + serverCost

			result := SensitivityResult{
				Lambda:      lambda,
				Servers:     c,
				Utilization: rho,
				Lq:          Lq,
				Wq:          Wq,
				DelayProb:   pDelay,
				TotalCost:   totalCost,
			}
			results = append(results, result)

			if totalCost < bestCost {
				bestCost = totalCost
				bestResult = result
			}

			// Update progress bar
			if bar != nil {
				bar.Increment()
			}
		}

		optimalByLambda[lambda] = bestResult
	}

	// Output based on format
	if outputFormat == "json" {
		jsonOutput := map[string]interface{}{
			"sensitivity_results": results,
			"optimal_config":      optimalByLambda,
		}
		data, err := json.MarshalIndent(jsonOutput, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "JSON序列化失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
		return
	}

	// Text format (default)
	// 输出敏感性分析表
	OutputSensitivityTable(results)

	// 输出最优窗口建议
	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("       最优窗口数建议 (成本最低)")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Printf("%-10s %-8s %-10s %-10s %-10s %-10s\n",
		"到达率λ", "窗口数c", "利用率ρ", "等待队长Lq", "延误概率", "总成本")
	fmt.Println(strings.Repeat("-", 68))

	for lambda := sensLambdaMin; lambda <= sensLambdaMax+0.001; lambda += sensLambdaStep {
		if lambda > sensLambdaMax {
			lambda = sensLambdaMax
		}
		r := optimalByLambda[lambda]
		fmt.Printf("%-10.1f %-8d %-10.1f%% %-10.2f %-10.1f%% %-10.2f\n",
			r.Lambda, r.Servers, r.Utilization*100, r.Lq, r.DelayProb*100, r.TotalCost)
	}

	fmt.Println()
	FindOptimalServers(results)
}

func OutputSensitivityTable(results []SensitivityResult) {
	fmt.Println("========================================")
	fmt.Println("       敏感性分析结果表")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Printf("%-10s %-8s %-10s %-10s %-10s %-10s\n",
		"到达率λ", "窗口数c", "利用率ρ", "等待队长Lq", "延误概率", "总成本")
	fmt.Println(strings.Repeat("-", 68))

	for _, r := range results {
		fmt.Printf("%-10.1f %-8d %-10.1f%% %-10.2f %-10.1f%% %-10.2f\n",
			r.Lambda, r.Servers, r.Utilization*100, r.Lq, r.DelayProb*100, r.TotalCost)
	}
}

func FindOptimalServers(results []SensitivityResult) {
	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("       最优窗口数分析")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Printf("成本参数: 单位等待成本 = %.0f 元, 单位窗口成本 = %.0f 元/小时\n", sensCostPerWait, sensCostPerServer)
	fmt.Println()

	// 按到达率分组，找出每个到达率的最优窗口数
	lambdaGroups := make(map[float64][]SensitivityResult)
	for _, r := range results {
		lambdaGroups[r.Lambda] = append(lambdaGroups[r.Lambda], r)
	}

	fmt.Println("各到达率下的最优窗口配置:")
	fmt.Println()

	for lambda, group := range lambdaGroups {
		best := group[0]
		for _, r := range group {
			if r.TotalCost < best.TotalCost {
				best = r
			}
		}
		utilizationDesc := "低"
		if best.Utilization > 0.85 {
			utilizationDesc = "过高"
		} else if best.Utilization > 0.7 {
			utilizationDesc = "较高"
		} else if best.Utilization > 0.5 {
			utilizationDesc = "适中"
		}

		fmt.Printf("  λ=%.1f: 最优 c=%d (利用率 %.0f%%, %s)\n",
			lambda, best.Servers, best.Utilization*100, utilizationDesc)
	}

	fmt.Println()
	fmt.Println("建议:")
	// 计算平均最优窗口数
	sumServers := 0
	count := 0
	for _, r := range results {
		if r.Utilization < 0.9 && r.Utilization > 0.5 {
			sumServers += r.Servers
			count++
		}
	}
	if count > 0 {
		avgServers := float64(sumServers) / float64(count)
		fmt.Printf("  - 综合考虑，建议配置 %.0f-%.0f 个窗口\n", avgServers-1, avgServers+1)
	}
	fmt.Printf("  - 到达率波动大时，建议按最大到达率配置窗口数\n")
	fmt.Printf("  - 可使用 --cost-wait 和 --cost-server 调整成本参数\n")
}