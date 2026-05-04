package visual

import (
	"fmt"
	"strings"
)

// DrawQueueHistogram draws an ASCII histogram of queue length distribution
// data: map of queue length to probability
// width: maximum width of the histogram in characters
func DrawQueueHistogram(data map[int]float64, width int) string {
	if len(data) == 0 {
		return "无数据"
	}
	if width <= 0 {
		width = 50
	}

	var lines []string
	lines = append(lines, "排队队长分布直方图")
	lines = append(lines, strings.Repeat("─", width+15))

	// Find max probability for scaling
	var maxProb float64
	for _, prob := range data {
		if prob > maxProb {
			maxProb = prob
		}
	}

	if maxProb <= 0 {
		maxProb = 1
	}

	// Draw each bar
	for length := 0; length <= 20; length++ {
		prob, ok := data[length]
		if !ok {
			continue
		}

		barWidth := int(float64(width) * prob / maxProb)
		if barWidth < 1 && prob > 0.01 {
			barWidth = 1
		}

		bar := strings.Repeat("█", barWidth)
		probStr := fmt.Sprintf("%.2f%%", prob*100)

		if length == 0 {
			lines = append(lines, fmt.Sprintf("  0 │%s %s", bar, probStr))
		} else {
			lines = append(lines, fmt.Sprintf("%3d │%s %s", length, bar, probStr))
		}
	}

	lines = append(lines, strings.Repeat("─", width+15))
	lines = append(lines, "    队长 (人)")

	return strings.Join(lines, "\n")
}

// DrawQueueLengthBar draws a simple queue length bar
func DrawQueueLengthBar(currentLength int, maxLength int) string {
	if maxLength <= 0 {
		maxLength = 20
	}

	blockCount := (currentLength * 20) / maxLength
	if blockCount > 20 {
		blockCount = 20
	}
	if blockCount < 0 {
		blockCount = 0
	}

	bar := strings.Repeat("█", blockCount) + strings.Repeat("░", 20-blockCount)
	return fmt.Sprintf("排队 [%s] %d/%d", bar, currentLength, maxLength)
}

// DrawInventoryBar draws an ASCII bar chart for inventory status
// name: item name (e.g., blood type)
// current: current inventory level
// optimal: optimal inventory level
// maxDisplay: maximum display value
func DrawInventoryBar(name string, current, optimal, maxDisplay int) string {
	if maxDisplay <= 0 {
		maxDisplay = 100
	}

	barWidth := 30

	// Calculate proportions
	currentWidth := (current * barWidth) / maxDisplay
	if currentWidth > barWidth {
		currentWidth = barWidth
	}
	if currentWidth < 0 {
		currentWidth = 0
	}

	optimalPos := (optimal * barWidth) / maxDisplay
	if optimalPos > barWidth {
		optimalPos = barWidth
	}

	// Draw bar
	var bar strings.Builder
	for i := 0; i < barWidth; i++ {
		if i == currentWidth {
			if current <= optimal {
				bar.WriteString("█")
			} else {
				bar.WriteString("▓")
			}
		} else if i == optimalPos {
			bar.WriteString("▼")
		} else {
			bar.WriteString("░")
		}
	}

	return fmt.Sprintf("%-6s [%s] %d (最优: %d)", name, bar.String(), current, optimal)
}

// DrawInventoryTable draws a table of multiple inventory items
func DrawInventoryTable(items []InventoryItem) string {
	if len(items) == 0 {
		return "无库存数据"
	}

	var lines []string
	header := fmt.Sprintf("%-8s %-35s %8s %8s", "血型", "库存状态", "当前", "最优")
	lines = append(lines, header)
	lines = append(lines, strings.Repeat("─", 60))

	for _, item := range items {
		bar := DrawInventoryBar(item.Name, item.Current, item.Optimal, item.Max)
		lines = append(lines, bar)
	}

	return strings.Join(lines, "\n")
}

// InventoryItem represents an inventory item for visualization
type InventoryItem struct {
	Name    string
	Current int
	Optimal int
	Max     int
}

// DrawTimeline draws a simple ASCII timeline for queue events
// events: slice of timeline events (time, type, description)
// maxWidth: maximum width of the timeline
func DrawTimeline(events []TimelineEvent, maxWidth int) string {
	if len(events) == 0 {
		return "无事件数据"
	}
	if maxWidth <= 0 {
		maxWidth = 60
	}

	var lines []string
	lines = append(lines, "输血服务时间线")
	lines = append(lines, strings.Repeat("─", maxWidth+10))

	for i, event := range events {
		// Draw connector line
		if i > 0 {
			lines = append(lines, "│")
		}

		// Event representation
		var marker string
		var desc string
		switch event.Type {
		case EventArrival:
			marker = "●"
			desc = "到达"
		case EventService:
			marker = "◆"
			desc = "服务中"
		case EventWait:
			marker = "○"
			desc = "等待"
		case EventComplete:
			marker = "✓"
			desc = "完成"
		default:
			marker = "·"
			desc = "未知"
		}

		// Truncate description if too long
		eventDesc := event.Description
		if len(eventDesc) > maxWidth-10 {
			eventDesc = eventDesc[:maxWidth-13] + "..."
		}

		timeStr := fmt.Sprintf("%.1f", event.Time)
		lines = append(lines, fmt.Sprintf("%s %s %s %s", marker, timeStr, strings.Repeat("─", 3), eventDesc))
	}

	lines = append(lines, strings.Repeat("─", maxWidth+10))

	return strings.Join(lines, "\n")
}

