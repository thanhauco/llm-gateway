package main

import "sync"

type CostTracker struct {
	mu    sync.Mutex
	total float64
	by    map[string]float64
}

func NewCostTracker() *CostTracker {
	return &CostTracker{by: make(map[string]float64)}
}

func (ct *CostTracker) Track(provider string, tokens int) {
	cost := float64(tokens) * 0.00002 // rough estimate
	ct.mu.Lock()
	ct.total += cost
	ct.by[provider] += cost
	ct.mu.Unlock()
}

func (ct *CostTracker) Get() (float64, map[string]float64) {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	return ct.total, ct.by
}
