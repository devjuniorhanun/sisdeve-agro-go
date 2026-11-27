package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadHTTPDefault(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "temporary")
	if err := os.Unsetenv("HTTP_ADDRESS"); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadHTTP()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != "127.0.0.1:8080" {
		t.Fatalf("endereço inesperado: %q", cfg.Address)
	}
}

func TestLoadHTTPConfigured(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "127.0.0.1:9090")
	cfg, err := LoadHTTP()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != "127.0.0.1:9090" {
		t.Fatalf("endereço inesperado: %q", cfg.Address)
	}
}

func TestLoadHTTPInvalid(t *testing.T) {
	addresses := []string{"", "localhost", "localhost:abc", "localhost:0", "localhost:65536"}
	for _, address := range addresses {
		t.Run(address, func(t *testing.T) {
			t.Setenv("HTTP_ADDRESS", address)
			if _, err := LoadHTTP(); err == nil {
				t.Fatalf("endereço inválido aceito: %q", address)
			}
		})
	}
}

func TestLoadEnv(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "temporary")
	if err := os.Unsetenv("HTTP_ADDRESS"); err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/.env"
	if err := os.WriteFile(path, []byte("HTTP_ADDRESS=127.0.0.1:9090\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := LoadEnv(path); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadHTTP()
	if err != nil || cfg.Address != "127.0.0.1:9090" {
		t.Fatalf("configuração: %+v, erro: %v", cfg, err)
	}
	t.Setenv("HTTP_ADDRESS", "127.0.0.1:8081")
	if err := LoadEnv(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("HTTP_ADDRESS"); got != "127.0.0.1:8081" {
		t.Fatalf("endereço inesperado: %q", got)
	}
}

func TestLoadEnvMissing(t *testing.T) {
	if err := LoadEnv(t.TempDir() + "/.env"); err != nil {
		t.Fatal(err)
	}
}

func TestLoadEnvInvalid(t *testing.T) {
	path := t.TempDir() + "/.env"
	if err := os.WriteFile(path, []byte("HTTP_ADDRESS=\"sem fechamento\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := LoadEnv(path); err == nil {
		t.Fatal("arquivo inválido aceito")
	}
}

func TestLoadHTTPTimeouts(t *testing.T) {
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "3s")
	t.Setenv("HTTP_READ_TIMEOUT", "12s")
	t.Setenv("HTTP_WRITE_TIMEOUT", "25s")
	t.Setenv("HTTP_IDLE_TIMEOUT", "1m")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "8s")
	t.Setenv("HTTP_ADDRESS", "127.0.0.1:8080")
	cfg, err := LoadHTTP()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ReadHeaderTimeout != 3*time.Second ||
		cfg.ReadTimeout != 12*time.Second ||
		cfg.WriteTimeout != 25*time.Second ||
		cfg.IdleTimeout != time.Minute ||
		cfg.ShutdownTimeout != 8*time.Second {
		t.Fatalf("prazos inesperados: %+v", cfg)
	}
}

func TestLoadHTTPTimeoutDefaults(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "127.0.0.1:8080")
	for _, key := range []string{"HTTP_READ_HEADER_TIMEOUT", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "HTTP_IDLE_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT"} {
		t.Setenv(key, "temporary")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := LoadHTTP()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ReadHeaderTimeout != 5*time.Second || cfg.ReadTimeout != 15*time.Second ||
		cfg.WriteTimeout != 30*time.Second || cfg.IdleTimeout != time.Minute ||
		cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("padrões inesperados: %+v", cfg)
	}
}

func TestLoadHTTPInvalidTimeout(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "127.0.0.1:8080")
	for _, key := range []string{"HTTP_READ_HEADER_TIMEOUT", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "HTTP_IDLE_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT"} {
		for _, value := range []string{"", "abc", "0s", "-1s"} {
			t.Run(key+"/"+value, func(t *testing.T) {
				t.Setenv(key, value)
				if _, err := LoadHTTP(); err == nil {
					t.Fatalf("prazo inválido aceito: %s=%q", key, value)
				}
			})
		}
	}
}

func TestLoadHTTPInconsistentTimeouts(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "127.0.0.1:8080")
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "20s")
	t.Setenv("HTTP_READ_TIMEOUT", "10s")
	if _, err := LoadHTTP(); err == nil {
		t.Fatal("prazos inconsistentes aceitos")
	}
}
