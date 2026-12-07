package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"

	"mochi_korov/internal/game"
	"mochi_korov/internal/store"
)

type handler struct {
	store          store.Store
	sessionCleanup func(string)
	addr           string
	adminKey       string
}

type cardRequest struct {
	ID           string                `json:"id"`
	Name         string                `json:"name"`
	Icon         game.CardIcon         `json:"icon"`
	Color        game.CardColor        `json:"color"`
	Numbers      []int                 `json:"numbers"`
	Price        uint8                 `json:"price"`
	EffectType   game.ActivationEffect `json:"effect_type"`
	EffectValue  int8                  `json:"effect_value"`
	Type         game.CardType         `json:"type"`
	MallEligible bool                  `json:"mall_eligible"`
	DefaultStock uint8                 `json:"default_stock"`
}

type cardResponse struct {
	Card    game.Card `json:"card,omitempty"`
	Message string    `json:"message,omitempty"`
	Error   string    `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func requestToParams(r cardRequest) game.NewCardParams {
	return game.NewCardParams{
		Icon:         r.Icon,
		Color:        r.Color,
		Numbers:      r.Numbers,
		Price:        r.Price,
		EffectType:   r.EffectType,
		EffectValue:  r.EffectValue,
		Type:         r.Type,
		MallEligible: r.MallEligible,
		DefaultStock: r.DefaultStock,
	}
}

func (h *handler) handleListEstablishments(w http.ResponseWriter, r *http.Request) {
	cards := game.AllEstablishments()
	writeJSON(w, http.StatusOK, map[string]interface{}{"cards": cards})
}

func (h *handler) handleCreateEstablishment(w http.ResponseWriter, r *http.Request) {
	var req cardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	card, err := game.NewCard(req.ID, req.Name, requestToParams(req))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := game.RegisterEstablishment(card); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, cardResponse{Card: card, Message: "created"})
}

func (h *handler) handleGetEstablishment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	card, ok := game.GetEstablishment(id)
	if !ok {
		writeError(w, http.StatusNotFound, "establishment not found: "+id)
		return
	}
	writeJSON(w, http.StatusOK, cardResponse{Card: card})
}

func (h *handler) handleUpdateEstablishment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := game.GetEstablishment(id); !ok {
		writeError(w, http.StatusNotFound, "establishment not found: "+id)
		return
	}

	var req cardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	card, err := game.NewCard(id, req.Name, requestToParams(req))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	game.RemoveEstablishment(id)
	game.RegisterEstablishment(card)

	writeJSON(w, http.StatusOK, cardResponse{Card: card, Message: "updated"})
}

func (h *handler) handleDeleteEstablishment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := game.RemoveEstablishment(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, cardResponse{Message: "deleted"})
}

func (h *handler) handleListLandmarks(w http.ResponseWriter, r *http.Request) {
	cards := game.AllLandmarks()
	writeJSON(w, http.StatusOK, map[string]interface{}{"cards": cards})
}

func (h *handler) handleCreateLandmark(w http.ResponseWriter, r *http.Request) {
	var req cardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	req.Type = game.TypeLandmark

	card, err := game.NewCard(req.ID, req.Name, requestToParams(req))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := game.RegisterLandmark(card); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, cardResponse{Card: card, Message: "created"})
}

func (h *handler) handleGetLandmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	card, ok := game.GetLandmark(id)
	if !ok {
		writeError(w, http.StatusNotFound, "landmark not found: "+id)
		return
	}
	writeJSON(w, http.StatusOK, cardResponse{Card: card})
}

func (h *handler) handleUpdateLandmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := game.GetLandmark(id); !ok {
		writeError(w, http.StatusNotFound, "landmark not found: "+id)
		return
	}

	var req cardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	req.Type = game.TypeLandmark

	card, err := game.NewCard(id, req.Name, requestToParams(req))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	game.RemoveLandmark(id)
	game.RegisterLandmark(card)

	writeJSON(w, http.StatusOK, cardResponse{Card: card, Message: "updated"})
}

func (h *handler) handleDeleteLandmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := game.RemoveLandmark(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, cardResponse{Message: "deleted"})
}

func (h *handler) handleHostInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, HostInfo(h.addr))
}

func (h *handler) handleListSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.store.ListSessions()
	if err != nil {
		log.Printf("list sessions: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list sessions")
		return
	}
	if sessions == nil {
		sessions = []store.Session{}
	}
	for i := range sessions {
		redactLobbyTokens(&sessions[i])
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"sessions": sessions})
}

func redactLobbyTokens(sess *store.Session) {
	for i := range sess.LobbyPlayers {
		sess.LobbyPlayers[i].Token = ""
	}
}

func (h *handler) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		MaxPlayers int    `json:"max_players"`
		HostName   string `json:"host_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.ID == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	if !store.ValidID(req.ID) {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}
	if req.Name == "" {
		req.Name = req.ID
	}
	if req.HostName == "" {
		req.HostName = req.Name
	}
	if req.MaxPlayers < 2 || req.MaxPlayers > 5 {
		req.MaxPlayers = 2
	}

	tokenBytes := make([]byte, 16)
	rand.Read(tokenBytes)
	creatorToken := hex.EncodeToString(tokenBytes)

	sess, err := h.store.CreateSession(req.ID, req.Name, req.MaxPlayers, creatorToken, req.HostName)
	if err != nil {
		log.Printf("create session: %v", err)
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	publicSession := *sess
	publicSession.LobbyPlayers = append([]store.LobbyPlayer(nil), sess.LobbyPlayers...)
	redactLobbyTokens(&publicSession)
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"session": &publicSession,
		"token":   creatorToken,
	})
}

