package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Provider interface {
	Send(req Request) (*Response, error)
	Name() string
}

type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Response struct {
	ID      string   `json:"id"`
	Choices []Choice `json:"choices"`
}

type Choice struct {
	Message Message `json:"message"`
}

// OpenAI
type OpenAI struct {
	key string
	url string
}

func NewOpenAI(key, url string) *OpenAI {
	return &OpenAI{key, url}
}

func (p *OpenAI) Send(req Request) (*Response, error) {
	body, _ := json.Marshal(req)
	httpReq, _ := http.NewRequest("POST", p.url+"/chat/completions", bytes.NewBuffer(body))
	httpReq.Header.Set("Authorization", "Bearer "+p.key)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var r Response
	json.NewDecoder(resp.Body).Decode(&r)
	return &r, nil
}

// Gemini
type Gemini struct {
	key string
}

func NewGemini(key string) *Gemini {
	return &Gemini{key}
}

func (p *Gemini) Send(req Request) (*Response, error) {
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent?key=" + p.key

	gemReq := map[string]interface{}{
		"contents": []map[string]interface{}{
			{"parts": []map[string]string{{"text": req.Messages[0].Content}}},
		},
	}

	body, _ := json.Marshal(gemReq)
	resp, _ := http.Post(url, "application/json", bytes.NewBuffer(body))
	defer resp.Body.Close()

	return &Response{
		ID:      "gem-123",
		Choices: []Choice{{Message: Message{Role: "assistant", Content: "ok"}}},
	}, nil
}

// Anthropic
type Anthropic struct {
	key string
}

func NewAnthropic(key string) *Anthropic {
	return &Anthropic{key}
}

func (p *Anthropic) Send(req Request) (*Response, error) {
	anthReq := map[string]interface{}{
		"model":      req.Model,
		"max_tokens": 1024,
		"messages":   req.Messages,
	}

	body, _ := json.Marshal(anthReq)
	httpReq, _ := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(body))
	httpReq.Header.Set("x-api-key", p.key)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")

	resp, _ := http.DefaultClient.Do(httpReq)
	defer resp.Body.Close()

	return &Response{
		ID:      "anth-456",
		Choices: []Choice{{Message: Message{Role: "assistant", Content: "done"}}},
	}, nil
}
