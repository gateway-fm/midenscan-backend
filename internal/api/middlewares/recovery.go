package middlewares

import (
	"fmt"
	"net/http"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
)

const (
	errorMessageInternal       = "Internal Server Error"
	logMessagePanicRecovered   = "panic recovered in http handler"
	logMessageFailedWriteError = "failed to write error response after panic"
)

func Recovery(logger clog.CLog, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				logger.ErrorCtx(r.Context(), fmt.Errorf("panic: %v", err), logMessagePanicRecovered)
				w.WriteHeader(http.StatusInternalServerError)
				if _, writeErr := w.Write([]byte(errorMessageInternal)); writeErr != nil {
					logger.ErrorCtx(r.Context(), writeErr, logMessageFailedWriteError)
				}
			}
		}()

		next.ServeHTTP(w, r)
	})
}
