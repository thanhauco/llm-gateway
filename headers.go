package main

import "net/http"

func SetCustomHeaders(h http.Header, custom map[string]string) {
	for k, v := range custom {
		h.Set(k, v)
	}
}

func GetStandardHeaders() map[string]string {
	return map[string]string{
		"X-Gateway-Version": "1.0",
		"X-Powered-By": "llm-gateway",
	}
}
