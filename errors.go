package main

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrRateLimit = errors.New("rate limit exceeded")
	ErrProviderDown = errors.New("provider unavailable")
	ErrTimeout = errors.New("request timeout")
	ErrInvalidKey = errors.New("invalid api key")
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
