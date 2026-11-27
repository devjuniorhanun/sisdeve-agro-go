package config

import (
	"testing"
	"time"
)

func TestLoadDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://sisdeve_agro@127.0.0.1:5432/sisdeve_agro")
	t.Setenv("DATABASE_CONNECT_TIMEOUT", "3s")
	cfg, err := LoadDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.URL != "postgres://sisdeve_agro@127.0.0.1:5432/sisdeve_agro" || cfg.ConnectTimeout != 3*time.Second {
		t.Fatal("configuração de banco inesperada")
	}
}

func TestLoadDatabaseInvalid(t *testing.T) {
	for _, tc := range []struct{ url, timeout string }{{"", "5s"}, {"postgres://localhost/sisdeve_agro", "0s"}, {"postgres://localhost/sisdeve_agro", "invalid"}} {
		t.Setenv("DATABASE_URL", tc.url)
		t.Setenv("DATABASE_CONNECT_TIMEOUT", tc.timeout)
		if _, err := LoadDatabase(); err == nil {
			t.Fatal("configuração inválida aceita")
		}
	}
}
