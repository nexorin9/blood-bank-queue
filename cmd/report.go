package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"blood-bank-queue/pkg/calculator"
	"blood-bank-queue/pkg/data"
	"blood-bank-queue/pkg/queue"
	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "生成完整分析报告",
	Long: `聚合所有分析结果，生成完整的输血科排队系统分析报告。

支持 JSON 和 CSV 两种输出格式。`,
	Run: RunReport,
}

var (
	reportInputDir   string
	reportOutputFile string
	reportFormat     string
)

func init() {
	rootCmd.AddCommand(reportCmd)

	reportCmd.Flags().StringVarP(&reportInputDir, "input-dir", "i", "data/", "输入数据目录路径")
	reportCmd.Flags().StringVarP(&reportOutputFile, "output-file", "o", "", "输出文件路径 (可选，默认输出到标准输出)")
	reportCmd.Flags().StringVarP(&reportFormat, "format", "f", "json", "输出格式: json 或 csv")
}

func RunReport(cmd *cobra.Command, args []string) {
	// Create report data structure
	report := &FullReport{
		Title: "输血科血液缓冲库存排队系统分析报告",
	}

	// Load arrivals data if available
	arrivalsPath := filepath.Join(reportInputDir, "sample_arrivals.json")
	if _, err := os.Stat(arrivalsPath); err == nil {
		arrivals, err := data.LoadArrivals(arrivalsPath)
		if err == nil {
			report.ArrivalsLoaded = true
			report.ArrivalCount = len(arrivals)
			report.ArrivalRate, _ = data.CalculateArrivalRate(arrivals)
		}
	}

	// Load service times data if available
	servicePath := filepath.Join(reportInputDir, "sample_service.json")
	if _, err := os.Stat(servicePath); err == nil {
		services, err := data.LoadServiceTimes(servicePath)
		if err == nil {
			report.ServicesLoaded = true
			report.ServiceCount = len(services)
			report.ServiceRate, _ = data.CalculateServiceRate(services)
		}
	}

	// Load config data if available
	configPath := filepath.Join(reportInputDir, "config.json")
	if _, err := os.Stat(configPath); err == nil {
		configData, err := data.LoadConfig(configPath)
		if err == nil {
			report.ConfigLoaded = true
			if configData.Queueing.ArrivalRateLambda > 0 {
				report.ArrivalRate = configData.Queueing.ArrivalRateLambda
			}
			if configData.Queueing.ServiceRateMu > 0 {
				report.ServiceRate = configData.Queueing.ServiceRateMu
			}
			if configData.Queueing.ServersC > 0 {
				report.Servers = configData.Queueing.ServersC
			}
		}
	}

	// Use default or config values
	if report.Servers == 0 {
		report.Servers = 3 // default
	}
	if report.ArrivalRate == 0 {
		report.ArrivalRate = 4.0 // default
	}
	if report.ServiceRate == 0 {
		report.ServiceRate = 1.0 // default
	}

	// Run queueing analysis
	mmc, err := queue.NewMMC(report.ArrivalRate, report.ServiceRate, report.Servers)
	if err == nil {
		report.QueueAnalysis = &QueueAnalysisResult{}

		if util, err := mmc.Utilization(); err == nil {
			report.QueueAnalysis.Utilization = util
		}
		if noWaitProb, err := mmc.ProbabilityNoWait(); err == nil {
			report.QueueAnalysis.ImmediateServiceProb = noWaitProb
		}
		if avgQueueLen, err := mmc.ExpectedQueueLength(); err == nil {
			report.QueueAnalysis.AvgQueueLength = avgQueueLen
		}
		if avgSysLen, err := mmc.ExpectedSystemLength(); err == nil {
			report.QueueAnalysis.AvgSystemLength = avgSysLen
		}
		if avgWait, err := mmc.ExpectedWaitTime(); err == nil {
			report.QueueAnalysis.AvgWaitTime = avgWait
		}
		if avgSysTime, err := mmc.ExpectedSystemTime(); err == nil {
			report.QueueAnalysis.AvgSystemTime = avgSysTime
		}
		if delayProb, err := mmc.DelayProbability(); err == nil {
			report.QueueAnalysis.DelayProbability = delayProb
		}
	}

	// Run buffer calculation
	cfg := &calculator.Config{
		Lambda:             report.ArrivalRate,
		Mu:                 report.ServiceRate,
		C:                  report.Servers,
		LeadTimeDays:       2,
		AvgDailyUsage:      10.0,
		TargetServiceLevel: 0.95,
		SafetyFactor:       0.3,
	}

	bufferResult, err := calculator.CalculateBuffer(cfg, nil)
	if err == nil {
		report.BufferResult = &BufferResultSimple{
			SafetyStock:      bufferResult.SafetyStock,
			OptimalInventory: bufferResult.OptimalInventory,
			StockoutProb:     bufferResult.StockoutProb,
			WasteRate:        bufferResult.WasteRate,
			ServiceLevel:     bufferResult.ServiceLevel,
			ReorderPoint:     bufferResult.ReorderPoint,
			ReorderQuantity:  bufferResult.ReorderQuantity,
		}
	}

	report.GeneratedAt = "generated"
	report.Summary = GenerateReportSummary(report)

	// Output report
	var output []byte
	var writeErr error

	switch reportFormat {
	case "csv":
		output, writeErr = ExportCSV(report)
	default: // json
		output, writeErr = ExportJSON(report)
	}

	if writeErr != nil {
		fmt.Fprintf(os.Stderr, "生成报告失败: %v\n", writeErr)
		os.Exit(1)
	}

	if reportOutputFile != "" {
		if err := os.WriteFile(reportOutputFile, output, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "写入文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("报告已保存到: %s\n", reportOutputFile)
	} else {
		fmt.Println(string(output))
	}
}

// FullReport represents the complete analysis report
type FullReport struct {
	Title          string               `json:"title"`
	ArrivalsLoaded bool                 `json:"arrivals_loaded"`
	ServicesLoaded bool                 `json:"services_loaded"`
	ConfigLoaded   bool                 `json:"config_loaded"`
	ArrivalCount   int                  `json:"arrival_count"`
	ServiceCount   int                  `json:"service_count"`
	ArrivalRate    float64              `json:"arrival_rate"`
	ServiceRate    float64              `json:"service_rate"`
	Servers        int                  `json:"servers"`
	QueueAnalysis  *QueueAnalysisResult `json:"queue_analysis,omitempty"`
	BufferResult   *BufferResultSimple  `json:"buffer_result,omitempty"`
	GeneratedAt    string               `json:"generated_at"`
	Summary        string               `json:"summary"`
}

// QueueAnalysisResult contains queueing theory analysis results
type QueueAnalysisResult struct {
	Utilization          float64 `json:"utilization"`
	ImmediateServiceProb float64 `json:"immediate_service_prob"`
	AvgQueueLength       float64 `json:"avg_queue_length"`
	AvgSystemLength      float64 `json:"avg_system_length"`
	AvgWaitTime          float64 `json:"avg_wait_time"`
	AvgSystemTime        float64 `json:"avg_system_time"`
	DelayProbability     float64 `json:"delay_probability"`
}

// BufferResultSimple contains simplified buffer calculation results
type BufferResultSimple struct {
	SafetyStock      int     `json:"safety_stock"`
	OptimalInventory int     `json:"optimal_inventory"`
	StockoutProb     float64 `json:"stockout_prob"`
	WasteRate        float64 `json:"waste_rate"`
	ServiceLevel     float64 `json:"service_level"`
	ReorderPoint     float64 `json:"reorder_point"`
	ReorderQuantity  float64 `json:"reorder_quantity"`
}

// GenerateReportSummary creates a text summary of the report
func GenerateReportSummary(r *FullReport) string {
	summary := fmt.Sprintf("本报告基于 %d 条到达记录和 %d 条服务记录分析。",
		r.ArrivalCount, r.ServiceCount)

	if r.QueueAnalysis != nil {
		summary += fmt.Sprintf(" 系统利用率 %.1f%%，延误概率 %.2f%%，平均排队长度 %.2f。",
			r.QueueAnalysis.Utilization*100,
			r.QueueAnalysis.DelayProbability*100,
			r.QueueAnalysis.AvgQueueLength)
	}

	if r.BufferResult != nil {
		summary += fmt.Sprintf(" 推荐安全库存 %d 单位，最优库存 %d 单位。",
			r.BufferResult.SafetyStock,
			r.BufferResult.OptimalInventory)
	}

	return summary
}

// ExportJSON exports the report as JSON
func ExportJSON(r *FullReport) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// ExportCSV exports the report as CSV (flattened)
func ExportCSV(r *FullReport) ([]byte, error) {
	var rows [][]string

	// Header row
	rows = append(rows, []string{"指标", "值"})

	// Basic info
	rows = append(rows, []string{"标题", r.Title})
	rows = append(rows, []string{"到达记录数", fmt.Sprintf("%d", r.ArrivalCount)})
	rows = append(rows, []string{"服务记录数", fmt.Sprintf("%d", r.ServiceCount)})
	rows = append(rows, []string{"到达率", fmt.Sprintf("%.4f", r.ArrivalRate)})
	rows = append(rows, []string{"服务率", fmt.Sprintf("%.4f", r.ServiceRate)})
	rows = append(rows, []string{"窗口数", fmt.Sprintf("%d", r.Servers)})

	// Queue analysis
	if r.QueueAnalysis != nil {
		rows = append(rows, []string{"--- 排队分析 ---", ""})
		rows = append(rows, []string{"利用率", fmt.Sprintf("%.4f", r.QueueAnalysis.Utilization)})
		rows = append(rows, []string{"立即服务概率", fmt.Sprintf("%.4f", r.QueueAnalysis.ImmediateServiceProb)})
		rows = append(rows, []string{"平均排队长度", fmt.Sprintf("%.4f", r.QueueAnalysis.AvgQueueLength)})
		rows = append(rows, []string{"平均系统长度", fmt.Sprintf("%.4f", r.QueueAnalysis.AvgSystemLength)})
		rows = append(rows, []string{"平均等待时间", fmt.Sprintf("%.4f", r.QueueAnalysis.AvgWaitTime)})
		rows = append(rows, []string{"平均系统时间", fmt.Sprintf("%.4f", r.QueueAnalysis.AvgSystemTime)})
		rows = append(rows, []string{"延误概率", fmt.Sprintf("%.4f", r.QueueAnalysis.DelayProbability)})
	}

	// Buffer result
	if r.BufferResult != nil {
		rows = append(rows, []string{"--- 缓冲库存 ---", ""})
		rows = append(rows, []string{"安全库存", fmt.Sprintf("%d", r.BufferResult.SafetyStock)})
		rows = append(rows, []string{"最优库存", fmt.Sprintf("%d", r.BufferResult.OptimalInventory)})
		rows = append(rows, []string{"缺货概率", fmt.Sprintf("%.4f", r.BufferResult.StockoutProb)})
		rows = append(rows, []string{"浪费率", fmt.Sprintf("%.4f", r.BufferResult.WasteRate)})
		rows = append(rows, []string{"服务水平", fmt.Sprintf("%.4f", r.BufferResult.ServiceLevel)})
		rows = append(rows, []string{"补货点", fmt.Sprintf("%.2f", r.BufferResult.ReorderPoint)})
		rows = append(rows, []string{"补货量", fmt.Sprintf("%.2f", r.BufferResult.ReorderQuantity)})
	}

	// Summary
	rows = append(rows, []string{"--- 摘要 ---", ""})
	rows = append(rows, []string{"摘要", r.Summary})

	var buf []byte
	for i, row := range rows {
		for j, col := range row {
			buf = append(buf, []byte(col)...)
			if j < len(row)-1 {
				buf = append(buf, ',')
			}
		}
		if i < len(rows)-1 {
			buf = append(buf, '\n')
		}
	}

	return buf, nil
}
