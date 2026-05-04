package inventory

import (
	"testing"
	"time"
)

func TestAddUnit(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})
	unit := BloodUnit{
		Type:        BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -5),
		ExpiresAt:   time.Now().AddDate(0, 0, 30),
		Units:       10,
	}

	inv.AddUnit(unit)

	if len(inv.Units) != 1 {
		t.Errorf("expected 1 unit, got %d", len(inv.Units))
	}
	if inv.Units[0].Units != 10 {
		t.Errorf("expected 10 units, got %d", inv.Units[0].Units)
	}
}

func TestConsumeFIFO(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})

	// Add older unit first
	oldUnit := BloodUnit{
		Type:        BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -10),
		ExpiresAt:   time.Now().AddDate(0, 0, 25),
		Units:       5,
	}
	inv.AddUnit(oldUnit)

	// Add newer unit
	newUnit := BloodUnit{
		Type:        BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -5),
		ExpiresAt:   time.Now().AddDate(0, 0, 30),
		Units:       10,
	}
	inv.AddUnit(newUnit)

	// Consume 3 units - should take from older unit first
	consumed, err := inv.Consume(3)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if consumed != 3 {
		t.Errorf("expected consumed 3, got %d", consumed)
	}

	// Older unit should now have 2 units left
	if inv.Units[0].Units != 2 {
		t.Errorf("expected older unit to have 2 units, got %d", inv.Units[0].Units)
	}
}

func TestConsumePartial(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "O", Rh: "-"})

	unit := BloodUnit{
		Type:        BloodType{ABO: "O", Rh: "-"},
		CollectedAt: time.Now(),
		ExpiresAt:   time.Now().AddDate(0, 0, 35),
		Units:       10,
	}
	inv.AddUnit(unit)

	// Consume 3
	consumed, _ := inv.Consume(3)
	if consumed != 3 {
		t.Errorf("expected consumed 3, got %d", consumed)
	}
	if inv.Units[0].Units != 7 {
		t.Errorf("expected 7 units left, got %d", inv.Units[0].Units)
	}
}

func TestConsumeMoreThanAvailable(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "B", Rh: "+"})

	unit := BloodUnit{
		Type:        BloodType{ABO: "B", Rh: "+"},
		CollectedAt: time.Now(),
		ExpiresAt:   time.Now().AddDate(0, 0, 35),
		Units:       5,
	}
	inv.AddUnit(unit)

	// Try to consume 10
	consumed, _ := inv.Consume(10)
	if consumed != 5 {
		t.Errorf("expected consumed 5 (only available), got %d", consumed)
	}
	if len(inv.Units) != 0 {
		t.Errorf("expected empty inventory, got %d units", len(inv.Units))
	}
}

func TestConsumeNegative(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "AB", Rh: "+"})
	_, err := inv.Consume(-1)
	if err == nil {
		t.Error("expected error for negative consume, got nil")
	}
}

func TestExpire(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})

	// Add expired unit
	expiredUnit := BloodUnit{
		Type:        BloodType{ABO: "A", Rh: "+"},
		CollectedAt: time.Now().AddDate(0, 0, -40),
		ExpiresAt:   time.Now().AddDate(0, 0, -5),
		Units:       3,
	}
	inv.AddUnit(expiredUnit)

	// Add valid unit
	validUnit := BloodUnit{
		Type:        BloodType{ABO: "A", Rh: "+"},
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

func TestWasteRate(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "O", Rh: "-"})

	// Add expired unit (50%)
	expiredUnit := BloodUnit{
		Type:        BloodType{ABO: "O", Rh: "-"},
		CollectedAt: time.Now().AddDate(0, 0, -40),
		ExpiresAt:   time.Now().AddDate(0, 0, -5),
		Units:       5,
	}
	inv.AddUnit(expiredUnit)

	// Add valid unit (50%)
	validUnit := BloodUnit{
		Type:        BloodType{ABO: "O", Rh: "-"},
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

func TestWasteRateEmpty(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})
	rate, _ := inv.WasteRate()
	if rate != 0 {
		t.Errorf("expected 0 waste rate for empty inventory, got %.2f", rate)
	}
}

func TestTotalUnits(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "B", Rh: "+"})

	inv.AddUnit(BloodUnit{
		Type:      BloodType{ABO: "B", Rh: "+"},
		ExpiresAt: time.Now().AddDate(0, 0, 30),
		Units:     5,
	})
	inv.AddUnit(BloodUnit{
		Type:      BloodType{ABO: "B", Rh: "+"},
		ExpiresAt: time.Now().AddDate(0, 0, 25),
		Units:     3,
	})

	total := inv.TotalUnits()
	if total != 8 {
		t.Errorf("expected total 8, got %d", total)
	}
}

func TestValidUnits(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "AB", Rh: "-"})

	// Add expired
	inv.AddUnit(BloodUnit{
		Type:      BloodType{ABO: "AB", Rh: "-"},
		ExpiresAt: time.Now().AddDate(0, 0, -1),
		Units:     5,
	})
	// Add valid
	inv.AddUnit(BloodUnit{
		Type:      BloodType{ABO: "AB", Rh: "-"},
		ExpiresAt: time.Now().AddDate(0, 0, 30),
		Units:     10,
	})

	valid := inv.ValidUnits()
	if valid != 10 {
		t.Errorf("expected 10 valid units, got %d", valid)
	}
}

