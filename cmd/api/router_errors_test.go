package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouterErrors(t *testing.T) {
	cases := []struct {
		name, method, path   string
		status               int
		code, message, allow string
	}{
		{"rota inexistente", http.MethodGet, "/", http.StatusNotFound, "NOT_FOUND", "Recurso não encontrado", ""},
		{"método inválido", http.MethodPost, "/health", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Método não permitido", "GET, HEAD"},
		{"rota inexistente com POST", http.MethodPost, "/", http.StatusNotFound, "NOT_FOUND", "Recurso não encontrado", ""},
	}
	router := newRouter()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			if recorder.Code != tc.status {
				t.Fatalf("status: obtido %d, esperado %d", recorder.Code, tc.status)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type inesperado: %s", got)
			}
			if got := recorder.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow: obtido %q, esperado %q", got, tc.allow)
			}
			var body struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != tc.code || body.Error.Message != tc.message {
				t.Fatalf("erro inesperado: %+v", body.Error)
			}
		})
	}
}
