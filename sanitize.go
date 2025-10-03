package main

import "strings"

func SanitizeResponse(text string) string {
	// Remove potential injection attempts
	text = strings.ReplaceAll(text, "<script>", "")
	text = strings.ReplaceAll(text, "</script>", "")
	return text
}