func TestOptimalReorderPoint(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})

	// Add units with different expiry days
	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 10),
		Units:     5,
	})
	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 20),
		Units:     5,
	})

	rop, err := inv.OptimalReorderPoint(10, 3, 0.2)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// ROP = (10 × 3) + (10 × 10 × 0.2) = 30 + 20 = 50
	if rop < 49 || rop > 51 {
		t.Errorf("expected ROP around 50, got %.2f", rop)
	}
}

func TestReorderQuantity(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "O", Rh: "+"})

	eoq, err := inv.ReorderQuantity(1000, 50, 10)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// EOQ = sqrt(2 × 1000 × 50) / 10 = sqrt(100000) / 10 = 316.23 / 10 = 31.62
	if eoq < 31 || eoq > 32 {
		t.Errorf("expected EOQ around 31.6, got %.2f", eoq)
	}
}

func TestReorderQuantityInvalid(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "-"})

	// Test invalid inputs
	_, err := inv.ReorderQuantity(0, 50, 10)
	if err == nil {
		t.Error("expected error for zero demand")
	}

	_, err = inv.ReorderQuantity(1000, 0, 10)
	if err == nil {
		t.Error("expected error for zero ordering cost")
	}

	_, err = inv.ReorderQuantity(1000, 50, 0)
	if err == nil {
		t.Error("expected error for zero holding cost")
	}
}

func TestReorderQuantityWithExpiry(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "B", Rh: "+"})

	eoq, _ := inv.ReorderQuantity(1000, 50, 10)
	adjusted, _ := inv.ReorderQuantityWithExpiry(1000, 50, 10, 20)

	// Adjusted = EOQ / (1 - 0.20) = EOQ / 0.8 = 1.25 * EOQ
	expected := eoq / 0.8
	if adjusted < expected-1 || adjusted > expected+1 {
		t.Errorf("expected adjusted EOQ around %.2f, got %.2f", expected, adjusted)
	}
}

func TestDaysUntilNextExpiry(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})

	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 15),
		Units:     5,
	})
	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 25),
		Units:     5,
	})

	days, found := inv.DaysUntilNextExpiry()
	if !found {
		t.Error("expected to find expiring unit")
	}
	if days != 15 {
		t.Errorf("expected 15 days, got %d", days)
	}
}

func TestIsExpiringSoon(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "O", Rh: "-"})

	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 5), // expires in 5 days
		Units:     5,
	})

	if !inv.IsExpiringSoon(7) {
		t.Error("expected true for warning at 7 days")
	}
	if inv.IsExpiringSoon(3) {
		t.Error("expected false for warning at 3 days")
	}
}

func TestGetExpiringUnits(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "AB", Rh: "+"})

	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 3),
		Units:     5,
	})
	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 10),
		Units:     5,
	})
	inv.AddUnit(BloodUnit{
		ExpiresAt: time.Now().AddDate(0, 0, 20),
		Units:     5,
	})

	expiring := inv.GetExpiringUnits(7)
	// Only unit expiring in 3 days is within 7-day warning
	if len(expiring) != 1 {
		t.Errorf("expected 1 expiring unit, got %d", len(expiring))
	}
}

func TestNewBloodUnit(t *testing.T) {
	collected := time.Now().AddDate(0, 0, -5)
	unit := NewBloodUnit(BloodType{ABO: "A", Rh: "+"}, collected, 35, 10)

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

func TestParseBloodType(t *testing.T) {
	tests := []struct {
		input    string
		expected BloodType
		wantErr  bool
	}{
		{"A+", BloodType{ABO: "A", Rh: "+"}, false},
		{"A-", BloodType{ABO: "A", Rh: "-"}, false},
		{"B+", BloodType{ABO: "B", Rh: "+"}, false},
		{"B-", BloodType{ABO: "B", Rh: "-"}, false},
		{"O+", BloodType{ABO: "O", Rh: "+"}, false},
		{"O-", BloodType{ABO: "O", Rh: "-"}, false},
		{"AB+", BloodType{ABO: "AB", Rh: "+"}, false},
		{"AB-", BloodType{ABO: "AB", Rh: "-"}, false},
		{"a+", BloodType{ABO: "A", Rh: "+"}, false},
		{"a-", BloodType{ABO: "A", Rh: "-"}, false},
		{"invalid", BloodType{}, true},
		{"X+", BloodType{}, true},
		{"A", BloodType{}, true},
		{"", BloodType{}, true},
	}

	for _, tt := range tests {
		result, err := ParseBloodType(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseBloodType(%q) expected error, got nil", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("ParseBloodType(%q) unexpected error: %v", tt.input, err)
			}
			if result != tt.expected {
				t.Errorf("ParseBloodType(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		}
	}
}

func TestBloodTypeString(t *testing.T) {
	bt := BloodType{ABO: "A", Rh: "+"}
	if bt.String() != "A+" {
		t.Errorf("expected A+, got %s", bt.String())
	}

	bt2 := BloodType{ABO: "AB", Rh: "-"}
	if bt2.String() != "AB-" {
		t.Errorf("expected AB-, got %s", bt2.String())
	}
}

func TestConsumeEmptyInventory(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "A", Rh: "+"})
	consumed, err := inv.Consume(5)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if consumed != 0 {
		t.Errorf("expected consumed 0, got %d", consumed)
	}
}

func TestOptimalReorderPointEmpty(t *testing.T) {
	inv := NewInventory(BloodType{ABO: "O", Rh: "-"})
	rop, err := inv.OptimalReorderPoint(10, 3, 0.2)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// With no units, min shelf life defaults to 35
	// ROP = (10 × 3) + (10 × 35 × 0.2) = 30 + 70 = 100
	if rop < 99 || rop > 101 {
		t.Errorf("expected ROP around 100, got %.2f", rop)
	}
}
