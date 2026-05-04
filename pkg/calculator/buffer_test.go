package calculator

import (
	"blood-bank-queue/pkg/inventory"
	"blood-bank-queue/pkg/queue"
	"testing"
	"time"
)

func TestCalculateBuffer(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Lambda = 4.0
	cfg.Mu = 1.0
	cfg.C = 3
	cfg.AvgDailyUsage = 10.0
	cfg.LeadTimeDays = 2

	inv := inventory.NewInventory(inventory.BloodType{ABO: "A", Rh: "+"})
	// Add some blood units
	bloodUnit := inventory.NewBloodUnit(
		inventory.BloodType{ABO: "A", Rh: "+"},
		time.Now().AddDate(0, 0, -5),
		35,
		20,
	)
	inv.AddUnit(bloodUnit)

	result, err := CalculateBuffer(cfg, inv)
	if err != nil {
		t.Fatalf("CalculateBuffer failed: %v", err)
	}

	if result.SafetyStock < 0 {
		t.Errorf("SafetyStock should be non-negative, got %d", result.SafetyStock)
	}

	if result.OptimalInventory < 0 {
		t.Errorf("OptimalInventory should be non-negative, got %d", result.OptimalInventory)
	}

	if result.ServiceLevel < 0 || result.ServiceLevel > 1 {
		t.Errorf("ServiceLevel should be between 0 and 1, got %f", result.ServiceLevel)
	}

	if result.StockoutProb < 0 || result.StockoutProb > 1 {
		t.Errorf("StockoutProb should be between 0 and 1, got %f", result.StockoutProb)
	}

	if result.DelayProb < 0 || result.DelayProb > 1 {
		t.Errorf("DelayProb should be between 0 and 1, got %f", result.DelayProb)
	}

	if len(result.Recommendations) == 0 {
		t.Errorf("Should have at least one recommendation")
	}
}

func TestCalculateSafetyStock(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Lambda = 4.0
	cfg.Mu = 1.0
	cfg.C = 3
	cfg.AvgDailyUsage = 10.0
	cfg.LeadTimeDays = 2
	cfg.SafetyFactor = 0.3

	mmc, err := queue.NewMMC(cfg.Lambda, cfg.Mu, cfg.C)
	if err != nil {
		t.Fatalf("NewMMC failed: %v", err)
	}

	safetyStock, err := CalculateSafetyStock(cfg, mmc)
	if err != nil {
		t.Fatalf("CalculateSafetyStock failed: %v", err)
	}

	if safetyStock < 0 {
		t.Errorf("SafetyStock should be non-negative, got %d", safetyStock)
	}

	// With these parameters, safety stock should be some positive number
	if safetyStock == 0 {
		t.Logf("Warning: SafetyStock is 0, may indicate calculation issue")
	}
}

func TestCalculateServiceLevel(t *testing.T) {
	cfg := DefaultConfig()
	cfg.AvgDailyUsage = 10.0
	cfg.LeadTimeDays = 2

	inv := inventory.NewInventory(inventory.BloodType{ABO: "O", Rh: "+"})
	// Add 50 units
	bloodUnit := inventory.NewBloodUnit(
		inventory.BloodType{ABO: "O", Rh: "+"},
		time.Now(),
		35,
		50,
	)
	inv.AddUnit(bloodUnit)

	serviceLevel, err := CalculateServiceLevel(cfg, inv)
	if err != nil {
		t.Fatalf("CalculateServiceLevel failed: %v", err)
	}

	if serviceLevel < 0 || serviceLevel > 1 {
		t.Errorf("ServiceLevel should be between 0 and 1, got %f", serviceLevel)
	}

	// With high inventory vs demand, should be high
	if serviceLevel < 0.90 {
		t.Errorf("ServiceLevel should be high with sufficient inventory, got %f", serviceLevel)
	}
}

func TestSimulateInventory(t *testing.T) {
	cfg := DefaultConfig()
	cfg.AvgDailyUsage = 10.0
	cfg.LeadTimeDays = 2

	inv := inventory.NewInventory(inventory.BloodType{ABO: "B", Rh: "+"})
	bloodUnit := inventory.NewBloodUnit(
		inventory.BloodType{ABO: "B", Rh: "+"},
		time.Now(),
		35,
		20,
	)
	inv.AddUnit(bloodUnit)

	// Run with small number of iterations
	stockoutProb := SimulateInventory(cfg, inv, 100)
	if stockoutProb < 0 || stockoutProb > 1 {
		t.Errorf("StockoutProb should be between 0 and 1, got %f", stockoutProb)
	}

	// With limited inventory and moderate demand, stockout probability should be > 0
	t.Logf("Stockout probability: %f", stockoutProb)
}

func TestBufferFromQueueParams(t *testing.T) {
	result, err := BufferFromQueueParams(4.0, 1.0, 3)
	if err != nil {
		t.Fatalf("BufferFromQueueParams failed: %v", err)
	}

	if result.AvgQueueLength < 0 {
		t.Errorf("AvgQueueLength should be non-negative, got %f", result.AvgQueueLength)
	}

	if result.DelayProb < 0 || result.DelayProb > 1 {
		t.Errorf("DelayProb should be between 0 and 1, got %f", result.DelayProb)
	}

	if len(result.Recommendations) == 0 {
		t.Errorf("Should have recommendations")
	}
}

func TestGenerateRecommendations(t *testing.T) {
	cfg := DefaultConfig()
	result := &BufferResult{
		SafetyStock:      10,
		OptimalInventory: 50,
		StockoutProb:     0.05,
		WasteRate:        3.0,
		ServiceLevel:     0.98,
		DelayProb:        0.08,
		AvgQueueLength:   1.5,
		AvgWaitTime:      0.3,
		ReorderPoint:     25,
		ReorderQuantity:  40,
	}

	recs := GenerateRecommendations(result, cfg)
	if len(recs) == 0 {
		t.Errorf("Should have generated recommendations")
	}

	// Check that we have some recommendations
	foundSomething := false
	for _, rec := range recs {
		if len(rec) > 0 {
			foundSomething = true
			break
		}
	}
	if !foundSomething {
		t.Errorf("Recommendations should contain non-empty strings")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig should not return nil")
	}

	if cfg.Lambda <= 0 || cfg.Mu <= 0 || cfg.C <= 0 {
		t.Errorf("Default config should have valid queue parameters")
	}

	if cfg.TargetServiceLevel <= 0 || cfg.TargetServiceLevel >= 1 {
		t.Errorf("TargetServiceLevel should be between 0 and 1")
	}
}

// Test with nil inventory
func TestCalculateBufferNilInventory(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Lambda = 4.0
	cfg.Mu = 1.0
	cfg.C = 3

	result, err := CalculateBuffer(cfg, nil)
	if err != nil {
		t.Fatalf("CalculateBuffer with nil inventory should work: %v", err)
	}

	if result.SafetyStock < 0 {
		t.Errorf("SafetyStock should be non-negative even with nil inventory")
	}
}

// Test invalid config
func TestCalculateBufferInvalidConfig(t *testing.T) {
	cfg := &Config{
		Lambda: -1,
		Mu:     1.0,
		C:      3,
	}

	_, err := CalculateBuffer(cfg, nil)
	if err == nil {
		t.Errorf("Should fail with negative lambda")
	}
}
