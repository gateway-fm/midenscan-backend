package middlewares

import (
	"net/http"
)

const (
	headerOrigin                        = "Origin"
	headerAccessControlAllowOrigin      = "Access-Control-Allow-Origin"
	headerAccessControlAllowMethods     = "Access-Control-Allow-Methods"
	headerAccessControlAllowHeaders     = "Access-Control-Allow-Headers"
	headerAccessControlAllowCredentials = "Access-Control-Allow-Credentials"
	headerAccessControlMaxAge           = "Access-Control-Max-Age"

	allowedMethods     = "GET, POST, OPTIONS"
	allowedHeaders     = "Accept, Authorization, Content-Type"
	allowedCredentials = "true"
	maxAge             = "300"
)

func CORS(allowedOrigins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get(headerOrigin)
		for _, allowed := range allowedOrigins {
			if origin != allowed {
				continue
			}
			w.Header().Set(headerAccessControlAllowOrigin, origin)
			w.Header().Set(headerAccessControlAllowMethods, allowedMethods)
			w.Header().Set(headerAccessControlAllowHeaders, allowedHeaders)
			w.Header().Set(headerAccessControlAllowCredentials, allowedCredentials)
			w.Header().Set(headerAccessControlMaxAge, maxAge)
			break
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
