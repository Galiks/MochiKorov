package web

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"mochi_korov/internal/game"
	"mochi_korov/internal/metrics"
	"mochi_korov/internal/store"
	"mochi_korov/internal/ws"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type handler struct {
	store        store.Store
	lokiURL      string
	sessionLocks sync.Map
	wsHub        *ws.Hub
}

func (h *handler) lockFor(sessionID string) *sync.Mutex {
	muIface, _ := h.sessionLocks.LoadOrStore(sessionID, &sync.Mutex{})
	return muIface.(*sync.Mutex)
}

func (h *handler) DeleteSessionLock(sessionID string) {
	h.sessionLocks.Delete(sessionID)
	if h.wsHub != nil {
		h.wsHub.Broadcast(sessionID, func(playerID int) interface{} {
			return map[string]interface{}{
				"type":   "session_ended",
				"reason": "host_deleted",
			}
		})
		h.wsHub.DeleteSession(sessionID)
	}
}

func lokiURL() string {
	u := os.Getenv("LOKI_URL")
	if u == "" {
		u = "http://localhost:3100"
	}
	return u
}

func makeToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type lokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

type lokiPayload struct {
	Streams []lokiStream `json:"streams"`
}

func (h *handler) pushLog(sessionID string, turn, playerID int, actionType string, details map[string]interface{}) {
	go func() {
		line, _ := json.Marshal(details)
		ts := strconv.FormatInt(time.Now().UnixNano(), 10)

		payload := lokiPayload{
			Streams: []lokiStream{{
				Stream: map[string]string{
					"app":     "mochikorov",
					"session": sessionID,
					"action":  actionType,
					"player":  strconv.Itoa(playerID),
					"turn":    strconv.Itoa(turn),
				},
				Values: [][2]string{{ts, string(line)}},
			}},
		}

		body, _ := json.Marshal(payload)
		resp, err := http.Post(h.lokiURL+"/loki/api/v1/push", "application/json", bytes.NewReader(body))
		if err == nil {
			resp.Body.Close()
		}
	}()
}

func (h *handler) recordPlayerMoney(sessionID string, players []*game.Player) {
	for _, p := range players {
		metrics.PlayerMoney.WithLabelValues(
			sessionID, strconv.Itoa(p.ID), p.Name,
		).Set(float64(p.Money))
	}
}

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg})
}

func (h *handler) loadGame(id string) (*game.Game, error) {
	data, err := h.store.LoadGameData(id)
	if err != nil {
		return nil, fmt.Errorf("load game: %w", err)
	}
	if data == nil {
		return nil, fmt.Errorf("no game data in session %s", id)
	}
	return game.GameFromSaveData(data), nil
}

func (h *handler) saveGame(id string, g *game.Game) error {
	return h.store.SaveGameData(id, g.ToSaveData())
}

func (h *handler) getPlayerIDByToken(sessionID, token string) (int, error) {
	sess, err := h.store.GetSession(sessionID)
	if err != nil {
		return 0, err
	}
	for i, lp := range sess.LobbyPlayers {
		if lp.Token == token {
			return i, nil
		}
	}
	return 0, fmt.Errorf("invalid token")
}

func (h *handler) stateResponse(id string, g *game.Game, log []string, playerID int) *game.GameStateResponse {
	if log == nil {
		log = []string{}
	}
	g.CheckWin()
	h.recordPlayerMoney(id, g.Players)
	return g.ToStateResponse(id, log, playerID)
}

func (h *handler) broadcastState(id string, g *game.Game, log []string) {
	if h.wsHub == nil {
		return
	}
	h.wsHub.Broadcast(id, func(playerID int) interface{} {
		return h.stateResponse(id, g, log, playerID)
	})
}

func (h *handler) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	token := r.URL.Query().Get("token")
	if token == "" {
		writeError(w, http.StatusUnauthorized, "missing token")
		return
	}

	playerID, err := h.getPlayerIDByToken(id, token)
	if err != nil {
		writeError(w, http.StatusForbidden, "invalid token")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade %s: %v", id, err)
		return
	}

	client := ws.NewClient(conn, id, playerID)
	g, err := h.loadGame(id)
	if err == nil {
		client.Send(mustJSON(h.stateResponse(id, g, nil, playerID)))
	}
	h.wsHub.Register(client)
	go client.WritePump()
	go client.ReadPump(h.wsHub)
}

