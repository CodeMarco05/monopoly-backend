package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	tests := []struct {
		origins []string
		want    string
	}{
		{nil, ""},
		{[]string{"http://app.test"}, "http://app.test"},
		{[]string{"http://other.test"}, ""},
		{[]string{"*"}, "*"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodOptions, "/games", nil)
		req.Header.Set("Origin", "http://app.test")
		req.Header.Set("Access-Control-Request-Method", "GET")
		rec := httptest.NewRecorder()
		cors(tt.origins, http.NotFoundHandler()).ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.want {
			t.Errorf("origins %v: allow %q, want %q", tt.origins, got, tt.want)
		}
	}
}
