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

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	st := store.NewFileStore(filepath.Join(dir, "data"))
	mux := http.NewServeMux()
	RegisterGameRoutes(mux, st)
	if err := st.SeedDefaults(); err != nil {
		t.Fatalf("seed defaults: %v", err)
	}
	if _, err := st.CreateSession("test", "test", 2, "creator-token", "Тест"); err != nil {
		t.Fatalf("create session: %v", err)
	}
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func httpGameAction(t *testing.T, baseURL, path, token string, body interface{}) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req, _ := http.NewRequest(http.MethodPost, baseURL+path, &buf)
	req.Header.Set("X-Player-Token", token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func readWSMessage(t *testing.T, conn *websocket.Conn) map[string]interface{} {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws message: %v", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode ws message %q: %v", string(data), err)
	}
	return out
}

func TestWebSocketInvalidToken(t *testing.T) {
	ts := newTestServer(t)
	wsURL := "ws" + ts.URL[4:] + "/api/game/test/ws?token=nope"

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err == nil {
		conn.Close()
		t.Fatal("expected dial to fail for invalid token")
	}
}

func TestWebSocketLobbyToGameBroadcast(t *testing.T) {
	ts := newTestServer(t)
	wsURL := "ws" + ts.URL[4:] + "/api/game/test/ws?token=creator-token"

	probe, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial probe: %v", err)
	}

	probe.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if _, _, err := probe.ReadMessage(); err == nil {
		probe.Close()
		t.Fatal("no game yet: client should receive nothing until game starts")
	}
	probe.Close()

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	code := httpGameAction(t, ts.URL, "/api/game/test/start", "creator-token", nil)
	if code != http.StatusOK {
		t.Fatalf("start failed: %d", code)
	}

	state := readWSMessage(t, conn)
	if state["session_id"] != "test" {
		t.Fatalf("unexpected session_id in broadcast: %v", state["session_id"])
	}
	if state["phase"] != "roll" {
		t.Fatalf("expected phase roll in broadcast, got %v", state["phase"])
	}
}

func TestWebSocketReceivesTurnBroadcast(t *testing.T) {
	ts := newTestServer(t)

	if code := httpGameAction(t, ts.URL, "/api/game/test/start", "creator-token", nil); code != http.StatusOK {
		t.Fatalf("start failed: %d", code)
	}

	wsURL := "ws" + ts.URL[4:] + "/api/game/test/ws?token=creator-token"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	initial := readWSMessage(t, conn)
	if initial["phase"] != "roll" {
		t.Fatalf("expected initial phase roll, got %v", initial["phase"])
	}

	code := httpGameAction(t, ts.URL, "/api/game/test/roll", "creator-token", map[string]interface{}{"dice_count": 1})
	if code != http.StatusOK {
		t.Fatalf("roll failed: %d", code)
	}

	state := readWSMessage(t, conn)
	if state["phase"] != "income" {
		t.Fatalf("expected phase income after roll broadcast, got %v", state["phase"])
	}
	if state["your_id"] != float64(0) {
		t.Fatalf("expected your_id 0 for creator, got %v", state["your_id"])
	}
}
