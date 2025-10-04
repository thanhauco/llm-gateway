package main

import "strings"

func CountTokens(text string) int {
	// Rough approximation: 1 token ≈ 4 chars
	return len(text) / 4
}

func EstimateCost(tokens int, model string) float64 {
	rates := map[string]float64{
		"gpt-4": 0.00003,
		"gpt-3.5": 0.000002,
		"gemini": 0.000001,
	}
	return float64(tokens) * rates[model]
}
