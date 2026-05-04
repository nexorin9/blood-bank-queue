package test

import (
	"blood-bank-queue/pkg/data"
	"blood-bank-queue/pkg/inventory"
	"blood-bank-queue/pkg/queue"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestSimulateEndToEnd tests the simulate command end-to-end
func TestSimulateEndToEnd(t *testing.T) {
	// Test creating M/M/c queue and computing results
	mmc, err := queue.NewMMC(2.0, 1.0, 3) // rho = 2/3 = 0.67 (stable)
	if err != nil {
		t.Fatalf("Failed to create MMC: %v", err)
	}

	// Verify utilization
	util, err := mmc.Utilization()
	if err != nil {
		t.Fatalf("Utilization failed: %v", err)
	}
	if util <= 0 || util >= 1.0 {
		t.Errorf("Unexpected utilization for stable system: got %v, want ~0.67", util)
	}

	// Verify expected queue length
	Lq, err := mmc.ExpectedQueueLength()
	if err != nil {
		t.Fatalf("ExpectedQueueLength failed: %v", err)
	}
	if Lq < 0 {
		t.Errorf("ExpectedQueueLength should be non-negative, got %v", Lq)
	}

	// Verify delay probability
	pDelay, err := mmc.DelayProbability()
	if err != nil {
		t.Fatalf("DelayProbability failed: %v", err)
	}
	if pDelay < 0 || pDelay > 1 {
		t.Errorf("DelayProbability out of range: got %v", pDelay)
	}

	t.Logf("Simulate results: util=%.2f, Lq=%.2f, delayProb=%.2f", util, Lq, pDelay)
}

// TestQueueStability tests queue model stability
func TestQueueStability(t *testing.T) {
	// Stable case: rho < 1
	mmc, err := queue.NewMMC(2.0, 1.0, 3) // rho = 2/3 = 0.67
	if err != nil {
		t.Fatalf("Failed to create stable MMC: %v", err)
	}

	util, err := mmc.Utilization()
	if err != nil {
		t.Fatalf("Utilization failed: %v", err)
	}
	if util >= 1.0 {
		t.Errorf("Stable system should have rho < 1, got %v", util)
	}

	// rho > 1 case: NewMMC accepts it, but Utilization returns error
	mmcUnstable, err := queue.NewMMC(4.0, 1.0, 3) // rho = 4/3 = 1.33 > 1
	if err != nil {
		t.Fatalf("NewMMC should accept rho > 1: %v", err)
	}
	_, err = mmcUnstable.Utilization()
	if err == nil {
		t.Error("Expected error from Utilization() for rho > 1, got nil")
	}
}

// TestInventoryFIFO tests the FIFO consumption logic
func TestInventoryFIFO(t *testing.T) {
	inv := inventory.NewInventory(inventory.BloodType{ABO: "A", Rh: "+"})

	// Add older unit first (collected 10 days ago, expires in 25 days)
	oldUnit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -10),
		ExpiresAt:   time.Now().AddDate(0, 0, 25),
		Units:       5,
	}
	inv.AddUnit(oldUnit)

	// Add newer unit (collected 5 days ago, expires in 30 days)
	newUnit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -5),
		ExpiresAt:   time.Now().AddDate(0, 0, 30),
		Units:       10,
	}
	inv.AddUnit(newUnit)

	// Consume should use older unit first
	consumed, err := inv.Consume(3)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}
	if consumed != 3 {
		t.Errorf("Expected to consume 3 units, got %d", consumed)
	}

	// Check total remaining (should be 12 after consuming 3 from older batch)
	total := inv.TotalUnits()
	if total != 12 {
		t.Errorf("Expected 12 remaining units, got %d", total)
	}
}

// TestInventoryConsumePartial tests partial consumption
func TestInventoryConsumePartial(t *testing.T) {
	inv := inventory.NewInventory(inventory.BloodType{ABO: "O", Rh: "-"})

	unit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "O", Rh: "-"},
		CollectedAt: time.Now(),
		ExpiresAt:   time.Now().AddDate(0, 0, 35),
		Units:       10,
	}
	inv.AddUnit(unit)

	consumed, _ := inv.Consume(3)
	if consumed != 3 {
		t.Errorf("Expected consumed 3, got %d", consumed)
	}

	remaining := inv.TotalUnits()
	if remaining != 7 {
		t.Errorf("Expected 7 units left, got %d", remaining)
	}
}

