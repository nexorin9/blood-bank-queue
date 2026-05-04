package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"blood-bank-queue/pkg/config"
	"blood-bank-queue/pkg/queue"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var simulateCmd = &cobra.Command{
	Use:   "simulate",
	Short: "用模拟数据运行排队论仿真",
	Long: `根据给定的到达率、服务率和窗口数，运行 M/M/c 排队论仿真，
输出系统利用率、期望队长、等待时间、延误概率等关键指标。`,
	Run: RunSimulate,
}

var (
	simArrivalRate float64
	simServiceRate float64
	simServers     int
	simHours       float64
)

func init() {
	rootCmd.AddCommand(simulateCmd)

	simulateCmd.Flags().Float64VarP(&simArrivalRate, "arrival-rate", "a", 4.0, "到达率 (lambda)")
	simulateCmd.Flags().Float64VarP(&simServiceRate, "service-rate", "s", 1.0, "服务率 (mu)")
	simulateCmd.Flags().IntVarP(&simServers, "servers", "c", 3, "窗口数量")
	simulateCmd.Flags().Float64VarP(&simHours, "hours", "H", 8.0, "模拟时长 (小时)")

	viper.BindPFlag("arrival-rate", simulateCmd.Flags().Lookup("arrival-rate"))
	viper.BindPFlag("service-rate", simulateCmd.Flags().Lookup("service-rate"))
	viper.BindPFlag("servers", simulateCmd.Flags().Lookup("servers"))
}

func RunSimulate(cmd *cobra.Command, args []string) {
	lambda := simArrivalRate
	mu := simServiceRate
	c := simServers

	mmc, err := queue.NewMMC(lambda, mu, c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建排队模型失败: %v\n", err)
		os.Exit(1)
	}

	// Check output format from flags or config
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "" {
		outputFormat = config.GetConfig().Output.Format
	}

	OutputResults(mmc, lambda, mu, c, outputFormat)
}

type SimulateResult struct {
	Input struct {
		ArrivalRate float64 `json:"arrival_rate"`
		ServiceRate float64 `json:"service_rate"`
		Servers     int     `json:"servers"`
	} `json:"input"`
	Metrics struct {
		Utilization         float64 `json:"utilization"`
		Lq                  float64 `json:"expected_queue_length"`
		L                   float64 `json:"expected_system_length"`
		Wq                  float64 `json:"expected_wait_time"`
		W                   float64 `json:"expected_system_time"`
		ProbabilityNoWait   float64 `json:"probability_no_wait"`
		DelayProbability    float64 `json:"delay_probability"`
		BlockingProbability float64 `json:"blocking_probability"`
	} `json:"metrics"`
}

func OutputResults(mmc *queue.MMC, lambda, mu float64, c int, outputFormat string) {
	// Compute all metrics first
	rho, _ := mmc.Utilization()
	Lq, _ := mmc.ExpectedQueueLength()
	L, _ := mmc.ExpectedSystemLength()
	Wq, _ := mmc.ExpectedWaitTime()
	W, _ := mmc.ExpectedSystemTime()
	pNoWait, _ := mmc.ProbabilityNoWait()
	pDelay, _ := mmc.DelayProbability()
	threshold := c + 5
	pBlock, _ := mmc.BlockingProbability(threshold)

	// Build result struct for JSON output
	result := SimulateResult{}
	result.Input.ArrivalRate = lambda
	result.Input.ServiceRate = mu
	result.Input.Servers = c
	result.Metrics.Utilization = rho
	result.Metrics.Lq = Lq
	result.Metrics.L = L
	result.Metrics.Wq = Wq
	result.Metrics.W = W
	result.Metrics.ProbabilityNoWait = pNoWait
	result.Metrics.DelayProbability = pDelay
	result.Metrics.BlockingProbability = pBlock

	// Output based on format
	if outputFormat == "json" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "JSON序列化失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
		return
	}

	// Text format (default)
	fmt.Println("========================================")
	fmt.Println("       M/M/c 排队论仿真结果")
	fmt.Println("========================================")
	fmt.Printf("输入参数:\n")
	fmt.Printf("  到达率 λ = %.2f (申请/小时)\n", lambda)
	fmt.Printf("  服务率 μ = %.2f (服务/小时/窗口)\n", mu)
	fmt.Printf("  窗口数 c = %d\n", c)
	fmt.Println()

	if rho >= 1 {
		fmt.Printf("系统利用率: 系统不稳定 (rho >= 1)\n")
	} else {
		fmt.Printf("系统利用率 ρ = %.2f%%\n", rho*100)
	}
	fmt.Println()

	fmt.Printf("期望等待队长 Lq = %.2f 人\n", Lq)
	fmt.Printf("期望系统长度 L = %.2f 人\n", L)
	fmt.Println()

	fmt.Printf("期望等待时间 Wq = %.2f 小时\n", Wq)
	fmt.Printf("期望系统时间 W = %.2f 小时\n", W)
	fmt.Println()

	fmt.Printf("立即服务概率 (不需等待) = %.2f%%\n", pNoWait*100)
	fmt.Printf("延误概率 (需等待) = %.2f%%\n", pDelay*100)
	fmt.Println()

	fmt.Printf("队长超过 %d 的概率 = %.2f%%\n", threshold, pBlock*100)
	fmt.Println()

	// 临床解读
	fmt.Println("----------------------------------------")
	fmt.Println("临床解读:")
	fmt.Printf("  - 预计 %.0f%% 的输血申请需要等待\n", pDelay*100)
	if rho < 0.7 {
		fmt.Printf("  - 系统利用率适中 (%.0f%%)，运行平稳\n", rho*100)
	} else if rho < 0.85 {
		fmt.Printf("  - 系统利用率较高 (%.0f%%)，建议关注排队情况\n", rho*100)
	} else {
		fmt.Printf("  - 系统利用率过高 (%.0f%%)，建议增加窗口或优化流程\n", rho*100)
	}
	if Lq > 2 {
		fmt.Printf("  - 期望等待队长较高 (%.1f 人)，建议增加缓冲库存\n", Lq)
	}
	fmt.Println("========================================")
}
