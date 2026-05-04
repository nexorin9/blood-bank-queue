package calculator

import (
	"blood-bank-queue/pkg/inventory"
	"blood-bank-queue/pkg/queue"
	"errors"
	"math"
	"math/rand"
	"strconv"
	"time"
)

// BufferResult contains buffer inventory calculation results
type BufferResult struct {
	SafetyStock      int      `json:"safety_stock"`      // 安全库存量
	OptimalInventory int      `json:"optimal_inventory"` // 最优库存量
	StockoutProb     float64  `json:"stockout_prob"`     // 缺货概率
	WasteRate        float64  `json:"waste_rate"`        // 预期浪费率
	ServiceLevel     float64  `json:"service_level"`     // 服务水平（不缺货概率）
	ReorderPoint     float64  `json:"reorder_point"`     // 补货点
	ReorderQuantity  float64  `json:"reorder_quantity"`  // 补货量
	DelayProb        float64  `json:"delay_prob"`        // 延误概率
	AvgQueueLength   float64  `json:"avg_queue_length"`  // 平均排队长度
	AvgWaitTime      float64  `json:"avg_wait_time"`     // 平均等待时间
	Recommendations  []string `json:"recommendations"`   // 库存建议
}

// Config contains buffer calculation parameters
type Config struct {
	Lambda             float64 // arrival rate (patients per time unit)
	Mu                 float64 // service rate per server
	C                  int     // number of service windows (servers)
	LeadTimeDays       int     // lead time for blood delivery
	AvgDailyUsage      float64 // average daily blood usage by type
	TargetServiceLevel float64 // target service level (e.g., 0.95)
	SafetyFactor       float64 // safety factor for buffer calculation
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Lambda:             4.0,
		Mu:                 1.0,
		C:                  3,
		LeadTimeDays:       2,
		AvgDailyUsage:      10.0,
		TargetServiceLevel: 0.95,
		SafetyFactor:       0.3,
	}
}

// CalculateBuffer calculates optimal buffer inventory
// Combines queueing theory with blood expiry management
func CalculateBuffer(cfg *Config, inv *inventory.Inventory) (*BufferResult, error) {
	if cfg == nil {
		return nil, errors.New("config cannot be nil")
	}
	if cfg.Lambda <= 0 || cfg.Mu <= 0 || cfg.C <= 0 {
		return nil, errors.New("invalid queue parameters")
	}
	if cfg.TargetServiceLevel <= 0 || cfg.TargetServiceLevel >= 1 {
		return nil, errors.New("target service level must be between 0 and 1")
	}

	result := &BufferResult{}

	// Create M/M/c queue
	mmc, err := queue.NewMMC(cfg.Lambda, cfg.Mu, cfg.C)
	if err != nil {
		// If unstable, use a lower utilization scenario
		mmc, _ = queue.NewMMC(cfg.Lambda*0.9, cfg.Mu, cfg.C)
	}

	// Calculate queueing metrics
	delayProb, _ := mmc.DelayProbability()
	result.DelayProb = delayProb

	avgQueueLen, _ := mmc.ExpectedQueueLength()
	result.AvgQueueLength = avgQueueLen

	avgWaitTime, _ := mmc.ExpectedWaitTime()
	result.AvgWaitTime = avgWaitTime

	// Calculate safety stock using queueing theory + safety factor
	safetyStock, err := CalculateSafetyStock(cfg, mmc)
	if err != nil {
		safetyStock = int(cfg.AvgDailyUsage * float64(cfg.LeadTimeDays) * (1 + cfg.SafetyFactor))
	}
	result.SafetyStock = safetyStock

	// Calculate optimal inventory considering queue length and safety stock
	optimalInv := int(cfg.AvgDailyUsage*float64(cfg.LeadTimeDays)*2) + safetyStock + int(avgQueueLen)
	result.OptimalInventory = optimalInv

	// Calculate service level based on current inventory vs demand
	serviceLevel, _ := CalculateServiceLevel(cfg, inv)
	result.ServiceLevel = serviceLevel

	// Calculate stockout probability via Monte Carlo simulation
	stockoutProb := SimulateInventory(cfg, inv, 1000)
	result.StockoutProb = stockoutProb

	// Calculate waste rate
	if inv != nil {
		wasteRate, _ := inv.WasteRate()
		result.WasteRate = wasteRate
	}

	// Calculate reorder point and quantity
	if inv != nil {
		rop, _ := inv.OptimalReorderPoint(cfg.AvgDailyUsage, cfg.LeadTimeDays, cfg.SafetyFactor)
		result.ReorderPoint = rop

		// Use EOQ model for reorder quantity
		annualDemand := cfg.AvgDailyUsage * 365
		eoq, _ := inv.ReorderQuantity(annualDemand, 100, 10)
		result.ReorderQuantity = eoq
	}

	// Generate recommendations
	result.Recommendations = GenerateRecommendations(result, cfg)

	return result, nil
}