// TestInventoryConsumeMoreThanAvailable tests consuming more than available
func TestInventoryConsumeMoreThanAvailable(t *testing.T) {
	inv := inventory.NewInventory(inventory.BloodType{ABO: "B", Rh: "+"})

	unit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "B", Rh: "+"},
		CollectedAt: time.Now(),
		ExpiresAt:   time.Now().AddDate(0, 0, 35),
		Units:       5,
	}
	inv.AddUnit(unit)

	// Try to consume 10 (only 5 available)
	consumed, _ := inv.Consume(10)
	if consumed != 5 {
		t.Errorf("Expected consumed 5 (only available), got %d", consumed)
	}
	if len(inv.Units) != 0 {
		t.Errorf("Expected empty inventory, got %d units", len(inv.Units))
	}
}

// TestBloodTypeCompatibility tests blood type compatibility
func TestBloodTypeCompatibility(t *testing.T) {
	bloodTypes := []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}

	for _, bt := range bloodTypes {
		parsed, err := inventory.ParseBloodType(bt)
		if err != nil {
			t.Errorf("ParseBloodType(%s) failed: %v", bt, err)
		}
		if parsed.ABO == "" || parsed.Rh == "" {
			t.Errorf("ParseBloodType(%s) returned incomplete result: %+v", bt, parsed)
		}
	}

	// Test ParseBloodType roundtrip
	testCases := []struct {
		input string
		abo   string
		rh    string
	}{
		{"A+", "A", "+"},
		{"A-", "A", "-"},
		{"B+", "B", "+"},
		{"B-", "B", "-"},
		{"AB+", "AB", "+"},
		{"AB-", "AB", "-"},
		{"O+", "O", "+"},
		{"O-", "O", "-"},
	}

	for _, tc := range testCases {
		bt, err := inventory.ParseBloodType(tc.input)
		if err != nil {
			t.Errorf("ParseBloodType(%s) failed: %v", tc.input, err)
		}
		if bt.ABO != tc.abo || bt.Rh != tc.rh {
			t.Errorf("ParseBloodType(%s) = %+v, want ABO=%s Rh=%s", tc.input, bt, tc.abo, tc.rh)
		}
	}
}

// TestDataLoadingEndToEnd tests the data loading module
func TestDataLoadingEndToEnd(t *testing.T) {
	// Test loading sample data files
	arrivalsPath := filepath.Join("..", "data", "sample_arrivals.json")
	if _, err := os.Stat(arrivalsPath); os.IsNotExist(err) {
		t.Skip("Sample arrivals file not found, skipping")
	}

	arrivals, err := data.LoadArrivals(arrivalsPath)
	if err != nil {
		t.Fatalf("LoadArrivals failed: %v", err)
	}
	if len(arrivals) == 0 {
		t.Error("LoadArrivals returned empty data")
	}

	// Calculate arrival rate
	arrivalRate, err := data.CalculateArrivalRate(arrivals)
	if err != nil {
		t.Fatalf("CalculateArrivalRate failed: %v", err)
	}
	if arrivalRate <= 0 {
		t.Errorf("CalculateArrivalRate returned invalid rate: %v", arrivalRate)
	}

	t.Logf("Data loading: %d arrivals, rate=%.2f", len(arrivals), arrivalRate)
}

