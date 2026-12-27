package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// What add-ons with their own endpoints, like bots, need from this package.

// Errors add-ons can respond with.
var (
	ErrNoSuchGame = service.ErrNotFound
	ErrBadInput   = service.ErrInvalidInput
)

// UserID returns the logged in user of a request.
func UserID(r *http.Request) uuid.UUID { return identity(r).ID }

// Respond writes a result or the matching error.
func Respond(w http.ResponseWriter, status int, body any, err error) { respond(w, status, body, err) }

// DecodeBody reads a JSON body. It has already responded if it returns false.
func DecodeBody(w http.ResponseWriter, r *http.Request, v any) bool { return decodeBody(w, r, v) }
