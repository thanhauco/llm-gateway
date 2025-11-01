package main

import (
	"errors"
	"sync"
	"time"
)

type CircuitBreaker struct {
	mu          sync.Mutex
	failures    int
	lastFailure time.Time
	open        bool
}

func NewCircuitBreaker() *CircuitBreaker {
	return &CircuitBreaker{}
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()
	if cb.open && time.Since(cb.lastFailure) < 30*time.Second {
		cb.mu.Unlock()
		return ErrCircuitOpen
	}
	cb.mu.Unlock()

	err := fn()
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()
		if cb.failures >= 5 {
			cb.open = true
		}
	} else {
		cb.failures = 0
		cb.open = false
	}
	return err
}

var ErrCircuitOpen = errors.New("circuit breaker open")