// TimelineEvent represents a single event in the timeline
type TimelineEvent struct {
	Time        float64
	Type        EventType
	Description string
}

// EventType represents the type of timeline event
type EventType int

const (
	// EventArrival represents a patient arrival
	EventArrival EventType = iota
	// EventWait represents a patient waiting
	EventWait
	// EventService represents service in progress
	EventService
	// EventComplete represents service completion
	EventComplete
)

// DrawSensitivityTable draws an ASCII table for sensitivity analysis results
func DrawSensitivityTable(results []SensitivityResult, paramName string) string {
	if len(results) == 0 {
		return "无敏感性分析数据"
	}

	var lines []string
	header := fmt.Sprintf("%-10s %-10s %-10s %-10s %-12s", paramName, "利用率", "平均队长", "等待时间", "延误概率")
	lines = append(lines, header)
	lines = append(lines, strings.Repeat("─", 55))

	for _, r := range results {
		lines = append(lines, fmt.Sprintf("%-10.2f %-10.2f %-10.2f %-10.3f %-11.1f%%",
			r.ParamValue, r.Utilization*100, r.AvgQueueLength, r.AvgWaitTime, r.DelayProb*100))
	}

	return strings.Join(lines, "\n")
}

// SensitivityResult represents a single sensitivity analysis result
type SensitivityResult struct {
	ParamValue     float64
	Utilization    float64
	AvgQueueLength float64
	AvgWaitTime    float64
	DelayProb      float64
}

// DrawUtilizationMeter draws a simple utilization meter
func DrawUtilizationMeter(utilization float64) string {
	meterWidth := 30
	filled := int(utilization * float64(meterWidth))
	if filled > meterWidth {
		filled = meterWidth
	}
	if filled < 0 {
		filled = 0
	}

	var color string
	if utilization < 0.7 {
		color = "░"
	} else if utilization < 0.85 {
		color = "▒"
	} else {
		color = "▓"
	}

	bar := strings.Repeat(color, filled) + strings.Repeat(" ", meterWidth-filled)
	percent := fmt.Sprintf("%.1f%%", utilization*100)

	return fmt.Sprintf("利用率 [%s] %s", bar, percent)
}

// DrawMetricsSummary draws a summary of key metrics
func DrawMetricsSummary(metrics QueueMetrics) string {
	var lines []string
	lines = append(lines, "排队系统关键指标")
	lines = append(lines, "═══════════════════════════════════════")

	lines = append(lines, fmt.Sprintf("  系统利用率   : %s", DrawUtilizationMeter(metrics.Utilization)))
	lines = append(lines, fmt.Sprintf("  平均队长 Lq  : %.2f 人", metrics.AvgQueueLength))
	lines = append(lines, fmt.Sprintf("  平均等待 Wq  : %.3f 时间单位", metrics.AvgWaitTime))
	lines = append(lines, fmt.Sprintf("  延误概率     : %.1f%%", metrics.DelayProb*100))
	lines = append(lines, fmt.Sprintf("  立即服务率   : %.1f%%", metrics.NoWaitProb*100))

	if metrics.RecommendedServers > 0 {
		lines = append(lines, "───────────────────────────────────────────")
		lines = append(lines, fmt.Sprintf("  推荐服务窗口 : %d 个", metrics.RecommendedServers))
	}

	return strings.Join(lines, "\n")
}

// QueueMetrics contains key queue metrics for visualization
type QueueMetrics struct {
	Utilization        float64
	AvgQueueLength     float64
	AvgWaitTime        float64
	DelayProb          float64
	NoWaitProb         float64
	RecommendedServers int
}

// DrawBloodInventoryOverview draws an overview of blood inventory by type
func DrawBloodInventoryOverview(inventory map[string]int, optimal map[string]int) string {
	var lines []string
	lines = append(lines, "血液库存概览")
	lines = append(lines, "═══════════════════════════════════════════════════")

	lines = append(lines, fmt.Sprintf("%-8s %-35s %8s", "血型", "库存", "状态"))
	lines = append(lines, strings.Repeat("─", 60))

	bloodTypes := []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}
	for _, bt := range bloodTypes {
		current := inventory[bt]
		opt := optimal[bt]
		if opt <= 0 {
			opt = 50 // default optimal
		}

		status := "✓ 充足"
		if current < opt/2 {
			status = "⚠ 紧缺"
		} else if current < opt {
			status = "○ 偏低"
		}

		bar := DrawInventoryBar(bt, current, opt, opt*2)
		lines = append(lines, fmt.Sprintf("%s %s", bar, status))
	}

	return strings.Join(lines, "\n")
}
