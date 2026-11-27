package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReadiness(t *testing.T) {
	cases := []struct {
		name      string
		method    string
		pingError error
		status    int
		code      string
		calls     int
	}{
		{"disponível", http.MethodGet, nil, http.StatusOK, "", 1},
		{"indisponível", http.MethodGet, errors.New("credencial-interna"), http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", 1},
		{"método inválido", http.MethodPost, nil, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			ping := func(ctx context.Context) error {
				calls++
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > 2*time.Second {
					t.Fatal("prazo de verificação inválido")
				}
				return tc.pingError
			}
			router := newRouter()
			registerReadiness(router, ping)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(tc.method, "/ready", nil))
			if response.Code != tc.status || calls != tc.calls {
				t.Fatalf("status=%d, chamadas=%d", response.Code, calls)
			}
			if !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") || strings.Contains(response.Body.String(), "credencial-interna") {
				t.Fatal("contrato ou segurança da resposta inválidos")
			}
			var body struct {
				Status string `json:"status"`
				Error  struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if tc.status == http.StatusOK && body.Status != "ready" {
				t.Fatal("estado de prontidão incorreto")
			}
			if body.Error.Code != tc.code {
				t.Fatalf("código de erro inesperado: %s", body.Error.Code)
			}
			if tc.status == http.StatusMethodNotAllowed && response.Header().Get("Allow") != "GET, HEAD" {
				t.Fatal("cabeçalho Allow incorreto")
			}
			health := httptest.NewRecorder()
			router.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
			if health.Code != http.StatusOK || calls != tc.calls {
				t.Fatal("a saúde do processo não deve consultar o banco")
			}
		})
	}
}
