package main

import (
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Port      string           `yaml:"port"`
	Providers []ProviderConfig `yaml:"providers"`
}

type ProviderConfig struct {
	Name   string `yaml:"name"`
	Type   string `yaml:"type"`
	APIKey string `yaml:"api_key"`
	URL    string `yaml:"url"`
}

func LoadConfig(path string) (*Config, error) {
	data, _ := os.ReadFile(path)
	var cfg Config
	yaml.Unmarshal(data, &cfg)
	if p := os.Getenv("PORT"); p != "" {
		cfg.Port = p
	}
	return &cfg, nil
}
