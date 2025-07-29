package main

import (
	"math"
	"time"
)

func Retry(fn func() error, max int) error {
	for i := 0; i <= max; i++ {
		if err := fn(); err == nil {
			return nil
		} else if i < max {
			time.Sleep(time.Duration(math.Pow(2, float64(i))) * 100 * time.Millisecond)
		}
	}
	return fn()
}
