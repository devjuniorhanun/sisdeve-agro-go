package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type HTTPConfig struct {
	Address           string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

func LoadHTTP() (HTTPConfig, error) {
	address, exists := os.LookupEnv("HTTP_ADDRESS")
	if !exists {
		address = "127.0.0.1:8080"
	}
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return HTTPConfig{}, fmt.Errorf("HTTP_ADDRESS inválido: %w", err)
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return HTTPConfig{}, fmt.Errorf("HTTP_ADDRESS: porta deve estar entre 1 e 65535")
	}
	cfg := HTTPConfig{Address: address}
	settings := []struct {
		key      string
		fallback time.Duration
		target   *time.Duration
	}{
		{"HTTP_READ_HEADER_TIMEOUT", 5 * time.Second, &cfg.ReadHeaderTimeout},
		{"HTTP_READ_TIMEOUT", 15 * time.Second, &cfg.ReadTimeout},
		{"HTTP_WRITE_TIMEOUT", 30 * time.Second, &cfg.WriteTimeout},
		{"HTTP_IDLE_TIMEOUT", time.Minute, &cfg.IdleTimeout},
		{"HTTP_SHUTDOWN_TIMEOUT", 10 * time.Second, &cfg.ShutdownTimeout},
	}
	for _, setting := range settings {
		value, err := loadDuration(setting.key, setting.fallback)
		if err != nil {
			return HTTPConfig{}, err
		}
		*setting.target = value
	}
	if cfg.ReadHeaderTimeout > cfg.ReadTimeout {
		return HTTPConfig{}, fmt.Errorf("HTTP_READ_HEADER_TIMEOUT não pode superar HTTP_READ_TIMEOUT")
	}
	return cfg, nil
}

func loadDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw, exists := os.LookupEnv(key)
	if !exists {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s inválido: %w", key, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s deve ser positivo", key)
	}
	return value, nil
}

func LoadEnv(path string) error {
	err := godotenv.Load(path)
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("carregar configuração %s: %w", path, err)
}
