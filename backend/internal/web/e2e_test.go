package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"mochi_korov/internal/store"

	"github.com/gorilla/websocket"
)

// newE2EServer returns a live HTTP server with a session whose host is
// "host-token" and whose max players is 2 (host + one join).
func newE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	st := store.NewFileStore(filepath.Join(dir, "data"))
	mux := http.NewServeMux()
	RegisterGameRoutes(mux, st)
	if err := st.SeedDefaults(); err != nil {
		t.Fatalf("seed defaults: %v", err)
	}
	if _, err := st.CreateSession("e2e", "e2e", 2, "host-token", "Хост"); err != nil {
		t.Fatalf("create session: %v", err)
	}
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func joinLobbyToken(t *testing.T, baseURL, sessionID, name string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name})
	req, _ := http.NewRequest("POST", baseURL+"/api/sessions/"+sessionID+"/lobby/join", bytes.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("join status = %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode join: %v", err)
	}
	return out.Token
}

func dialE2EWS(t *testing.T, ts *httptest.Server, sessionID, token string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + ts.URL[len("http"):] + "/api/game/" + sessionID + "/ws?token=" + token
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	return conn
}

func readE2E(t *testing.T, conn *websocket.Conn) map[string]interface{} {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws: %v", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode ws %q: %v", string(data), err)
	}
	return out
}

func e2eAction(t *testing.T, baseURL, path, token string, body interface{}) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	req, _ := http.NewRequest(http.MethodPost, baseURL+path, &buf)
	req.Header.Set("X-Player-Token", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// Full end-to-end game flow over live HTTP + WebSocket with two human players.
// Verifies the WS state is personalized per player (your_id) and that the
// whole roll -> collect -> buy -> end-turn cycle advances the game and keeps
// each client in the room.
func TestE2EFullGameFlowTwoPlayers(t *testing.T) {
	ts := newE2EServer(t)
	player2Token := joinLobbyToken(t, ts.URL, "e2e", "Второй")

	// Both players connect via WebSocket before the game starts.
	hostWS := dialE2EWS(t, ts, "e2e", "host-token")
	defer hostWS.Close()
	p2WS := dialE2EWS(t, ts, "e2e", player2Token)
	defer p2WS.Close()

	// Start the game as the host.
	if code := e2eAction(t, ts.URL, "/api/game/e2e/start", "host-token", nil); code != http.StatusOK {
		t.Fatalf("start failed: %d", code)
	}

	// Both clients receive the initial (personalized) state broadcast.
	hostState := readE2E(t, hostWS)
	p2State := readE2E(t, p2WS)
	if hostState["your_id"] != float64(0) {
		t.Fatalf("host your_id expected 0, got %v", hostState["your_id"])
	}
	if p2State["your_id"] != float64(1) {
		t.Fatalf("player2 your_id expected 1, got %v", p2State["your_id"])
	}
	if hostState["players_count"] != float64(2) {
		t.Fatalf("expected 2 players, got %v", hostState["players_count"])
	}

	// Host rolls one die.
	if code := e2eAction(t, ts.URL, "/api/game/e2e/roll", "host-token", map[string]interface{}{"dice_count": 1}); code != http.StatusOK {
		t.Fatalf("roll failed: %d", code)
	}
	hostState = readE2E(t, hostWS)
	readE2E(t, p2WS) // player2 also receives the broadcast
	if hostState["phase"] != "income" {
		t.Fatalf("expected income phase after roll, got %v", hostState["phase"])
	}

	// Host collects income -> buy phase.
	if code := e2eAction(t, ts.URL, "/api/game/e2e/collect", "host-token", nil); code != http.StatusOK {
		t.Fatalf("collect failed: %d", code)
	}
	hostState = readE2E(t, hostWS)
	readE2E(t, p2WS)
	if hostState["phase"] != "buy" {
		t.Fatalf("expected buy phase after collect, got %v", hostState["phase"])
	}

	// Host buys a ranch (affordable from starting 3 coins).
	if code := e2eAction(t, ts.URL, "/api/game/e2e/buy", "host-token", map[string]interface{}{"type": "market", "card_id": "ranch"}); code != http.StatusOK {
		t.Fatalf("buy failed: %d", code)
	}
	hostState = readE2E(t, hostWS)
	readE2E(t, p2WS)
	me := hostState["players"].([]interface{})[0].(map[string]interface{})
	cards := me["cards"].([]interface{})
	ranchCount := 0
	for _, c := range cards {
		if c.(map[string]interface{})["id"] == "ranch" {
			ranchCount++
		}
	}
	if ranchCount == 0 {
		t.Fatal("expected the host to have bought a ranch")
	}

	// End the turn -> next player (player 2).
	if code := e2eAction(t, ts.URL, "/api/game/e2e/end-turn", "host-token", nil); code != http.StatusOK {
		t.Fatalf("end-turn failed: %d", code)
	}
	hostState = readE2E(t, hostWS)
	p2State = readE2E(t, p2WS)
	if hostState["current_player"].(map[string]interface{})["id"] != float64(1) {
		t.Fatalf("expected current player to be player 2 after end-turn, got %v", hostState["current_player"])
	}
	if p2State["current_player"].(map[string]interface{})["id"] != float64(1) {
		t.Fatalf("player2 should also see player 2 as current, got %v", p2State["current_player"])
	}
}

// The game state survives a "page refresh": a newly connected client (simulating
// a refresh reconnecting) immediately receives the current game state, not the
// session-selection menu, and stays in the room.
func TestE2ERefreshReconnectsToSameRoom(t *testing.T) {
	ts := newE2EServer(t)
	joinLobbyToken(t, ts.URL, "e2e", "Второй")

	if code := e2eAction(t, ts.URL, "/api/game/e2e/start", "host-token", nil); code != http.StatusOK {
		t.Fatalf("start failed: %d", code)
	}
	// Make some progress.
	if code := e2eAction(t, ts.URL, "/api/game/e2e/roll", "host-token", map[string]interface{}{"dice_count": 1}); code != http.StatusOK {
		t.Fatalf("roll failed: %d", code)
	}

	// Simulate a refresh: a fresh WS connection receives the current game state.
	ws := dialE2EWS(t, ts, "e2e", "host-token")
	defer ws.Close()
	state := readE2E(t, ws)
	if state["session_id"] != "e2e" {
		t.Fatalf("expected session e2e after reconnect, got %v", state["session_id"])
	}
	if state["phase"] != "income" {
		t.Fatalf("expected to resume in income phase after refresh, got %v", state["phase"])
	}
}
