package httpresponse

import "net/http"

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

func Error(w http.ResponseWriter, status int, code, message string) error {
	body := errorResponse{
		Error: errorDetail{Code: code, Message: message},
	}
	return JSON(w, status, body)
}
