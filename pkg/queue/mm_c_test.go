package queue

import (
	"math"
	"testing"
)

func TestNewMMC(t *testing.T) {
	_, err := NewMMC(4, 1, 3)
	if err != nil {
		t.Errorf("NewMMC(4, 1, 3) failed: %v", err)
	}
}

func TestNewMMCInvalid(t *testing.T) {
	tests := []struct {
		lambda float64
		mu     float64
		c      int
	}{
		{0, 1, 3},
		{-1, 1, 3},
		{4, 0, 3},
		{4, -1, 3},
		{4, 1, 0},
		{4, 1, -1},
	}

	for _, tc := range tests {
		_, err := NewMMC(tc.lambda, tc.mu, tc.c)
		if err == nil {
			t.Errorf("NewMMC(%v, %v, %v) expected error, got nil", tc.lambda, tc.mu, tc.c)
		}
	}
}

func TestUtilization(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	rho, err := m.Utilization()
	if err != nil {
		t.Errorf("Utilization() failed: %v", err)
	}
	expected := 3.0 / 4.0 // rho = lambda / (c * mu) = 3 / 4 = 0.75
	if math.Abs(rho-expected) > 0.001 {
		t.Errorf("Utilization() = %v, want %v", rho, expected)
	}
}

func TestUtilizationUnstable(t *testing.T) {
	// lambda=4, mu=1, c=3 => rho=1.333 >= 1 => should error
	m, _ := NewMMC(4, 1, 3)
	_, err := m.Utilization()
	if err == nil {
		t.Errorf("Utilization() with rho>1 should return error")
	}
}

func TestExpectedQueueLength(t *testing.T) {
	// Use a stable system: lambda=3, mu=1, c=4 => rho=0.75
	m, _ := NewMMC(3, 1, 4)
	Lq, err := m.ExpectedQueueLength()
	if err != nil {
		t.Errorf("ExpectedQueueLength() failed: %v", err)
	}
	// Lq should be positive for rho < 1
	if Lq < 0 {
		t.Errorf("ExpectedQueueLength() = %v, want >= 0", Lq)
	}
}

func TestExpectedSystemLength(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	L, err := m.ExpectedSystemLength()
	if err != nil {
		t.Errorf("ExpectedSystemLength() failed: %v", err)
	}
	if L < 0 {
		t.Errorf("ExpectedSystemLength() = %v, want >= 0", L)
	}
}

func TestExpectedWaitTime(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	Wq, err := m.ExpectedWaitTime()
	if err != nil {
		t.Errorf("ExpectedWaitTime() failed: %v", err)
	}
	if Wq < 0 {
		t.Errorf("ExpectedWaitTime() = %v, want >= 0", Wq)
	}
}

func TestExpectedSystemTime(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	W, err := m.ExpectedSystemTime()
	if err != nil {
		t.Errorf("ExpectedSystemTime() failed: %v", err)
	}
	if W < 0 {
		t.Errorf("ExpectedSystemTime() = %v, want >= 0", W)
	}
}

func TestDelayProbability(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	prob, err := m.DelayProbability()
	if err != nil {
		t.Errorf("DelayProbability() failed: %v", err)
	}
	if prob < 0 || prob > 1 {
		t.Errorf("DelayProbability() = %v, want between 0 and 1", prob)
	}
}

func TestProbabilityNoWait(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	prob, err := m.ProbabilityNoWait()
	if err != nil {
		t.Errorf("ProbabilityNoWait() failed: %v", err)
	}
	if prob < 0 || prob > 1 {
		t.Errorf("ProbabilityNoWait() = %v, want between 0 and 1", prob)
	}
}

func TestBlockingProbability(t *testing.T) {
	m, _ := NewMMC(3, 1, 4)
	prob, err := m.BlockingProbability(5)
	if err != nil {
		t.Errorf("BlockingProbability(5) failed: %v", err)
	}
	if prob < 0 || prob > 1 {
		t.Errorf("BlockingProbability(5) = %v, want between 0 and 1", prob)
	}
}

func TestMMcSingleServer(t *testing.T) {
	// M/M/1 case: lambda=2, mu=3, c=1
	m, _ := NewMMC(2, 3, 1)
	Lq, err := m.ExpectedQueueLength()
	if err != nil {
		t.Errorf("ExpectedQueueLength() M/M/1 failed: %v", err)
	}
	// For M/M/1: Lq = rho^2 / (1 - rho) = (2/3)^2 / (1/3) = 4/3
	expected := 4.0 / 3.0
	if math.Abs(Lq-expected) > 0.01 {
		t.Errorf("ExpectedQueueLength() M/M/1 = %v, want %v", Lq, expected)
	}
}

func TestFull负荷(t *testing.T) {
	// rho = 1 (full load) should error
	m, _ := NewMMC(3, 1, 3) // rho = 3/(3*1) = 1
	_, err := m.Utilization()
	if err == nil {
		t.Errorf("rho=1 should return error")
	}
}
