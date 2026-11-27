package httpmiddleware

import (
	"log/slog"
	"net/http"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/httpresponse"
)

func Recovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &statusWriter{ResponseWriter: w}
		defer func() {
			failure := recover()
			if failure == nil {
				return
			}
			if err, ok := failure.(error); ok && err == http.ErrAbortHandler {
				panic(http.ErrAbortHandler)
			}
			logger.ErrorContext(r.Context(), "http_panic",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Bool("response_started", writer.status != 0),
			)
			if writer.status != 0 {
				panic(http.ErrAbortHandler)
			}
			for key := range writer.Header() {
				writer.Header().Del(key)
			}
			if err := httpresponse.Error(writer, http.StatusInternalServerError,
				"INTERNAL_ERROR", "Erro interno do servidor"); err != nil {
				panic(http.ErrAbortHandler)
			}
		}()
		next.ServeHTTP(writer, r)
	})
}
