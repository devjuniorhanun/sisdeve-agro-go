package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type DatabaseConfig struct {
	URL            string
	ConnectTimeout time.Duration
}

func LoadDatabase() (DatabaseConfig, error) {
	url := os.Getenv("DATABASE_URL")
	if strings.TrimSpace(url) == "" {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL é obrigatória")
	}
	timeout, err := loadDuration("DATABASE_CONNECT_TIMEOUT", 5*time.Second)
	if err != nil {
		return DatabaseConfig{}, err
	}
	return DatabaseConfig{URL: url, ConnectTimeout: timeout}, nil
}
