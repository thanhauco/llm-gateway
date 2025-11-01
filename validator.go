package main

import (
	"errors"
	"strings"
)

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

func ValidateRequest(req Request) error {
	if len(req.Messages) == 0 {
		return errors.New("messages cannot be empty")
	}
	if req.Model == "" {
		return errors.New("model is required")
	}
	return nil
}