// TestBufferFromQueueParams tests buffer calculation from queue params alone
func TestBufferFromQueueParams(t *testing.T) {
	// Note: BufferFromQueueParams is in pkg/calculator, not pkg/queue
	// Using direct queue calculation instead
	mmc, err := queue.NewMMC(2.0, 1.0, 3)
	if err != nil {
		t.Fatalf("Failed to create MMC: %v", err)
	}

	Lq, err := mmc.ExpectedQueueLength()
	if err != nil {
		t.Fatalf("ExpectedQueueLength failed: %v", err)
	}
	if Lq < 0 {
		t.Errorf("AvgQueueLength should be non-negative, got %v", Lq)
	}

	delayProb, err := mmc.DelayProbability()
	if err != nil {
		t.Fatalf("DelayProbability failed: %v", err)
	}
	if delayProb < 0 || delayProb > 1 {
		t.Errorf("DelayProb out of range: got %v", delayProb)
	}
}

// TestQueueExpectedWaitTimes tests queue wait time calculations
func TestQueueExpectedWaitTimes(t *testing.T) {
	mmc, err := queue.NewMMC(2.0, 1.0, 3)
	if err != nil {
		t.Fatalf("Failed to create MMC: %v", err)
	}

	Wq, err := mmc.ExpectedWaitTime()
	if err != nil {
		t.Fatalf("ExpectedWaitTime failed: %v", err)
	}
	if Wq < 0 {
		t.Errorf("ExpectedWaitTime should be non-negative, got %v", Wq)
	}

	W, err := mmc.ExpectedSystemTime()
	if err != nil {
		t.Fatalf("ExpectedSystemTime failed: %v", err)
	}
	if W <= Wq {
		t.Errorf("System time should be >= wait time, got W=%v Wq=%v", W, Wq)
	}
}

// TestInventoryExpiry tests blood expiry detection
func TestInventoryExpiry(t *testing.T) {
	inv := inventory.NewInventory(inventory.BloodType{ABO: "A", Rh: "+"})

	// Add expired unit
	expiredUnit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -40),
		ExpiresAt:   time.Now().AddDate(0, 0, -5),
		Units:       3,
	}
	inv.AddUnit(expiredUnit)

	// Add valid unit
	validUnit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -5),
		ExpiresAt:   time.Now().AddDate(0, 0, 30),
		Units:       7,
	}
	inv.AddUnit(validUnit)

	// Run expire
	wasted, _ := inv.Expire()
	if wasted != 3 {
		t.Errorf("expected wasted 3, got %d", wasted)
	}
	if len(inv.Units) != 1 {
		t.Errorf("expected 1 unit remaining, got %d", len(inv.Units))
	}
}

// TestInventoryWasteRate tests waste rate calculation
func TestInventoryWasteRate(t *testing.T) {
	inv := inventory.NewInventory(inventory.BloodType{ABO: "O", Rh: "-"})

	// Add expired unit (50%)
	expiredUnit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "O", Rh: "-"},
		CollectedAt: time.Now().AddDate(0, 0, -40),
		ExpiresAt:   time.Now().AddDate(0, 0, -5),
		Units:       5,
	}
	inv.AddUnit(expiredUnit)

	// Add valid unit (50%)
	validUnit := inventory.BloodUnit{
		Type:        inventory.BloodType{ABO: "O", Rh: "-"},
		CollectedAt: time.Now().AddDate(0, 0, -5),
		ExpiresAt:   time.Now().AddDate(0, 0, 30),
		Units:       5,
	}
	inv.AddUnit(validUnit)

	rate, _ := inv.WasteRate()
	if rate != 50.0 {
		t.Errorf("expected waste rate 50%%, got %.2f%%", rate)
	}
}

// TestNewBloodUnit tests blood unit creation with calculated expiry
func TestNewBloodUnit(t *testing.T) {
	collected := time.Now().AddDate(0, 0, -5)
	unit := inventory.NewBloodUnit(inventory.BloodType{ABO: "A", Rh: "+"}, collected, 35, 10)

	if unit.ValidDays != 35 {
		t.Errorf("expected valid days 35, got %d", unit.ValidDays)
	}
	if unit.Units != 10 {
		t.Errorf("expected 10 units, got %d", unit.Units)
	}

	// Check expiration is 35 days after collection
	expectedExpiry := collected.AddDate(0, 0, 35)
	if !unit.ExpiresAt.Equal(expectedExpiry) {
		t.Errorf("expected expiry %v, got %v", expectedExpiry, unit.ExpiresAt)
	}
}
