package server

import (
	"net/http"

	"github.com/CodeMarco05/monopoly-backend/internal/handler"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /loans/quote", handler.LoanQuote)
	return mux
}