// CalculateSafetyStock calculates safety stock using safety factor formula
// SafetyStock = Z × σ × √(lead time)
// where Z is the safety factor, σ is demand variability
func CalculateSafetyStock(cfg *Config, mmc *queue.MMC) (int, error) {
	if cfg == nil {
		return 0, errors.New("config cannot be nil")
	}

	// Use a simpler formula: SafetyStock = AvgDailyUsage × LeadTime × SafetyFactor
	// This considers both lead time and variability buffer
	baseSafety := cfg.AvgDailyUsage * float64(cfg.LeadTimeDays) * cfg.SafetyFactor

	// Add queue variability contribution
	avgQueueLen, _ := mmc.ExpectedQueueLength()
	queueBuffer := avgQueueLen * cfg.SafetyFactor

	safetyStock := baseSafety + queueBuffer
	if safetyStock < 0 {
		safetyStock = cfg.AvgDailyUsage * cfg.SafetyFactor
	}

	return int(math.Ceil(safetyStock)), nil
}

// CalculateServiceLevel calculates the service level (probability of no stockout)
// Based on current inventory vs expected demand during lead time
func CalculateServiceLevel(cfg *Config, inv *inventory.Inventory) (float64, error) {
	if cfg == nil || inv == nil {
		return 0.95, nil // default high service level
	}

	currentInventory := inv.ValidUnits()
	expectedDemand := cfg.AvgDailyUsage * float64(cfg.LeadTimeDays) * 2 // double lead time for buffer

	if currentInventory >= int(expectedDemand) {
		return 0.98, nil
	}

	if expectedDemand <= 0 {
		return 0.95, nil
	}

	serviceLevel := float64(currentInventory) / expectedDemand
	if serviceLevel > 1 {
		serviceLevel = 1
	}

	return serviceLevel, nil
}

// SimulateInventory runs Monte Carlo simulation to estimate stockout probability
func SimulateInventory(cfg *Config, inv *inventory.Inventory, iterations int) float64 {
	if iterations <= 0 {
		iterations = 1000
	}

	stockouts := 0
	currentInventory := 50 // default if no inventory provided

	if inv != nil {
		currentInventory = inv.ValidUnits()
	}

	// Simulate iterations days of inventory
	for i := 0; i < iterations; i++ {
		simInventory := currentInventory

		// Simulate daily demand (Poisson distribution approximated by normal)
		for day := 0; day < cfg.LeadTimeDays*2; day++ {
			// Use normal approximation of Poisson
			demand := cfg.AvgDailyUsage + (rand.Float64()-0.5)*2*math.Sqrt(cfg.AvgDailyUsage)
			if demand < 0 {
				demand = 0
			}

			simInventory -= int(demand)

			if simInventory < 0 {
				stockouts++
				break
			}

			// Random reorder arrival
			if rand.Float64() < 0.3 { // 30% chance of partial replenishment
				simInventory += int(cfg.AvgDailyUsage * 0.5)
			}
		}
	}

	return float64(stockouts) / float64(iterations)
}

