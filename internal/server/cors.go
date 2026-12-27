package server

import (
	"net/http"
	"slices"
)

// cors lets browser apps on the given origins call the API. "*" allows
// every origin. That is safe because logins use the Authorization header,
// which browsers never add by themselves, and not cookies.
func cors(origins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		allowed := origin
		if slices.Contains(origins, "*") {
			allowed = "*"
		}
		if origin != "" && (allowed == "*" || slices.Contains(origins, origin)) {
			w.Header().Set("Access-Control-Allow-Origin", allowed)
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Last-Event-ID")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
