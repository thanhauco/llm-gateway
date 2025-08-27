package main

import "strings"

func ValidateAPIKey(key string) bool {
	if key == "" {
		return false
	}
	if len(key) < 20 {
		return false
	}
	if strings.HasPrefix(key, "sk-") || strings.HasPrefix(key, "Bearer ") {
		return true
	}
	return false
}
