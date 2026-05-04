package inventory

import (
	"errors"
	"math"
	"sort"
	"time"
)

// BloodType represents ABO + Rh blood type
type BloodType struct {
	ABO string // A, B, AB, O
	Rh  string // +, -
}

// BloodUnit represents a unit of blood in inventory
type BloodUnit struct {
	Type        BloodType
	CollectedAt time.Time // collection date
	ExpiresAt   time.Time // expiration date (calculated from collected + validDays)
	Units       int       // number of units (bags)
	ValidDays   int       // shelf life in days
}

// Inventory manages blood inventory for a specific blood type
type Inventory struct {
	Type  BloodType
	Units []BloodUnit
}

// NewInventory creates a new inventory for a blood type
func NewInventory(bloodType BloodType) *Inventory {
	return &Inventory{
		Type:  bloodType,
		Units: make([]BloodUnit, 0),
	}
}

// AddUnit adds a blood unit to inventory
func (inv *Inventory) AddUnit(unit BloodUnit) {
	// Sort by expiration date (oldest first) for FIFO
	inv.Units = append(inv.Units, unit)
	sort.Slice(inv.Units, func(i, j int) bool {
		return inv.Units[i].ExpiresAt.Before(inv.Units[j].ExpiresAt)
	})
}

// Consume removes units from inventory using FIFO (oldest first)
// Returns the number of units actually consumed
func (inv *Inventory) Consume(requestedUnits int) (int, error) {
	if requestedUnits <= 0 {
		return 0, errors.New("requested units must be positive")
	}

	remaining := requestedUnits
	consumed := 0
	newUnits := make([]BloodUnit, 0)

	for _, unit := range inv.Units {
		if remaining <= 0 {
			newUnits = append(newUnits, unit)
			continue
		}

		if unit.ExpiresAt.Before(time.Now()) {
			// Skip expired units
			continue
		}

		if unit.Units <= remaining {
			// Fully consume this unit
			remaining -= unit.Units
			consumed += unit.Units
		} else {
			// Partially consume this unit
			unit.Units -= remaining
			consumed += remaining
			remaining = 0
			newUnits = append(newUnits, unit)
		}
	}

	inv.Units = newUnits
	return consumed, nil
}

// Expire marks expired blood units and returns wasted units
func (inv *Inventory) Expire() (int, error) {
	now := time.Now()
	wasted := 0
	newUnits := make([]BloodUnit, 0)

	for _, unit := range inv.Units {
		if unit.ExpiresAt.Before(now) || unit.ExpiresAt.Equal(now) {
			wasted += unit.Units
		} else {
			newUnits = append(newUnits, unit)
		}
	}

	inv.Units = newUnits
	return wasted, nil
}

// WasteRate calculates the waste rate as a percentage
func (inv *Inventory) WasteRate() (float64, error) {
	totalUnits := 0
	expiredUnits := 0
	now := time.Now()

	for _, unit := range inv.Units {
		totalUnits += unit.Units
		if unit.ExpiresAt.Before(now) || unit.ExpiresAt.Equal(now) {
			expiredUnits += unit.Units
		}
	}

	if totalUnits == 0 {
		return 0, nil
	}

	return float64(expiredUnits) / float64(totalUnits) * 100, nil
}

// TotalUnits returns total units currently in inventory (including expired)
func (inv *Inventory) TotalUnits() int {
	total := 0
	for _, unit := range inv.Units {
		total += unit.Units
	}
	return total
}

// ValidUnits returns only non-expired units
func (inv *Inventory) ValidUnits() int {
	now := time.Now()
	total := 0
	for _, unit := range inv.Units {
		if unit.ExpiresAt.After(now) {
			total += unit.Units
		}
	}
	return total
}

// OptimalReorderPoint calculates the optimal reorder point considering
// lead time, consumption rate, and shelf life
// Uses: ROP = (average daily usage × lead time days) + safety stock
func (inv *Inventory) OptimalReorderPoint(avgDailyUsage float64, leadTimeDays int, safetyFactor float64) (float64, error) {
	if avgDailyUsage < 0 {
		return 0, errors.New("average daily usage must be non-negative")
	}
	if leadTimeDays < 0 {
		return 0, errors.New("lead time must be non-negative")
	}

	// Find minimum remaining shelf life among all units
	minShelfLife := math.MaxInt
	now := time.Now()
	for _, unit := range inv.Units {
		if unit.ExpiresAt.After(now) {
			daysUntilExpiry := int(unit.ExpiresAt.Sub(now).Hours() / 24)
			if daysUntilExpiry < minShelfLife {
				minShelfLife = daysUntilExpiry
			}
		}
	}

	if minShelfLife == math.MaxInt {
		minShelfLife = 35 // default shelf life
	}

	// ROP = (avg daily usage × lead time) + safety stock
	// Safety stock considers minimum shelf life as a buffer
	safetyStock := avgDailyUsage * float64(minShelfLife) * safetyFactor
	rop := avgDailyUsage*float64(leadTimeDays) + safetyStock

	return rop, nil
}

