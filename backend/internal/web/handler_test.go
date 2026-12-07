package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"mochi_korov/internal/store"
)

func newTestHandler(t *testing.T) (*handler, http.Handler, string) {
	t.Helper()
	dir := t.TempDir()
	st := store.NewFileStore(filepath.Join(dir, "data"))

	h := &handler{store: st, lokiURL: "http://127.0.0.1:1"}

	mux := http.NewServeMux()
	RegisterGameRoutes(mux, st)

	if err := st.SeedDefaults(); err != nil {
		t.Fatalf("seed defaults: %v", err)
	}

	_, err := st.CreateSession("test", "test", 2, "creator-token", "Тест")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	return h, mux, "test"
}

func doRequest(t *testing.T, mux http.Handler, method, path string, token string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.Header.Set("X-Player-Token", token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decodeState(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return out
}

func TestHandleStateNoGame(t *testing.T) {
	_, mux, _ := newTestHandler(t)
	rec := doRequest(t, mux, "GET", "/api/game/test/state", "creator-token", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing game, got %d", rec.Code)
	}
}

func TestLobbyJoinDoesNotExposePlayerTokenList(t *testing.T) {
	_, mux, _ := newTestHandler(t)
	rec := doRequest(t, mux, "POST", "/api/sessions/test/lobby/join", "", map[string]string{"name": "Guest"})
	if rec.Code != http.StatusOK {
		t.Fatalf("join failed: %d %s", rec.Code, rec.Body.String())
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("creator-token")) {
		t.Fatalf("response leaked existing token: %s", rec.Body.String())
	}
	var response struct {
		Token   string `json:"token"`
		Players []struct {
			Name  string `json:"name"`
			Token string `json:"token"`
		} `json:"players"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Token == "" || len(response.Players) != 2 {
		t.Fatalf("unexpected join response: %+v", response)
	}
	for _, player := range response.Players {
		if player.Token != "" {
			t.Fatalf("player token exposed: %+v", player)
		}
	}
}

func TestStartGameRequiresCreatorToken(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	for _, tc := range []struct {
		token string
		want  int
	}{{"", http.StatusUnauthorized}, {"invalid", http.StatusForbidden}} {
		rec := doRequest(t, mux, "POST", "/api/game/test/start", tc.token, nil)
		if rec.Code != tc.want {
			t.Fatalf("start token %q: status %d, want %d", tc.token, rec.Code, tc.want)
		}
	}
	if sess, err := h.store.GetSession("test"); err != nil || sess.GameData != nil {
		t.Fatalf("unauthorized start created game: session=%+v err=%v", sess, err)
	}

	join := doRequest(t, mux, "POST", "/api/sessions/test/lobby/join", "", map[string]string{"name": "Guest"})
	if join.Code != http.StatusOK {
		t.Fatalf("join failed: %d %s", join.Code, join.Body.String())
	}
	var joined struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(join.Body.Bytes(), &joined); err != nil {
		t.Fatal(err)
	}
	if joined.Token == "" {
		t.Fatal("join response missing member token")
	}
	memberStart := doRequest(t, mux, "POST", "/api/game/test/start", joined.Token, nil)
	if memberStart.Code != http.StatusForbidden {
		t.Fatalf("member start status %d, want 403", memberStart.Code)
	}
	if sess, err := h.store.GetSession("test"); err != nil || sess.GameData != nil {
		t.Fatalf("member start created game: session=%+v err=%v", sess, err)
	}

	creatorStart := doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)
	if creatorStart.Code != http.StatusOK {
		t.Fatalf("creator start status %d: %s", creatorStart.Code, creatorStart.Body.String())
	}
}

func TestStartRollCollectBuyEndTurnFlow(t *testing.T) {
	_, mux, _ := newTestHandler(t)

	rec := doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("start failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["session_id"] != "test" {
		t.Fatalf("unexpected session id in response: %v", state["session_id"])
	}
	if state["phase"] != "roll" {
		t.Fatalf("expected phase roll after start, got %v", state["phase"])
	}

	rec = doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token", map[string]interface{}{"dice_count": 1})
	if rec.Code != http.StatusOK {
		t.Fatalf("roll failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["phase"] != "income" {
		t.Fatalf("expected phase income after roll, got %v", state["phase"])
	}

	rec = doRequest(t, mux, "POST", "/api/game/test/collect", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("collect failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["phase"] != "buy" {
		t.Fatalf("expected phase buy after collect, got %v", state["phase"])
	}

	rec = doRequest(t, mux, "POST", "/api/game/test/buy", "creator-token", map[string]interface{}{"type": "skip"})
	if rec.Code != http.StatusOK {
		t.Fatalf("buy(skip) failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["game_over"] == true {
		t.Fatal("game should not be over after one turn")
	}

	rec = doRequest(t, mux, "POST", "/api/game/test/end-turn", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("end-turn failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	players := state["players"].([]interface{})
	if state["players_count"] != float64(len(players)) {
		t.Fatalf("players_count mismatch: %v vs %d", state["players_count"], len(players))
	}
}

func TestRollBlockedForWrongPlayer(t *testing.T) {
	_, mux, _ := newTestHandler(t)

	doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)

	rec := doRequest(t, mux, "POST", "/api/game/test/roll", "wrong-token", map[string]interface{}{"dice_count": 1})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong token, got %d", rec.Code)
	}
}

func TestBuyCardNotFound(t *testing.T) {
	_, mux, _ := newTestHandler(t)

	doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)
	doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token", map[string]interface{}{"dice_count": 1})
	doRequest(t, mux, "POST", "/api/game/test/collect", "creator-token", nil)

	rec := doRequest(t, mux, "POST", "/api/game/test/buy", "creator-token", map[string]interface{}{
		"type": "market", "card_id": "does_not_exist",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown card_id, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestEndTurnForbiddenBeforeBuy(t *testing.T) {
	_, mux, _ := newTestHandler(t)

	doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)
	doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token", map[string]interface{}{"dice_count": 1})

	rec := doRequest(t, mux, "POST", "/api/game/test/end-turn", "creator-token", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 ending turn during income, got %d", rec.Code)
	}
}

func TestCleanupGamesReconcile(t *testing.T) {
	_, mux, _ := newTestHandler(t)

	rec := doRequest(t, mux, "POST", "/api/admin/cleanup-games", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cleanup failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["active_games"] != float64(0) {
		t.Fatalf("expected 0 active games, got %v", state["active_games"])
	}

	doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)

	rec = doRequest(t, mux, "POST", "/api/admin/cleanup-games", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cleanup failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["active_games"] != float64(1) {
		t.Fatalf("expected 1 active game, got %v", state["active_games"])
	}
}

func createSessionViaStore(t *testing.T, h *handler, id string, maxPlayers int) {
	t.Helper()
	if _, err := h.store.CreateSession(id, id, maxPlayers, "creator-token", "Тест"); err != nil {
		t.Fatalf("create session: %v", err)
	}
}

func TestLobbyAddBot(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	createSessionViaStore(t, h, "bot-room", 4)

	rec := doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("add-bot failed: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	players := out["players"].([]interface{})
	if len(players) != 2 {
		t.Fatalf("expected 2 players (creator + bot) after add-bot, got %d", len(players))
	}
	p1 := players[1].(map[string]interface{})
	if p1["is_bot"] != true {
		t.Fatalf("expected is_bot=true, got %v", p1["is_bot"])
	}
	if p1["name"] != "Бот 1" {
		t.Fatalf("expected name 'Бот 1', got %v", p1["name"])
	}

	rec = doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("add second bot failed: %d %s", rec.Code, rec.Body.String())
	}
	json.Unmarshal(rec.Body.Bytes(), &out)
	players = out["players"].([]interface{})
	p2 := players[2].(map[string]interface{})
	if p2["name"] != "Бот 2" {
		t.Fatalf("expected name 'Бот 2', got %v", p2["name"])
	}

	rec = doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "wrong-token", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-creator, got %d", rec.Code)
	}
}

func TestLobbyAddBotRoomFull(t *testing.T) {
	_, mux, _ := newTestHandler(t) // max 2, only creator
	rec := doRequest(t, mux, "POST", "/api/sessions/test/lobby/add-bot", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("add first bot failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(t, mux, "POST", "/api/sessions/test/lobby/add-bot", "creator-token", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when room full, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestLobbyRemoveBot(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	createSessionViaStore(t, h, "bot-room", 4)

	doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "creator-token", nil)
	doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "creator-token", nil)

	rec := doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/remove-bot", "creator-token", map[string]interface{}{"idx": 1})
	if rec.Code != http.StatusOK {
		t.Fatalf("remove-bot failed: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &out)
	players := out["players"].([]interface{})
	if len(players) != 2 {
		t.Fatalf("expected 2 players after remove, got %d", len(players))
	}

	rec = doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/remove-bot", "creator-token", map[string]interface{}{"idx": 0})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 removing human, got %d %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/remove-bot", "wrong-token", map[string]interface{}{"idx": 0})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-creator, got %d", rec.Code)
	}
}

func TestStartAutoFillTrueDefault(t *testing.T) {
	_, mux, _ := newTestHandler(t) // max 2, only creator
	rec := doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("start failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["players_count"] != float64(2) {
		t.Fatalf("expected 2 players (1 human + autofill bot), got %v", state["players_count"])
	}
	players := state["players"].([]interface{})
	if players[0].(map[string]interface{})["is_human"] != true {
		t.Fatal("expected player 0 human")
	}
	if players[1].(map[string]interface{})["is_human"] != false {
		t.Fatal("expected player 1 bot")
	}
}

func TestStartAutoFillFalseExact(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	createSessionViaStore(t, h, "bot-room", 4)
	doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "creator-token", nil)
	doRequest(t, mux, "POST", "/api/sessions/bot-room/lobby/add-bot", "creator-token", nil)

	rec := doRequest(t, mux, "POST", "/api/game/bot-room/start", "creator-token", map[string]interface{}{"auto_fill_bots": false})
	if rec.Code != http.StatusOK {
		t.Fatalf("start failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["players_count"] != float64(3) {
		t.Fatalf("expected 3 players (1 human + 2 bots), got %v", state["players_count"])
	}
	players := state["players"].([]interface{})
	if players[0].(map[string]interface{})["is_human"] != true {
		t.Fatal("expected player 0 human")
	}
	for i := 1; i < len(players); i++ {
		if players[i].(map[string]interface{})["is_human"] != false {
			t.Fatalf("expected player %d bot", i)
		}
	}
}

func TestStartAutoFillFalseMin2(t *testing.T) {
	_, mux, _ := newTestHandler(t) // only creator
	rec := doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", map[string]interface{}{"auto_fill_bots": false})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 with <2 players and no autofill, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestStartRequiresCreatorToken(t *testing.T) {
	_, mux, _ := newTestHandler(t)

	rec := doRequest(t, mux, "POST", "/api/game/test/start", "wrong-token", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-creator start, got %d %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for creator start, got %d %s", rec.Code, rec.Body.String())
	}
}
