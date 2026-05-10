package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type ServerConfig struct {
	Server   string `json:"server"`
	Port     int    `json:"port"`
	Login    string `json:"login"`
	Password string `json:"password"`
}

type Config struct {
	Source      ServerConfig `json:"source"`
	Destination ServerConfig `json:"destination"`
}

func (s *ServerConfig) String() string {
	return fmt.Sprintf("%s:%d (Login: %s)", s.Server, s.Port, s.Login)
}

func (c *Config) String() string {
	return fmt.Sprintf(
		"Config {\n  Source:      %s\n  Destination: %s\n}",
		c.Source.String(),
		c.Destination.String(),
	)
}

func (sc *ServerConfig) validate() error {
	if sc.Server == "" {
		return fmt.Errorf("server is required")
	}
	if sc.Port == 0 {
		return fmt.Errorf("port is required")
	}
	if sc.Login == "" {
		return fmt.Errorf("login is required")
	}
	if sc.Password == "" {
		return fmt.Errorf("password is required")
	}
	return nil

}

func (c Config) validate() error {
	if err := c.Source.validate(); err != nil {
		return fmt.Errorf("source config invalid: %w", err)
	}
	if err := c.Destination.validate(); err != nil {
		return fmt.Errorf("destination config invalid: %w", err)
	}
	return nil
}

func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	if err := config.validate(); err != nil {
		return nil, err
	}

	return &config, nil
}