// ReorderQuantity calculates optimal order quantity using EOQ model
// EOQ = sqrt(2 × D × K / H)
// D = annual demand, K = ordering cost, H = holding cost per unit per year
func (inv *Inventory) ReorderQuantity(annualDemand float64, orderingCost float64, holdingCostPerUnit float64) (float64, error) {
	if annualDemand <= 0 {
		return 0, errors.New("annual demand must be positive")
	}
	if orderingCost <= 0 {
		return 0, errors.New("ordering cost must be positive")
	}
	if holdingCostPerUnit <= 0 {
		return 0, errors.New("holding cost must be positive")
	}

	// EOQ formula
	eoq := math.Sqrt(2*annualDemand*orderingCost) / holdingCostPerUnit
	return eoq, nil
}

// ReorderQuantityWithExpiry calculates reorder quantity considering expiry losses
// Adjusts EOQ based on historical waste rate
func (inv *Inventory) ReorderQuantityWithExpiry(annualDemand float64, orderingCost float64, holdingCostPerUnit float64, wasteRate float64) (float64, error) {
	eoq, err := inv.ReorderQuantity(annualDemand, orderingCost, holdingCostPerUnit)
	if err != nil {
		return 0, err
	}

	// Adjust for waste: order more if waste rate is high
	// Factor = 1 / (1 - wasteRate/100)
	if wasteRate >= 100 {
		return 0, errors.New("waste rate cannot be 100% or more")
	}

	adjustedEOQ := eoq / (1 - wasteRate/100)
	return adjustedEOQ, nil
}

// DaysUntilNextExpiry returns days until the next unit expires
func (inv *Inventory) DaysUntilNextExpiry() (int, bool) {
	now := time.Now()
	minDays := -1
	found := false

	for _, unit := range inv.Units {
		if unit.ExpiresAt.After(now) {
			days := int(unit.ExpiresAt.Sub(now).Hours() / 24)
			if !found || days < minDays {
				minDays = days
				found = true
			}
		}
	}

	return minDays, found
}

// IsExpiringSoon returns true if any unit expires within warningDays
func (inv *Inventory) IsExpiringSoon(warningDays int) bool {
	now := time.Now()
	for _, unit := range inv.Units {
		if unit.ExpiresAt.After(now) {
			daysUntilExpiry := int(unit.ExpiresAt.Sub(now).Hours() / 24)
			if daysUntilExpiry <= warningDays {
				return true
			}
		}
	}
	return false
}

// GetExpiringUnits returns units that will expire within warningDays
func (inv *Inventory) GetExpiringUnits(warningDays int) []BloodUnit {
	now := time.Now()
	expiring := make([]BloodUnit, 0)

	for _, unit := range inv.Units {
		if unit.ExpiresAt.After(now) {
			daysUntilExpiry := int(unit.ExpiresAt.Sub(now).Hours() / 24)
			if daysUntilExpiry <= warningDays {
				expiring = append(expiring, unit)
			}
		}
	}

	return expiring
}

// NewBloodUnit creates a new blood unit with calculated expiration date
func NewBloodUnit(bloodType BloodType, collectedAt time.Time, validDays int, units int) BloodUnit {
	expiresAt := collectedAt.AddDate(0, 0, validDays)
	return BloodUnit{
		Type:        bloodType,
		CollectedAt: collectedAt,
		ExpiresAt:   expiresAt,
		Units:       units,
		ValidDays:   validDays,
	}
}

// ParseBloodType parses a string like "A+", "AB-", "O+" into BloodType
func ParseBloodType(s string) (BloodType, error) {
	if len(s) < 2 {
		return BloodType{}, errors.New("invalid blood type string")
	}

	abo := ""
	rh := ""

	// Check for AB first (2 characters)
	if len(s) >= 2 && (s[:2] == "AB" || s[:2] == "ab") {
		abo = "AB"
		s = s[2:]
	} else {
		// Single letter ABO
		first := s[0]
		switch first {
		case 'A', 'a':
			abo = "A"
		case 'B', 'b':
			abo = "B"
		case 'O', 'o':
			abo = "O"
		default:
			return BloodType{}, errors.New("invalid ABO type: " + string(first))
		}
		s = s[1:]
	}

	// Parse Rh factor
	switch s {
	case "+", "POS", "pos":
		rh = "+"
	case "-", "NEG", "neg":
		rh = "-"
	default:
		return BloodType{}, errors.New("invalid Rh factor: " + s)
	}

	return BloodType{ABO: abo, Rh: rh}, nil
}

// String returns string representation of blood type (e.g., "A+")
func (bt BloodType) String() string {
	return bt.ABO + bt.Rh
}
