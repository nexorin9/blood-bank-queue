package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"blood-bank-queue/pkg/config"
)

var (
	configPath string
	cfg        *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "blood-bank-queue",
	Short: "输血科血液缓冲库存排队论计算器",
	Long: `用M/M/c排队论模拟输血申请到达与血液发放服务，
输入历史输血数据，输出排队队长分布、手术延误概率和最优缓冲库存建议。

支持功能：
- 排队论仿真 (simulate)
- 血液库存管理 (inventory)
- 缓冲库存计算 (buffer)
- 敏感性分析 (sensitivity)
- 数据生成与验证 (data)`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		setupLogger()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "config file path (default: ./config.yaml or ~/.blood-bank-queue/config.yaml)")
	rootCmd.PersistentFlags().Float64("arrival-rate", 0, "arrival rate (patients/hour)")
	rootCmd.PersistentFlags().Float64("service-rate", 0, "service rate (patients/hour/server)")
	rootCmd.PersistentFlags().Int("servers", 0, "number of service windows")
	rootCmd.PersistentFlags().Int("validity-days", 0, "blood validity days")
	rootCmd.PersistentFlags().Float64("safety-factor", 0, "safety factor for buffer calculation")
	rootCmd.PersistentFlags().Float64("service-level", 0, "target service level (0-1)")
	rootCmd.PersistentFlags().Int("monte-carlo-runs", 0, "Monte Carlo simulation runs")
	rootCmd.PersistentFlags().String("log-level", "", "log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringP("output", "o", "", "output format (text, json, table)")
	rootCmd.PersistentFlags().Bool("visual", false, "enable ASCII visualization")
	rootCmd.PersistentFlags().Bool("progress", false, "show progress bar")
}

func initConfig() {
	var err error
	cfg, err = config.LoadConfig(configPath)
	if err != nil {
		// If config file doesn't exist, that's okay - use defaults
		if !strings.Contains(err.Error(), "config file not found") {
			fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
		}
		// Create empty config with defaults
		cfg, _ = config.LoadConfig("")
	}

	// Merge command line flags
	arrivalRate, _ := rootCmd.Flags().GetFloat64("arrival-rate")
	serviceRate, _ := rootCmd.Flags().GetFloat64("service-rate")
	servers, _ := rootCmd.Flags().GetInt("servers")
	validityDays, _ := rootCmd.Flags().GetInt("validity-days")
	safetyFactor, _ := rootCmd.Flags().GetFloat64("safety-factor")
	serviceLevel, _ := rootCmd.Flags().GetFloat64("service-level")
	monteCarloRuns, _ := rootCmd.Flags().GetInt("monte-carlo-runs")
	logLevel, _ := rootCmd.Flags().GetString("log-level")
	outputFormat, _ := rootCmd.Flags().GetString("output")
	visual, _ := rootCmd.Flags().GetBool("visual")
	progress, _ := rootCmd.Flags().GetBool("progress")

	cfg = config.MergeFlags(cfg, arrivalRate, serviceRate, servers, validityDays,
		safetyFactor, serviceLevel, monteCarloRuns, logLevel, outputFormat, visual, progress)
}

func setupLogger() {
	level := slog.LevelInfo
	switch cfg.Log.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if cfg.Log.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(handler))
}