func mustJSON(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func (h *handler) loadCardSet(setName string) {
	cards, err := h.store.LoadCardSetCards(setName)
	if err != nil {
		log.Printf("card set %q not found: %v", setName, err)
		return
	}
	game.RemoveAllCards()
	for _, c := range cards {
		if c.IsLandmark() {
			game.RegisterLandmark(c)
		} else {
			game.RegisterEstablishment(c)
		}
	}
}

func (h *handler) handleActiveGamesReconcile(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.store.ListSessions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	active := 0
	for _, s := range sessions {
		if s.GameData != nil && !s.Completed {
			active++
		}
	}
	metrics.ActiveGames.Set(float64(active))

	writeJSON(w, http.StatusOK, map[string]interface{}{"active_games": active})
}

func (h *handler) handleLobbyState(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	players := make([]map[string]interface{}, 0, len(sess.LobbyPlayers))
	for _, lp := range sess.LobbyPlayers {
		players = append(players, map[string]interface{}{
			"name":   lp.Name,
			"is_bot": lp.IsBot,
		})
	}

	yourIndex := -1
	token := r.Header.Get("X-Player-Token")
	if token != "" {
		for i, lp := range sess.LobbyPlayers {
			if lp.Token == token {
				yourIndex = i
				break
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"max_players": sess.MaxPlayers,
		"players":     players,
		"your_index":  yourIndex,
	})
}

func (h *handler) handleLobbyJoin(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "имя не может быть пустым")
		return
	}

	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if sess.GameData != nil {
		writeError(w, http.StatusBadRequest, "игра уже начата")
		return
	}

	if len(sess.LobbyPlayers) >= sess.MaxPlayers {
		writeError(w, http.StatusBadRequest, "Комната заполнена")
		return
	}

	token := makeToken()
	players := append(sess.LobbyPlayers, store.LobbyPlayer{Name: req.Name, Token: token})
	if err := h.store.SaveLobbyPlayers(id, players); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token":       token,
		"max_players": sess.MaxPlayers,
		"players":     publicLobbyPlayers(players),
	})
}

func publicLobbyPlayers(players []store.LobbyPlayer) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(players))
	for _, player := range players {
		result = append(result, map[string]interface{}{"name": player.Name, "is_bot": player.IsBot})
	}
	return result
}

func (h *handler) handleLobbyLeave(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idxStr := r.PathValue("idx")
	idx, err := strconv.Atoi(idxStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid index")
		return
	}

	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if sess.GameData != nil {
		writeError(w, http.StatusBadRequest, "игра уже начата")
		return
	}

	token := r.Header.Get("X-Player-Token")
	if len(sess.LobbyPlayers) == 0 || sess.LobbyPlayers[0].Token != token {
		writeError(w, http.StatusForbidden, "только создатель может удалять игроков")
		return
	}

	if idx == 0 {
		writeError(w, http.StatusBadRequest, "Нельзя удалить создателя")
		return
	}
	if idx < 0 || idx >= len(sess.LobbyPlayers) {
		writeError(w, http.StatusBadRequest, "неверный индекс игрока")
		return
	}

	players := append(sess.LobbyPlayers[:idx], sess.LobbyPlayers[idx+1:]...)
	if err := h.store.SaveLobbyPlayers(id, players); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	list := make([]map[string]interface{}, 0, len(players))
	for _, lp := range players {
		list = append(list, map[string]interface{}{"name": lp.Name})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"max_players": sess.MaxPlayers,
		"players":     list,
	})
}

