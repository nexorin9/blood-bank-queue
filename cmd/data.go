package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"blood-bank-queue/pkg/config"
	"blood-bank-queue/pkg/data"
	"blood-bank-queue/pkg/progress"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var dataCmd = &cobra.Command{
	Use:   "data",
	Short: "数据管理（生成模拟数据、验证数据、统计摘要）",
	Long: `数据管理命令：
- generate: 生成模拟输血数据
- validate: 验证数据文件格式
- stats: 输出数据统计摘要`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			cmd.Help()
			os.Exit(0)
		}
	},
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "生成模拟输血数据",
	Long: `生成模拟输血申请数据、服务时间记录、库存配置等测试数据。
默认生成到 data/ 目录下。`,
	Run: RunDataGenerate,
}

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "验证数据文件格式",
	Long: `验证 JSON 数据文件的格式和完整性。
支持 arrivals、service、inventory、config 等数据文件。`,
	Run: RunDataValidate,
}

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "输出数据统计摘要",
	Long: `从历史数据计算并输出统计摘要：
- 到达率 (lambda)
- 服务率 (mu)
- 各血型请求分布
- 急缓程度分布`,
	Run: RunDataStats,
}

var (
	dataDir       string
	generateCount int
	validateFile  string
	dataOutput    string
)

func init() {
	rootCmd.AddCommand(dataCmd)
	dataCmd.AddCommand(generateCmd)
	dataCmd.AddCommand(validateCmd)
	dataCmd.AddCommand(statsCmd)

	// generate flags
	generateCmd.Flags().StringVarP(&dataDir, "data-dir", "d", "data", "数据文件目录")
	generateCmd.Flags().IntVarP(&generateCount, "count", "n", 50, "生成的记录数")

	// validate flags
	validateCmd.Flags().StringVarP(&validateFile, "file", "f", "", "要验证的数据文件路径")

	// stats flags
	statsCmd.Flags().StringVarP(&dataDir, "data-dir", "d", "data", "数据文件目录")
	statsCmd.Flags().StringVarP(&dataOutput, "output", "o", "", "输出格式: text 或 json")
}

// RunDataGenerate generates mock blood bank data
func RunDataGenerate(cmd *cobra.Command, args []string) {
	// Ensure data directory exists
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建数据目录失败: %v\n", err)
		os.Exit(1)
	}

	// Show progress if enabled
	showProgress := config.GetConfig().Progress
	var bar *progress.Bar
	if showProgress {
		bar = progress.NewBar(4, 40, "生成数据")
	}

	generator := data.NewSampleGenerator(42) // fixed seed for reproducibility

	if err := generator.GenerateSampleDataFiles(dataDir); err != nil {
		if bar != nil {
			bar.Set(0)
		}
		fmt.Fprintf(os.Stderr, "生成模拟数据失败: %v\n", err)
		os.Exit(1)
	}

	if bar != nil {
		bar.Set(4)
	}

	fmt.Printf("成功生成模拟数据到 %s/\n", dataDir)
	fmt.Println("生成的文件:")
	fmt.Println("  - sample_arrivals_generated.json (输血申请记录)")
	fmt.Println("  - sample_service_generated.json (服务时间记录)")
	fmt.Println("  - sample_inventory_generated.json (库存数据)")
	fmt.Println("  - config_generated.json (系统配置)")
}

