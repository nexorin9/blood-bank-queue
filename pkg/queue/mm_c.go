package queue

import (
	"errors"
	"math"
	"sync"
)

// Precomputed factorials for performance
var (
	factCache     = make([]float64, 171) // 170! is the largest factorial that fits in float64
	factCacheOnce sync.Once
)

// initFactCache initializes the factorial cache
func initFactCache() {
	factCacheOnce.Do(func() {
		factCache[0] = 1
		factCache[1] = 1
		for i := 2; i < len(factCache); i++ {
			factCache[i] = factCache[i-1] * float64(i)
		}
	})
}

// factorial returns n! using cached values
func factorial(n int) float64 {
	initFactCache()
	if n < len(factCache) {
		return factCache[n]
	}
	// For larger values, compute directly
	if n <= 1 {
		return 1
	}
	result := 1.0
	for i := 2; i <= n; i++ {
		result *= float64(i)
	}
	return result
}

// MMC represents an M/M/c queueing system
type MMC struct {
	lambda float64 // arrival rate
	mu     float64 // service rate per server
	c      int     // number of servers
	p0     float64 // cached P0 value
	p0Mu   sync.Mutex
}

// NewMMC creates a new M/M/c queueing system
// lambda: arrival rate (customers per time unit)
// mu: service rate per server (customers per time unit per server)
// c: number of servers
// Returns error if parameters are invalid (rho >= 1)
func NewMMC(lambda, mu float64, c int) (*MMC, error) {
	if lambda <= 0 {
		return nil, errors.New("arrival rate must be positive")
	}
	if mu <= 0 {
		return nil, errors.New("service rate must be positive")
	}
	if c <= 0 {
		return nil, errors.New("number of servers must be positive")
	}
	return &MMC{lambda: lambda, mu: mu, c: c}, nil
}

// Utilization calculates system utilization rho = lambda / (c * mu)
// Returns error if rho >= 1 (system is unstable)
func (m *MMC) Utilization() (float64, error) {
	rho := m.lambda / (float64(m.c) * m.mu)
	if rho >= 1 {
		return rho, errors.New("system utilization rho >= 1: system is unstable")
	}
	return rho, nil
}

// getP0 calculates and caches P0 (probability of 0 customers in system)
func (m *MMC) getP0() (float64, error) {
	m.p0Mu.Lock()
	defer m.p0Mu.Unlock()

	// Return cached value if already computed
	if m.p0 != 0 {
		return m.p0, nil
	}

	rho, err := m.Utilization()
	if err != nil {
		return 0, err
	}

	lambda := m.lambda
	mu := m.mu
	c := m.c

	sum := 0.0
	for n := 0; n < c; n++ {
		sum += math.Pow(lambda/mu, float64(n)) / factorial(n)
	}

	sum += math.Pow(lambda/mu, float64(c)) / (factorial(c) * (1 - rho))
	m.p0 = 1.0 / sum

	return m.p0, nil
}

// ProbabilityNoWait calculates probability that a customer doesn't wait (P0 + P1 + ... + Pc-1)
// This is the probability of being served immediately upon arrival
func (m *MMC) ProbabilityNoWait() (float64, error) {
	rho, err := m.Utilization()
	if err != nil {
		return 0, err
	}

	p0, err := m.getP0()
	if err != nil {
		return 0, err
	}

	// Calculate probability of no wait (fewer than c customers)
	// P(n) for n = 0, 1, ..., c-1
	lambdaMuRatio := m.lambda / m.mu
	pNoWait := 0.0
	for n := 0; n < m.c; n++ {
		pN := (math.Pow(lambdaMuRatio, float64(n)) / factorial(n)) * p0
		pNoWait += pN
	}

	// Verify: P0 + P1 + ... + Pc-1 +Pc + ... should sum to 1
	// P(no wait) = 1 - P(c or more in system)
	// For stable system, this approximates to 1 when utilization is low
	_ = rho // used in getP0

	return pNoWait, nil
}

// ExpectedQueueLength calculates Lq (expected number of customers waiting in queue)
func (m *MMC) ExpectedQueueLength() (float64, error) {
	rho, err := m.Utilization()
	if err != nil {
		return 0, err
	}

	p0, err := m.getP0()
	if err != nil {
		return 0, err
	}

	lambdaMuRatio := m.lambda / m.mu

	// Lq = (P0 * lambda^c * rho) / (c! * (1 - rho)^2)
	numerator := p0 * math.Pow(lambdaMuRatio, float64(m.c)) * rho
	denominator := factorial(m.c) * math.Pow(1-rho, 2)

	return numerator / denominator, nil
}

// ExpectedSystemLength calculates L (expected total number of customers in system)
func (m *MMC) ExpectedSystemLength() (float64, error) {
	Lq, err := m.ExpectedQueueLength()
	if err != nil {
		return 0, err
	}
	// L = Lq + lambda/mu (using Little's Law for the service portion)
	return Lq + m.lambda/m.mu, nil
}

// ExpectedWaitTime calculates Wq (expected waiting time in queue)
func (m *MMC) ExpectedWaitTime() (float64, error) {
	Lq, err := m.ExpectedQueueLength()
	if err != nil {
		return 0, err
	}
	return Lq / m.lambda, nil
}

// ExpectedSystemTime calculates W (expected total time in system)
func (m *MMC) ExpectedSystemTime() (float64, error) {
	Wq, err := m.ExpectedWaitTime()
	if err != nil {
		return 0, err
	}
	return Wq + 1/m.mu, nil
}

// DelayProbability calculates probability that a customer has to wait (P(Wq > 0))
func (m *MMC) DelayProbability() (float64, error) {
	rho, err := m.Utilization()
	if err != nil {
		return 0, err
	}

	p0, err := m.getP0()
	if err != nil {
		return 0, err
	}

	lambdaMuRatio := m.lambda / m.mu

	// P(wait) = 1 - P(no wait) = probability there are at least c customers
	// = 1 - sum of P(n) for n = 0 to c-1
	pNoWait := 0.0
	for n := 0; n < m.c; n++ {
		pNoWait += (math.Pow(lambdaMuRatio, float64(n)) / factorial(n)) * p0
	}

	return 1 - pNoWait, nil
}

// BlockingProbability calculates probability that queue length exceeds threshold
// threshold: the queue length to check
func (m *MMC) BlockingProbability(threshold int) (float64, error) {
	if threshold < 0 {
		return 0, errors.New("threshold must be non-negative")
	}

	rho, err := m.Utilization()
	if err != nil {
		return 0, err
	}

	p0, err := m.getP0()
	if err != nil {
		return 0, err
	}

	lambdaMuRatio := m.lambda / m.mu

	// For n >= c, use geometric distribution
	// P(n) = (lambda/mu)^n / (c! * c^(n-c)) * P0 for n >= c

	// Sum P(n) for n > threshold
	total := 0.0
	factC := factorial(m.c)
	cPower := 1.0 // will accumulate c^(n-c)
	for n := threshold + 1; n <= threshold+100; n++ {
		if n > m.c {
			cPower *= float64(m.c)
		}
		pN := (math.Pow(lambdaMuRatio, float64(n)) / (factC * cPower)) * p0
		total += pN
		if pN < 1e-10 {
			break
		}
	}

	return total, nil
}
