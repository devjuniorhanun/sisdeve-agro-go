package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/httpmiddleware"
)

func TestRecovery(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	failing := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("informacao-interna-teste")
	})
	handler := httpmiddleware.AccessLog(logger, httpmiddleware.Recovery(logger, failing))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusInternalServerError || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("resposta inesperada: %d", recorder.Code)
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
	if body.Error.Code != "INTERNAL_ERROR" || body.Error.Message != "Erro interno do servidor" {
		t.Fatalf("contrato inesperado: %+v", body)
	}
	logs := output.String()
	if !strings.Contains(logs, `"msg":"http_panic"`) || !strings.Contains(logs, `"status":500`) {
		t.Fatal("registros operacionais ausentes")
	}
	if strings.Contains(logs+recorder.Body.String(), "informacao-interna-teste") {
		t.Fatal("informação interna exposta")
	}
}

func TestRecoveryPreservesRoutes(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	handler := httpmiddleware.Recovery(logger, newRouter())
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{http.MethodGet, "/", http.StatusNotFound},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		if recorder.Code != tc.status {
			t.Fatalf("%s %s: status %d", tc.method, tc.path, recorder.Code)
		}
	}
	if output.Len() != 0 {
		t.Fatal("registro de panic inesperado")
	}
}

func TestRecoveryStartedResponse(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	handler := httpmiddleware.Recovery(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		panic("falha após início da resposta")
	}))
	recorder := httptest.NewRecorder()
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Fatal("resposta parcial não foi interrompida")
		}
		if recorder.Code != http.StatusOK || recorder.Body.Len() != 0 {
			t.Fatal("a resposta original foi alterada")
		}
	}()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
}