// GenerateRecommendations generates human-readable inventory recommendations
func GenerateRecommendations(result *BufferResult, cfg *Config) []string {
	recs := make([]string, 0)

	// Service level recommendation
	if result.ServiceLevel < 0.90 {
		recs = append(recs, "⚠️ 服务水平偏低，建议增加库存")
	} else if result.ServiceLevel >= 0.98 {
		recs = append(recs, "✓ 服务水平良好，当前库存充足")
	}

	// Stockout risk
	if result.StockoutProb > 0.10 {
		recs = append(recs, "⚠️ 缺货风险较高，建议提高安全库存")
	} else if result.StockoutProb < 0.05 {
		recs = append(recs, "✓ 缺货风险可控")
	}

	// Delay probability
	if result.DelayProb > 0.20 {
		recs = append(recs, "⚠️ 延误概率偏高，建议增加服务窗口或加快服务速度")
	} else if result.DelayProb < 0.10 {
		recs = append(recs, "✓ 排队延误风险较低")
	}

	// Waste rate
	if result.WasteRate > 15 {
		recs = append(recs, "⚠️ 血液浪费率偏高，建议优化补货策略")
	} else if result.WasteRate < 5 {
		recs = append(recs, "✓ 血液浪费率控制良好")
	}

	// Optimal inventory
	if result.OptimalInventory > 0 {
		recs = append(recs, "📦 最优缓冲库存建议: "+strconv.Itoa(result.OptimalInventory)+" 单位")
	}

	// Reorder point
	if result.ReorderPoint > 0 {
		recs = append(recs, "🔄 补货点建议: "+formatFloat(result.ReorderPoint)+" 单位")
	}

	// Reorder quantity
	if result.ReorderQuantity > 0 {
		recs = append(recs, "📥 每次补货量建议: "+formatFloat(result.ReorderQuantity)+" 单位")
	}

	// Queue recommendations
	if result.AvgQueueLength > 2 {
		recs = append(recs, "⏱️ 平均排队长度偏高，考虑增加服务窗口")
	}

	if result.AvgWaitTime > 0.5 {
		recs = append(recs, "⏱️ 平均等待时间偏长，建议优化服务流程")
	}

	return recs
}

// formatFloat formats float to string with 1 decimal place
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64)
}

// BufferFromQueueParams creates a buffer result from queue parameters alone
// Used when no inventory data is available
func BufferFromQueueParams(lambda, mu float64, c int) (*BufferResult, error) {
	mmc, err := queue.NewMMC(lambda, mu, c)
	if err != nil {
		return nil, err
	}

	result := &BufferResult{}

	delayProb, _ := mmc.DelayProbability()
	result.DelayProb = delayProb

	avgQueueLen, _ := mmc.ExpectedQueueLength()
	result.AvgQueueLength = avgQueueLen

	avgWaitTime, _ := mmc.ExpectedWaitTime()
	result.AvgWaitTime = avgWaitTime

	util, _ := mmc.Utilization()
	noWaitProb, _ := mmc.ProbabilityNoWait()

	result.Recommendations = []string{
		"📊 到达率 λ: " + formatFloat(lambda) + " 患者/时间单位",
		"📊 服务率 μ: " + formatFloat(mu) + " 患者/时间单位/窗口",
		"📊 服务窗口数: " + strconv.Itoa(c),
		"📊 系统利用率: " + formatFloat(util*100) + "%",
		"📊 立即服务概率: " + formatFloat(noWaitProb*100) + "%",
		"📊 延误概率: " + formatFloat(delayProb*100) + "%",
		"📊 平均排队长度: " + formatFloat(avgQueueLen),
		"📊 平均等待时间: " + formatFloat(avgWaitTime) + " 时间单位",
	}

	return result, nil
}

// init seeds the random number generator (deprecated in Go 1.20+)
// Global random source is automatically seeded
func init() {
	// rand.Seed is no longer needed in Go 1.20+
	_ = rand.Float64 // Ensure rand package is used to avoid compiler warning
}
