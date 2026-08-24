package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// connectWS dials the game WebSocket for the given session/token.
func connectWS(t *testing.T, ts *httptest.Server, sessionID, token string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/api/game/" + sessionID + "/ws?token=" + token
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	return conn
}

func readWSMap(t *testing.T, conn *websocket.Conn) map[string]interface{} {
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

// Bug 2: When the host deletes a session, every connected player receives
// a session_ended message (so the frontend can return them to the session menu).
func TestDeleteSessionBroadcastsSessionEnded(t *testing.T) {
	ts := newTestServer(t)

	// Host creates the room and holds the creator token.
	token := createSession(t, ts, "room")

	// A second player joins the lobby so we can verify both get notified.
	joinReq, _ := http.NewRequest("POST", ts.URL+"/api/sessions/room/lobby/join",
		strings.NewReader(`{"name":"Второй игрок"}`))
	joinResp, err := http.DefaultClient.Do(joinReq)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	var joinOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(joinResp.Body).Decode(&joinOut); err != nil {
		t.Fatalf("decode join: %v", err)
	}
	joinResp.Body.Close()

	// Both players connect over WebSocket.
	hostConn := connectWS(t, ts, "room", token)
	defer hostConn.Close()
	playerConn := connectWS(t, ts, "room", joinOut.Token)
	defer playerConn.Close()

	// Host deletes the room.
	delReq, _ := http.NewRequest("DELETE", ts.URL+"/api/sessions/room", nil)
	delReq.Header.Set("X-Player-Token", token)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("delete status = %d, want 200", delResp.StatusCode)
	}

	// Host connection should receive session_ended.
	hostMsg := readWSMap(t, hostConn)
	if hostMsg["type"] != "session_ended" {
		t.Fatalf("host expected session_ended, got %v", hostMsg)
	}
	if hostMsg["reason"] != "host_deleted" {
		t.Fatalf("host expected reason host_deleted, got %v", hostMsg["reason"])
	}

	// Non-host player connection should also receive session_ended.
	playerMsg := readWSMap(t, playerConn)
	if playerMsg["type"] != "session_ended" {
		t.Fatalf("player expected session_ended, got %v", playerMsg)
	}
	if playerMsg["reason"] != "host_deleted" {
		t.Fatalf("player expected reason host_deleted, got %v", playerMsg["reason"])
	}
}

// Admin delete: any session can be deleted without the host token.
func TestAdminDeleteSession(t *testing.T) {
	ts := newTestServer(t)
	token := createSession(t, ts, "admroom")

	// Local request deletes without the host token.
	delReq, _ := http.NewRequest("DELETE", ts.URL+"/api/admin/sessions/admroom", nil)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("admin delete: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("admin delete status = %d, want 200", delResp.StatusCode)
	}
	// Session is gone.
	if code := deleteSession(t, ts, "admroom", token); code != http.StatusNotFound {
		t.Fatalf("expected 404 after admin delete, got %d", code)
	}
}