func (h *handler) handleLobbyAddBot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if sess.GameData != nil {
		writeError(w, http.StatusBadRequest, "игра уже начата")
		return
	}

	token := r.Header.Get("X-Player-Token")
	if len(sess.LobbyPlayers) == 0 || sess.LobbyPlayers[0].Token != token {
		writeError(w, http.StatusForbidden, "только создатель может добавлять ботов")
		return
	}

	if len(sess.LobbyPlayers) >= sess.MaxPlayers {
		writeError(w, http.StatusBadRequest, "Комната заполнена")
		return
	}

	botCount := 0
	for _, lp := range sess.LobbyPlayers {
		if lp.IsBot {
			botCount++
		}
	}

	players := append(sess.LobbyPlayers, store.LobbyPlayer{
		Name:  fmt.Sprintf("Бот %d", botCount+1),
		Token: makeToken(),
		IsBot: true,
	})
	if err := h.store.SaveLobbyPlayers(id, players); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	list := make([]map[string]interface{}, 0, len(players))
	for _, lp := range players {
		list = append(list, map[string]interface{}{"name": lp.Name, "is_bot": lp.IsBot})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"max_players": sess.MaxPlayers,
		"players":     list,
	})
}

func (h *handler) handleLobbyRemoveBot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		Idx int `json:"idx"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if sess.GameData != nil {
		writeError(w, http.StatusBadRequest, "игра уже начата")
		return
	}

	token := r.Header.Get("X-Player-Token")
	if len(sess.LobbyPlayers) == 0 || sess.LobbyPlayers[0].Token != token {
		writeError(w, http.StatusForbidden, "только создатель может удалять ботов")
		return
	}

	if req.Idx < 0 || req.Idx >= len(sess.LobbyPlayers) {
		writeError(w, http.StatusBadRequest, "неверный индекс игрока")
		return
	}
	if !sess.LobbyPlayers[req.Idx].IsBot {
		writeError(w, http.StatusBadRequest, "по этому индексу не бот")
		return
	}

	players := append(sess.LobbyPlayers[:req.Idx], sess.LobbyPlayers[req.Idx+1:]...)
	if err := h.store.SaveLobbyPlayers(id, players); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	list := make([]map[string]interface{}, 0, len(players))
	for _, lp := range players {
		list = append(list, map[string]interface{}{"name": lp.Name, "is_bot": lp.IsBot})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"max_players": sess.MaxPlayers,
		"players":     list,
	})
}

func (h *handler) handleStart(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()

	sess, err := h.store.GetSession(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	token := r.Header.Get("X-Player-Token")
	if token == "" {
		writeError(w, http.StatusUnauthorized, "player token required")
		return
	}
	if len(sess.LobbyPlayers) == 0 || sess.LobbyPlayers[0].Token != token {
		writeError(w, http.StatusForbidden, "only the creator can start the game")
		return
	}

	if sess.GameData != nil {
		writeError(w, http.StatusBadRequest, "игра уже начата")
		return
	}

	var startReq struct {
		AutoFillBots  *bool    `json:"auto_fill_bots"`
		DisabledCards []string `json:"disabled_cards"`
	}
	json.NewDecoder(r.Body).Decode(&startReq)
	autoFill := true
	if startReq.AutoFillBots != nil {
		autoFill = *startReq.AutoFillBots
	}

	var humanDefs, botDefs []game.PlayerDef
	for _, lp := range sess.LobbyPlayers {
		if lp.IsBot {
			botDefs = append(botDefs, game.PlayerDef{Name: lp.Name, IsHuman: false})
		} else {
			humanDefs = append(humanDefs, game.PlayerDef{Name: lp.Name, IsHuman: true})
		}
	}
	defs := append(humanDefs, botDefs...)
	if autoFill {
		for i := len(defs); i < sess.MaxPlayers; i++ {
			defs = append(defs, game.PlayerDef{Name: fmt.Sprintf("Бот %d", i+1), IsHuman: false})
		}
	}
	if len(defs) < 2 {
		writeError(w, http.StatusBadRequest, "Нужно минимум 2 игрока")
		return
	}

	g := game.NewGameWithDisabled(defs, startReq.DisabledCards)

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	metrics.GamesStarted.Inc()
	metrics.ActiveGames.Inc()
	playerNames := make([]string, len(defs))
	for i, d := range defs {
		playerNames[i] = d.Name
	}
	h.pushLog(id, 0, 0, "game_start", map[string]interface{}{
		"players": playerNames,
	})

	playerID, _ := h.getPlayerIDByToken(id, token)

	resp := h.stateResponse(id, g, []string{"Новая игра создана"}, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, []string{"Новая игра создана"})
}

func (h *handler) handleState(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, err := h.loadGame(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	token := r.Header.Get("X-Player-Token")
	playerID, _ := h.getPlayerIDByToken(id, token)

	writeJSON(w, http.StatusOK, h.stateResponse(id, g, nil, playerID))
}

func (h *handler) tokenPlayerGuard(w http.ResponseWriter, r *http.Request, id string) (*game.Game, int, bool) {
	g, err := h.loadGame(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return nil, 0, false
	}

	token := r.Header.Get("X-Player-Token")
	playerID, err := h.getPlayerIDByToken(id, token)
	if err != nil || playerID != g.CurrentPlayer {
		writeError(w, http.StatusForbidden, "not your turn")
		return nil, 0, false
	}
	if g.IsGameOver() {
		writeError(w, http.StatusBadRequest, "game is over")
		return nil, 0, false
	}

	return g, playerID, true
}

func (h *handler) handleRoll(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()
	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}

	if g.Phase != game.PhaseRoll {
		writeError(w, http.StatusBadRequest, "cannot roll now")
		return
	}

	var rollReq struct {
		DiceCount int  `json:"dice_count"`
		UseHarbor bool `json:"use_harbor"`
	}
	json.NewDecoder(r.Body).Decode(&rollReq)

	result, err := g.RollWith(rollReq.DiceCount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if rollReq.UseHarbor && g.Current().HasHarbor() && !g.HarborUsed {
		g.DiceResult.Sum += 2
		g.HarborUsed = true
		result.Sum += 2
	}

	log := []string{fmt.Sprintf("%s бросает кубики: %s", g.Current().Name, game.FormatDice(result))}
	if len(result.Numbers) == 2 {
		log = append(log, fmt.Sprintf("%s бросает два кубика (ЖД ВОКЗАЛ)", g.Current().Name))
	}
	if len(result.Numbers) == 3 {
		log = append(log, fmt.Sprintf("%s бросает три кубика (АЭРОПОРТ)", g.Current().Name))
	}
	if g.HarborUsed {
		log = append(log, fmt.Sprintf("%s использует Бухту: +2 к сумме", g.Current().Name))
	}

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	metrics.RollsTotal.Inc()
	h.pushLog(id, g.Turn, g.CurrentPlayer, "roll", map[string]interface{}{
		"dice": result.Numbers, "sum": result.Sum, "player_name": g.Current().Name,
	})

	resp := h.stateResponse(id, g, log, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, log)
}

func (h *handler) handleCollect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()
	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}

	if g.Phase != game.PhaseIncome {
		writeError(w, http.StatusBadRequest, "cannot collect income now")
		return
	}
	var req struct {
		TVTargetID         *int   `json:"tv_target_id"`
		BusinessTargetID   *int   `json:"business_target_id"`
		BusinessTakeCardID string `json:"business_take_card_id"`
		BusinessGiveCardID string `json:"business_give_card_id"`
		UseHarbor          bool   `json:"use_harbor"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
			writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}
	}

	actLog := g.ActivateCardsWithChoices(game.ActivationChoices{
		TVTargetID:         req.TVTargetID,
		BusinessTargetID:   req.BusinessTargetID,
		BusinessTakeCardID: req.BusinessTakeCardID,
		BusinessGiveCardID: req.BusinessGiveCardID,
		UseHarbor:          req.UseHarbor,
	})
	log := make([]string, 0)
	log = append(log, actLog...)
	if et := g.CheckExtraTurnLog(); et != "" {
		log = append(log, et)
	}

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	for _, entry := range actLog {
		h.pushLog(id, g.Turn, g.CurrentPlayer, "income", map[string]interface{}{
			"message": entry, "player_name": g.Current().Name,
		})
	}

	resp := h.stateResponse(id, g, log, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, log)
}

