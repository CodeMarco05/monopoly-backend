package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CodeMarco05/monopoly-backend/internal/loan"
)

func TestLoanQuote(t *testing.T) {
	tests := []struct {
		query  string
		status int
	}{
		{"amount=1000&rounds=3", http.StatusOK},
		{"amount=1&rounds=100", http.StatusOK},
		{"amount=100&rounds=2&base_percent=0&per_round_percent=3", http.StatusOK},
		{"amount=100&rounds=2&base_percent=101", http.StatusBadRequest},
		{"amount=0&rounds=3", http.StatusBadRequest},
		{"amount=100&rounds=101", http.StatusBadRequest},
		{"amount=x&rounds=3", http.StatusBadRequest},
		{"", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			LoanQuote(rec, httptest.NewRequest(http.MethodGet, "/loans/quote?"+tt.query, nil))
			if rec.Code != tt.status {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}
			if tt.status != http.StatusOK {
				return
			}
			var q loan.Quote
			if err := json.Unmarshal(rec.Body.Bytes(), &q); err != nil {
				t.Fatal(err)
			}
			sum := 0
			for _, p := range q.Payments {
				if p < 0 {
					t.Fatalf("negative payment: %v", q.Payments)
				}
				sum += p
			}
			if len(q.Payments) != q.Rounds || sum != q.Total || q.Total != q.Amount+q.Interest {
				t.Fatalf("inconsistent quote: %+v", q)
			}
		})
	}
}
