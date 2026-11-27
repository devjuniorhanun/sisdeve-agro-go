package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/config"
	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/database"
	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/httpresponse"
)

func newRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("/health", methodNotAllowedHandler)
	mux.HandleFunc("/", notFoundHandler)
	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if err := httpresponse.JSON(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		log.Printf("falha ao escrever resposta de saúde: %v", err)
	}
}

func methodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET, HEAD")
	if err := httpresponse.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Método não permitido"); err != nil {
		log.Printf("falha ao escrever erro HTTP: %v", err)
	}
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	if err := httpresponse.Error(w, http.StatusNotFound, "NOT_FOUND", "Recurso não encontrado"); err != nil {
		log.Printf("falha ao escrever erro HTTP: %v", err)
	}
}

func run() error {
	if err := config.LoadEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.LoadHTTP()
	if err != nil {
		return err
	}
	dbCfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := database.Open(ctx, dbCfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Print("Sisdeve - Agro: PostgreSQL conectado")
	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return fmt.Errorf("abrir porta HTTP: %w", err)
	}
	defer listener.Close()
	router := newRouter()
	registerReadiness(router, pool.Ping)
	server := newServer(cfg, router)
	log.Printf("Sisdeve - Agro: servidor em %s", listener.Addr())
	if err := serve(ctx, server, listener, cfg.ShutdownTimeout); err != nil {
		return err
	}
	log.Print("Sisdeve - Agro: servidor encerrado")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
