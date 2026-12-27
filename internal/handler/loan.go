package handler

import (
	"net/http"
	"strconv"

	"github.com/CodeMarco05/monopoly-backend/internal/loan"
)

// LoanQuote answers GET /loans/quote?amount=500&rounds=10.
func LoanQuote(w http.ResponseWriter, r *http.Request) {
	amount, errAmount := strconv.Atoi(r.URL.Query().Get("amount"))
	rounds, errRounds := strconv.Atoi(r.URL.Query().Get("rounds"))
	if errAmount != nil || errRounds != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "amount and rounds must be whole numbers"})
		return
	}
	quote, err := loan.Calculate(amount, rounds)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, quote)
}