func (h *handler) handleReroll(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()
	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}

	if !g.Current().CanReroll() {
		writeError(w, http.StatusBadRequest, "cannot reroll")
		return
	}
	var rerollReq struct {
		Indices []int `json:"indices"`
	}
	if err := json.NewDecoder(r.Body).Decode(&rerollReq); err != nil && err.Error() != "EOF" {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if g.Phase != game.PhaseIncome {
		writeError(w, http.StatusBadRequest, "cannot reroll now")
		return
	}

	result, err := g.Reroll(rerollReq.Indices)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logLines := []string{fmt.Sprintf("%s перебрасывает: %s", g.Current().Name, game.FormatDice(result))}

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	metrics.RerollsTotal.Inc()
	h.pushLog(id, g.Turn, g.CurrentPlayer, "reroll", map[string]interface{}{
		"dice": result.Numbers, "sum": result.Sum, "player_name": g.Current().Name,
	})
	resp := h.stateResponse(id, g, logLines, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, logLines)
}

func (h *handler) handleBuy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		Type   string `json:"type"`
		CardID string `json:"card_id"`
		Index  int    `json:"index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()

	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}

	if g.Phase != game.PhaseBuy {
		writeError(w, http.StatusBadRequest, "cannot buy now")
		return
	}

	var log []string

	switch req.Type {
	case "market":
		for mi := range g.Market {
			if g.Market[mi].Card.ID == req.CardID && g.Market[mi].Count > 0 {
				if err := g.BuyCardFromMarket(mi); err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}
				card := g.Market[mi].Card
				log = []string{fmt.Sprintf("%s покупает %s", g.Current().Name, card.Name)}
				metrics.CardsBoughtTotal.WithLabelValues(card.ID, card.Name).Inc()
				h.pushLog(id, g.Turn, g.CurrentPlayer, "buy_card", map[string]interface{}{
					"card_name": card.Name, "card_id": card.ID,
					"cost": card.Price, "player_name": g.Current().Name,
				})
				break
			}
		}
		if log == nil {
			writeError(w, http.StatusBadRequest, "card not found in market")
			return
		}

	case "landmark":
		landmarks := g.AvailableLandmarks()
		if req.Index < 0 || req.Index >= len(landmarks) {
			writeError(w, http.StatusBadRequest, "invalid landmark index")
			return
		}
		lm := landmarks[req.Index]
		if err := g.BuyLandmark(lm.ID); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log = []string{fmt.Sprintf("%s покупает достопримечательность %s", g.Current().Name, lm.Name)}
		metrics.LandmarksBoughtTotal.WithLabelValues(lm.ID, lm.Name).Inc()
		h.pushLog(id, g.Turn, g.CurrentPlayer, "buy_landmark", map[string]interface{}{
			"landmark_name": lm.Name, "landmark_id": lm.ID,
			"cost": lm.Price, "player_name": g.Current().Name,
		})
		if winner := g.CheckWin(); winner != nil {
			log = append(log, fmt.Sprintf("ПОБЕДИТЕЛЬ: %s!", winner.Name))
			metrics.GamesCompleted.Inc()
			metrics.ActiveGames.Dec()
			h.pushLog(id, g.Turn, winner.ID, "win", map[string]interface{}{"player_id": winner.ID, "player_name": winner.Name})
			h.store.SetSessionCompleted(id)
		}

	case "skip":
		log = []string{fmt.Sprintf("%s пропускает ход", g.Current().Name)}
		h.pushLog(id, g.Turn, g.CurrentPlayer, "skip", map[string]interface{}{
			"player_name": g.Current().Name,
		})

	default:
		writeError(w, http.StatusBadRequest, "invalid type: market, landmark, or skip")
		return
	}

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := h.stateResponse(id, g, log, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, log)
}

func (h *handler) handleSwap(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		TargetPlayer int    `json:"target_player"`
		GiveCardID   string `json:"give_card_id"`
		TakeCardID   string `json:"take_card_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()

	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}

	if g.Phase != game.PhaseBuy {
		writeError(w, http.StatusBadRequest, "cannot swap now")
		return
	}
	if !g.SwapPending {
		writeError(w, http.StatusBadRequest, "no swap pending")
		return
	}

	if err := g.DoSwap(req.GiveCardID, req.TargetPlayer, req.TakeCardID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	active := g.Current()
	target := g.Players[req.TargetPlayer]
	log := []string{fmt.Sprintf("%s обменивается с %s через Деловой центр", active.Name, target.Name)}

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.pushLog(id, g.Turn, g.CurrentPlayer, "swap", map[string]interface{}{
		"player_name": active.Name, "target": target.Name,
	})

	resp := h.stateResponse(id, g, log, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, log)
}

