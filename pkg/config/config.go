// Package config
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App        app        `yaml:"app"`
	Logger     logger     `yaml:"logger"`
	Database   database   `yaml:"database"`
	HTTPServer httpserver `yaml:"httpserver"`
	Token      token      `yaml:"token"`
}

type app struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type logger struct {
	Level string `yaml:"level"`
}

type database struct {
	URL string `yaml:"url"`

	IdleTime int `yaml:"idleTime"`
	Lifetime int `yaml:"lifetime"`
	MaxOpen  int `yaml:"maxOpen"`
	MaxIdle  int `yaml:"maxIdle"`

	Timeout int `yaml:"timeout"`
}

type token struct {
	Secret  string `yaml:"secret"`
	Expires int    `yaml:"expires"`
}

type httpserver struct {
	Host            string `yaml:"host"`
	Port            string `yaml:"port"`
	ShutdownTimeout int    `yaml:"shutdownTimeout"`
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
