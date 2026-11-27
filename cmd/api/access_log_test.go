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

func TestAccessLog(t *testing.T) {

	cases := []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{http.MethodGet, "/", http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {

			var output bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&output, nil))

			handler := httpmiddleware.AccessLog(logger, newRouter())
			request := httptest.NewRequest(tc.method, tc.path+"?token=segredo-teste", nil)

			request.Header.Set("Authorization", "Bearer credencial-teste")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			if recorder.Code != tc.status || recorder.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("resposta inesperada: %d", recorder.Code)
			}

			var entry struct {
				Message  string `json:"msg"`
				Method   string `json:"method"`
				Path     string `json:"path"`
				Status   int    `json:"status"`
				Duration *int64 `json:"duration_ms"`
			}
			if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}

			if entry.Message != "http_request" || entry.Method != tc.method || entry.Path != tc.path || entry.Status != tc.status || entry.Duration == nil || *entry.Duration < 0 {
				t.Fatalf("registro inesperado: %+v", entry)
			}

			if strings.Contains(output.String(), "segredo-teste") || strings.Contains(output.String(), "credencial-teste") {
				t.Fatal("registro contém informação sensível")
			}
		})
	}
}
