package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	reqCount = promauto.NewCounter(prometheus.CounterOpts{
		Name: "requests_total",
	})
	reqDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name: "request_duration_seconds",
	})
)
