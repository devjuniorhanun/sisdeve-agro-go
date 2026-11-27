package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/httpresponse"
)

const readinessTimeout = 2 * time.Second

func registerReadiness(router *http.ServeMux, ping func(context.Context) error) {
	router.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()
		if err := ping(ctx); err != nil {
			slog.Warn("PostgreSQL indisponível na verificação de prontidão")
			if err := httpresponse.Error(w, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Banco de dados indisponível"); err != nil {
				slog.Error("falha ao escrever resposta de prontidão")
			}
			return
		}
		if err := httpresponse.JSON(w, http.StatusOK, map[string]string{"status": "ready"}); err != nil {
			slog.Error("falha ao escrever resposta de prontidão")
		}
	})
	router.HandleFunc("/ready", methodNotAllowedHandler)
}
