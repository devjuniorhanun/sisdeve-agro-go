package database

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/config"
)

func TestOpenInvalidURL(t *testing.T) {
	cfg := config.DatabaseConfig{URL: "postgres://user:secret-test@localhost:invalid/db", ConnectTimeout: time.Second}
	pool, err := Open(context.Background(), cfg)
	if pool != nil {
		pool.Close()
		t.Fatal("pool inesperado")
	}
	if err == nil {
		t.Fatal("erro esperado")
	}
	if strings.Contains(err.Error(), "secret-test") {
		t.Fatal("credencial exposta")
	}
}
