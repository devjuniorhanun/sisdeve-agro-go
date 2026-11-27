package httpresponse

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, writeErr := w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"Erro interno do servidor"}}` + "\n"))
		return errors.Join(fmt.Errorf("serializar resposta JSON: %w", err), writeErr)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(append(body, '\n'))
	if err != nil {
		return fmt.Errorf("escrever resposta JSON: %w", err)
	}
	return nil
}
