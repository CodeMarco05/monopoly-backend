package handler

import (
	"net/http"
	"strconv"

	"github.com/CodeMarco05/monopoly-backend/internal/loan"
)

// LoanQuote answers GET /loans/quote?amount=500&rounds=10. A game with
// other terms passes base_percent and per_round_percent too.
func LoanQuote(w http.ResponseWriter, r *http.Request) {
	amount, errAmount := strconv.Atoi(r.URL.Query().Get("amount"))
	rounds, errRounds := strconv.Atoi(r.URL.Query().Get("rounds"))
	if errAmount != nil || errRounds != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "amount and rounds must be whole numbers"})
		return
	}
	terms := loan.DefaultTerms
	for name, target := range map[string]*int{"base_percent": &terms.BasePercent, "per_round_percent": &terms.PerRoundPercent} {
		if raw := r.URL.Query().Get(name); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 0 || v > 100 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": name + " must be 0 to 100"})
				return
			}
			*target = v
		}
	}
	quote, err := loan.Calculate(amount, rounds, terms)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, quote)
}
