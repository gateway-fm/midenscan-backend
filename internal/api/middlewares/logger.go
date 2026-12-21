package middlewares

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
)

type responseWriter struct {
	http.ResponseWriter
	status int
	body   *bytes.Buffer
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.body != nil {
		rw.body.Write(b)
	}
	return rw.ResponseWriter.Write(b)
}

func Logger(logger clog.CLog, logBody bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := r.Context()
		var reqBody []byte
		if logBody && r.Body != nil {
			var err error
			reqBody, err = io.ReadAll(r.Body)
			if err != nil {
				logger.ErrorCtx(ctx, err, "failed to read request body")
			}

			r.Body = io.NopCloser(bytes.NewBuffer(reqBody))
		}

		rw := &responseWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}
		if logBody {
			rw.body = &bytes.Buffer{}
		}

		next.ServeHTTP(rw, r)

		fields := map[string]any{
			"method":   r.Method,
			"path":     r.URL.Path,
			"status":   rw.status,
			"duration": time.Since(start).String(),
		}

		if logBody {
			fields["request_body"] = string(reqBody)
			fields["response_body"] = rw.body.String()
		}

		ctx = logger.AddKeysValuesToCtx(ctx, fields)
		logger.InfoCtx(ctx, "http request log")
	})
}
