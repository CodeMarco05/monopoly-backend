package server

import (
	"net/http"

	"github.com/CodeMarco05/monopoly-backend/internal/handler"
)

func routes(api *handler.API, extra ...map[string]http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /loans/quote", handler.LoanQuote)

	// Everything below needs a logged in user.
	for pattern, h := range map[string]http.HandlerFunc{
		"GET /me": api.Me,

		"GET /maps/field-types": api.FieldTypes,
		"GET /maps":             api.ListMaps,
		"POST /maps":            api.CreateMap,
		"GET /maps/{id}":        api.GetMap,
		"PUT /maps/{id}":        api.UpdateMap,
		"DELETE /maps/{id}":     api.DeleteMap,

		"GET /games":                     api.ListGames,
		"POST /games":                    api.CreateGame,
		"GET /games/mine":                api.ListMyGames,
		"GET /games/settings":            api.GameSettings,
		"GET /games/{id}":                api.GetGame,
		"DELETE /games/{id}":             api.DeleteGame,
		"GET /join/{code}":               api.GetInvite,
		"POST /join/{code}":              api.JoinByCode,
		"POST /games/{id}/code":          api.NewJoinCode,
		"POST /games/{id}/join":          api.JoinGame,
		"POST /games/{id}/start":         api.StartGame,
		"GET /games/{id}/state":          api.GameState,
		"GET /games/{id}/options":        api.GameOptions,
		"POST /games/{id}/actions":       api.GameAction,
		"GET /games/{id}/loans/quote":    api.GameLoanQuote,
		"GET /games/{id}/board":          api.GameBoard,
		"GET /games/{id}/fields/{field}": api.GameField,
		"GET /games/{id}/replay":         api.GameReplay,
		"GET /games/{id}/ranking":        api.GameRanking,
		"GET /games/{id}/events":         api.GameEvents,
	} {
		mux.HandleFunc(pattern, api.Require(h))
	}
	for _, more := range extra {
		for pattern, h := range more {
			mux.HandleFunc(pattern, api.Require(h))
		}
	}
	return mux
}