func (h *handler) handleCardAction(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		Action       string `json:"action"`
		TargetPlayer int    `json:"target_player"`
		GiveCardID   string `json:"give_card_id"`
		CardID       string `json:"card_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()

	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}
	if g.Phase != game.PhaseBuy {
		writeError(w, http.StatusBadRequest, "cannot act now")
		return
	}

	var log []string
	switch req.Action {
	case "move":
		if err := g.DoMove(req.GiveCardID, req.TargetPlayer, 4); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log = []string{fmt.Sprintf("%s передаёт предприятие через Переездную компанию и получает 4 монеты", g.Current().Name)}

	case "demolish":
		if err := g.DoDemolish(req.CardID, 8); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log = []string{fmt.Sprintf("%s сносит достопримечательность и получает 8 монет", g.Current().Name)}

	case "renovate":
		if err := g.DoRenovate(req.CardID); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log = []string{fmt.Sprintf("%s закрывает на реновацию предприятия типа %s", g.Current().Name, req.CardID)}

	case "invest":
		if err := g.DoInvest(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log = []string{fmt.Sprintf("%s инвестирует 1 монету в Тех-стартап", g.Current().Name)}

	case "exhibit":
		if err := g.DoExhibit(req.CardID); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log = []string{fmt.Sprintf("%s активирует предприятие через Выставочный зал", g.Current().Name)}

	default:
		writeError(w, http.StatusBadRequest, "invalid action")
		return
	}

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.pushLog(id, g.Turn, g.CurrentPlayer, req.Action, map[string]interface{}{
		"player_name": g.Current().Name,
	})

	resp := h.stateResponse(id, g, log, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, log)
}

func (h *handler) handleEndTurn(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lock := h.lockFor(id)
	lock.Lock()
	defer lock.Unlock()
	g, playerID, ok := h.tokenPlayerGuard(w, r, id)
	if !ok {
		return
	}

	if g.Phase != game.PhaseBuy {
		writeError(w, http.StatusBadRequest, "cannot end turn now")
		return
	}

	logLines := []string{}

	g.EndTurn()
	h.pushLog(id, g.Turn, g.CurrentPlayer, "end_turn", map[string]interface{}{
		"player_name": g.Current().Name,
	})

	for !g.Current().IsHuman {
		if g.CheckWin() != nil {
			break
		}

		playerName := g.Current().Name
		turnLog := g.DoAITurn()
		logLines = append(logLines, turnLog...)

		for _, entry := range turnLog {
			h.pushLog(id, g.Turn, g.CurrentPlayer, "ai_turn", map[string]interface{}{
				"message": entry, "player_name": playerName,
			})
		}

		if g.CheckWin() != nil {
			break
		}
	}

	if winner := g.CheckWin(); winner != nil {
		logLines = append(logLines, fmt.Sprintf("ПОБЕДИТЕЛЬ: %s!", winner.Name))
		metrics.GamesCompleted.Inc()
		metrics.ActiveGames.Dec()
		h.pushLog(id, g.Turn, winner.ID, "win", map[string]interface{}{
			"player_id": winner.ID, "player_name": winner.Name,
		})
		h.store.SetSessionCompleted(id)
	}

	logLines = append(logLines, fmt.Sprintf("Ход перешёл к %s", g.Current().Name))

	if err := h.saveGame(id, g); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := h.stateResponse(id, g, logLines, playerID)
	writeJSON(w, http.StatusOK, resp)
	h.broadcastState(id, g, logLines)
}
