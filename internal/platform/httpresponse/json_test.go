package httpresponse

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := JSON(recorder, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("resposta inesperada: %d %v", recorder.Code, recorder.Header())
	}
	var body map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("corpo inesperado: %v", body)
	}
}

func TestJSONEncodingFailure(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := JSON(recorder, http.StatusOK, make(chan int)); err == nil {
		t.Fatal("esperava erro de serialização")
	}
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status inesperado: %d", recorder.Code)
	}
	var body map[string]map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"]["code"] != "INTERNAL_ERROR" || body["error"]["message"] != "Erro interno do servidor" {
		t.Fatalf("erro inesperado: %v", body)
	}
}
