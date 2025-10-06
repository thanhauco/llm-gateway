package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Webhook struct {
	URL string
}

func (w *Webhook) Send(event string, data interface{}) error {
	payload := map[string]interface{}{
		"event": event,
		"data": data,
	}
	body, _ := json.Marshal(payload)
	_, err := http.Post(w.URL, "application/json", bytes.NewBuffer(body))
	return err
}
