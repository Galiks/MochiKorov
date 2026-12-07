package web

import (
	"net/http"

	"mochi_korov/internal/store"
	"mochi_korov/internal/ws"
)

func RegisterGameRoutes(mux *http.ServeMux, st store.Store) *handler {
	h := &handler{store: st, lokiURL: lokiURL(), wsHub: ws.NewHub()}

	mux.HandleFunc("POST /api/game/{id}/start", h.handleStart)
	mux.HandleFunc("GET /api/game/{id}/state", h.handleState)
	mux.HandleFunc("GET /api/game/{id}/ws", h.handleWebSocket)
	mux.HandleFunc("POST /api/game/{id}/roll", h.handleRoll)
	mux.HandleFunc("POST /api/game/{id}/collect", h.handleCollect)
	mux.HandleFunc("POST /api/game/{id}/reroll", h.handleReroll)
	mux.HandleFunc("POST /api/game/{id}/buy", h.handleBuy)
	mux.HandleFunc("POST /api/game/{id}/swap", h.handleSwap)
	mux.HandleFunc("POST /api/game/{id}/action", h.handleCardAction)
	mux.HandleFunc("POST /api/game/{id}/end-turn", h.handleEndTurn)

	mux.HandleFunc("GET /api/sessions/{id}/lobby", h.handleLobbyState)
	mux.HandleFunc("POST /api/sessions/{id}/lobby/join", h.handleLobbyJoin)
	mux.HandleFunc("DELETE /api/sessions/{id}/lobby/leave/{idx}", h.handleLobbyLeave)
	mux.HandleFunc("POST /api/sessions/{id}/lobby/add-bot", h.handleLobbyAddBot)
	mux.HandleFunc("POST /api/sessions/{id}/lobby/remove-bot", h.handleLobbyRemoveBot)

	mux.HandleFunc("POST /api/admin/cleanup-games", h.handleActiveGamesReconcile)

	return h
}
