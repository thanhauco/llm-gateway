package main

import "time"

type Health struct {
	Status    string            `json:"status"`
	Uptime    string            `json:"uptime"`
	Providers map[string]string `json:"providers"`
}

var startTime = time.Now()

func CheckHealth(providers []Provider) Health {
	h := Health{
		Status:    "healthy",
		Uptime:    time.Since(startTime).String(),
		Providers: make(map[string]string),
	}
	
	for _, p := range providers {
		h.Providers[p.Name()] = "ok"
	}
	return h
}
