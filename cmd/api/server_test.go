package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/config"
)

func TestNewServer(t *testing.T) {
	cfg := config.HTTPConfig{
		Address:           "127.0.0.1:8080",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		ShutdownTimeout:   10 * time.Second,
	}
	server := newServer(cfg, newRouter())
	if server.Addr != cfg.Address || server.Handler == nil ||
		server.ReadHeaderTimeout != cfg.ReadHeaderTimeout ||
		server.ReadTimeout != cfg.ReadTimeout ||
		server.WriteTimeout != cfg.WriteTimeout ||
		server.IdleTimeout != cfg.IdleTimeout {
		t.Fatalf("servidor configurado incorretamente: %+v", server)
	}
}

func TestServeShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := newServer(config.HTTPConfig{}, newRouter())
	defer server.Close()
	done := make(chan error, 1)
	go func() { done <- serve(ctx, server, listener, 2*time.Second) }()
	client := &http.Client{Timeout: 2 * time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + listener.Addr().String() + "/health")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status inesperado: %d", response.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("servidor não encerrou")
	}
}