func (h *handler) handleGetSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}
	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	publicSession := *sess
	publicSession.LobbyPlayers = append([]store.LobbyPlayer(nil), sess.LobbyPlayers...)
	redactLobbyTokens(&publicSession)
	writeJSON(w, http.StatusOK, &publicSession)
}

func (h *handler) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}
	if _, ok := h.authorizeSession(w, r, id, true); !ok {
		return
	}
	if err := h.store.DeleteSession(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if h.sessionCleanup != nil {
		h.sessionCleanup(id)
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// isLocalRequest reports whether the request originates from the local device
// (127.0.0.1 / ::1), either directly or via a trusted proxy header.
func isLocalRequest(r *http.Request) bool {
	host := r.RemoteAddr
	if i := lastIndexColon(host); i >= 0 {
		host = host[:i]
	}
	if host == "127.0.0.1" || host == "::1" || host == "[::1]" || host == "localhost" || host == "0.0.0.0" {
		return true
	}
	for _, f := range r.Header.Values("X-Forwarded-For") {
		if len(f) >= 7 && (f[:9] == "127.0.0.1" || f[:4] == "::1") {
			return true
		}
	}
	return false
}

func lastIndexColon(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ':' {
			return i
		}
	}
	return -1
}

// handleAdminDeleteSession deletes any session without the host token.
// Only allowed from the local device or with a matching admin key.
func (h *handler) handleAdminDeleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.store.GetSession(id); err != nil {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}

	ok := isLocalRequest(r)
	if !ok && h.adminKey != "" && h.adminKey == r.Header.Get("X-Admin-Key") {
		ok = true
	}
	if !ok {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	if err := h.store.DeleteSession(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if h.sessionCleanup != nil {
		h.sessionCleanup(id)
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *handler) handleSaveSessionGame(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}
	if _, ok := h.authorizeSession(w, r, id, true); !ok {
		return
	}

	var sd game.SaveData
	if err := json.NewDecoder(r.Body).Decode(&sd); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if err := h.store.SaveGameData(id, &sd); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "saved"})
}

func (h *handler) handleLoadSessionGame(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}
	if _, ok := h.authorizeSession(w, r, id, false); !ok {
		return
	}
	data, err := h.store.LoadGameData(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if data == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"game_data": nil})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"game_data": data})
}

func (h *handler) authorizeSession(w http.ResponseWriter, r *http.Request, id string, creatorOnly bool) (*store.Session, bool) {
	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "session not found")
		return nil, false
	}
	token := r.Header.Get("X-Player-Token")
	if token == "" {
		writeError(w, http.StatusUnauthorized, "player token required")
		return nil, false
	}
	valid, creator := false, false
	for i, player := range sess.LobbyPlayers {
		if player.Token == token {
			valid = true
			creator = i == 0
			break
		}
	}
	if !valid || creatorOnly && !creator {
		writeError(w, http.StatusForbidden, "forbidden")
		return nil, false
	}
	return sess, true
}

func (h *handler) handleListCardSets(w http.ResponseWriter, r *http.Request) {
	sets, err := h.store.ListCardSets()
	if err != nil {
		log.Printf("list card sets: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list card sets")
		return
	}
	if sets == nil {
		sets = []store.CardSet{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"card_sets": sets})
}

func (h *handler) handleCreateCardSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.ID == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	if !store.ValidID(req.ID) {
		writeError(w, http.StatusBadRequest, "invalid card_set id")
		return
	}
	if req.Name == "" {
		req.Name = req.ID
	}

	cs, err := h.store.CreateCardSet(req.ID, req.Name)
	if err != nil {
		log.Printf("create card set: %v", err)
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, cs)
}

func (h *handler) handleGetCardSet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid card_set id")
		return
	}
	cs, err := h.store.GetCardSet(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func (h *handler) handleDeleteCardSet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid card_set id")
		return
	}
	if err := h.store.DeleteCardSet(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *handler) handleSaveCardSetCards(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid card_set id")
		return
	}

	var req struct {
		Cards []game.Card `json:"cards"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if err := h.store.SaveCardSetCards(id, req.Cards); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "saved"})
}

func (h *handler) handleLoadCardSetCards(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid card_set id")
		return
	}
	cards, err := h.store.LoadCardSetCards(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if cards == nil {
		cards = []game.Card{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"cards": cards})
}

func (h *handler) handleSeedCardSet(w http.ResponseWriter, r *http.Request) {
	// Check if "base" set already exists
	existing, err := h.store.ListCardSets()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, cs := range existing {
		if cs.ID == "base" {
			writeJSON(w, http.StatusOK, map[string]string{"message": "already seeded"})
			return
		}
	}

	if err := h.store.SeedDefaults(); err != nil {
		log.Printf("seed defaults: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to seed defaults")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "seeded"})
}
