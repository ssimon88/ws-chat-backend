// Package config
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App    app    `yaml:"app"`
	Logger logger `yaml:"logger"`
}

type app struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type logger struct {
	Level string `yaml:"level"`
}

func New(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config - New - ReadFile: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		return nil, fmt.Errorf("config - New - Unmarshal: %w", err)
	}

	return &cfg, nil
}
