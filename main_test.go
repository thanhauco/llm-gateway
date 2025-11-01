package main

import "testing"

func TestValidateAPIKey(t *testing.T) {
	if !ValidateAPIKey("sk-1234567890123456789012345") {
		t.Error("Valid key should pass")
	}
	if ValidateAPIKey("short") {
		t.Error("Short key should fail")
	}
}

func TestCountTokens(t *testing.T) {
	count := CountTokens("hello world test")
	if count < 1 {
		t.Error("Token count should be > 0")
	}
}

func TestSanitizeResponse(t *testing.T) {
	clean := SanitizeResponse("hello<script>alert(1)</script>")
	if clean == "hello<script>alert(1)</script>" {
		t.Error("Should sanitize script tags")
	}
}