// RunDataValidate validates data file format
func RunDataValidate(cmd *cobra.Command, args []string) {
	filePath := validateFile
	if filePath == "" {
		fmt.Fprintln(os.Stderr, "错误: 请指定要验证的文件 (--file)")
		cmd.Help()
		os.Exit(1)
	}

	// Detect file type from name
	var fileType string
	baseName := filepath.Base(filePath)
	if strings.Contains(baseName, "arrival") {
		fileType = "arrivals"
	} else if strings.Contains(baseName, "service") {
		fileType = "service"
	} else if strings.Contains(baseName, "inventory") {
		fileType = "inventory"
	} else if strings.Contains(baseName, "config") {
		fileType = "config"
	} else {
		fmt.Fprintf(os.Stderr, "错误: 无法从文件名 %s 判断文件类型\n", baseName)
		fmt.Println("请在文件名中包含: arrival, service, inventory, 或 config")
		os.Exit(1)
	}

	fmt.Printf("验证文件: %s (类型: %s)\n", filePath, fileType)

	var err error
	switch fileType {
	case "arrivals":
		_, err = data.LoadArrivals(filePath)
	case "service":
		_, err = data.LoadServiceTimes(filePath)
	case "inventory":
		_, err = data.LoadInventory(filePath)
	case "config":
		_, err = data.LoadConfig(filePath)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "验证失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("验证通过: 文件格式正确")
}

// RunDataStats outputs data statistics summary
func RunDataStats(cmd *cobra.Command, args []string) {
	arrivalsFile := filepath.Join(dataDir, "sample_arrivals.json")
	serviceFile := filepath.Join(dataDir, "sample_service.json")
	configFile := filepath.Join(dataDir, "config.json")

	// Try generated files first
	if _, err := os.Stat(filepath.Join(dataDir, "sample_arrivals_generated.json")); err == nil {
		arrivalsFile = filepath.Join(dataDir, "sample_arrivals_generated.json")
	}
	if _, err := os.Stat(filepath.Join(dataDir, "sample_service_generated.json")); err == nil {
		serviceFile = filepath.Join(dataDir, "sample_service_generated.json")
	}
	if _, err := os.Stat(filepath.Join(dataDir, "config_generated.json")); err == nil {
		configFile = filepath.Join(dataDir, "config_generated.json")
	}

	// Show progress if enabled
	showProgress := config.GetConfig().Progress
	var spinner *progress.Spinner
	if showProgress {
		spinner = progress.NewSpinner("加载数据中...")
		spinner.Start()
	}

	arrivals, err := data.LoadArrivals(arrivalsFile)
	if err != nil {
		if spinner != nil {
			spinner.Stop()
		}
		fmt.Fprintf(os.Stderr, "加载到达记录失败: %v\n", err)
		os.Exit(1)
	}

	services, err := data.LoadServiceTimes(serviceFile)
	if err != nil {
		if spinner != nil {
			spinner.Stop()
		}
		fmt.Fprintf(os.Stderr, "加载服务记录失败: %v\n", err)
		os.Exit(1)
	}

	if spinner != nil {
		spinner.SetMessage("计算统计中...")
	}

	lambda, err := data.CalculateArrivalRate(arrivals)
	if err != nil {
		if spinner != nil {
			spinner.Stop()
		}
		fmt.Fprintf(os.Stderr, "计算到达率失败: %v\n", err)
		os.Exit(1)
	}

	mu, err := data.CalculateServiceRate(services)
	if err != nil {
		if spinner != nil {
			spinner.Stop()
		}
		fmt.Fprintf(os.Stderr, "计算服务率失败: %v\n", err)
		os.Exit(1)
	}

	// Blood type distribution
	bloodTypeCount := make(map[string]int)
	for _, a := range arrivals {
		bloodTypeCount[a.BloodType]++
	}

	// Urgency distribution
	urgencyCount := make(map[string]int)
	for _, a := range arrivals {
		urgencyCount[a.Urgency]++
	}

	// Department distribution
	deptCount := make(map[string]int)
	for _, a := range arrivals {
		deptCount[a.Department]++
	}

	if spinner != nil {
		spinner.Stop()
	}

	// Check output format
	outputFormat, _ := cmd.Flags().GetString("output")
	if outputFormat == "" {
		outputFormat = config.GetConfig().Output.Format
	}

	// Build stats data for JSON output
	statsData := map[string]interface{}{
		"arrival_count":   len(arrivals),
		"service_count":   len(services),
		"arrival_rate":    lambda,
		"service_rate":    mu,
		"blood_type_dist": bloodTypeCount,
		"urgency_dist":    urgencyCount,
		"department_dist": deptCount,
	}

	if outputFormat == "json" {
		dataBytes, err := json.MarshalIndent(statsData, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "JSON序列化失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(dataBytes))
		return
	}

	// Text format (default)
	fmt.Println("========================================")
	fmt.Println("         数据统计摘要")
	fmt.Println("========================================")
	fmt.Printf("到达记录数: %d\n", len(arrivals))
	fmt.Printf("服务记录数: %d\n", len(services))
	fmt.Println()
	fmt.Printf("到达率 λ = %.2f (申请/天)\n", lambda)
	fmt.Printf("服务率 μ = %.2f (服务/小时/窗口)\n", mu)
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("血型分布:")
	for _, bt := range []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"} {
		count := bloodTypeCount[bt]
		pct := float64(count) / float64(len(arrivals)) * 100
		fmt.Printf("  %s: %d (%.1f%%)\n", bt, count, pct)
	}
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("急缓程度分布:")
	for _, ur := range []string{"emergency", "urgent", "normal"} {
		count := urgencyCount[ur]
		pct := float64(count) / float64(len(arrivals)) * 100
		fmt.Printf("  %s: %d (%.1f%%)\n", ur, count, pct)
	}
	fmt.Println()

	fmt.Println("----------------------------------------")
	fmt.Println("科室分布 (Top 5):")
	// Find top departments
	type deptStat struct {
		name  string
		count int
	}
	var deptStats []deptStat
	for name, count := range deptCount {
		deptStats = append(deptStats, deptStat{name, count})
	}
	// Simple sort by count (bubble sort for small slice)
	for i := 0; i < len(deptStats)-1; i++ {
		for j := i + 1; j < len(deptStats); j++ {
			if deptStats[j].count > deptStats[i].count {
				deptStats[i], deptStats[j] = deptStats[j], deptStats[i]
			}
		}
	}
	top5 := deptStats
	if len(top5) > 5 {
		top5 = top5[:5]
	}
	for _, ds := range top5 {
		pct := float64(ds.count) / float64(len(arrivals)) * 100
		fmt.Printf("  %s: %d (%.1f%%)\n", ds.name, ds.count, pct)
	}
	fmt.Println("========================================")
}
