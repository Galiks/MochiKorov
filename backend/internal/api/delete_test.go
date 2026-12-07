package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mochi_korov/internal/store"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	st := store.NewFileStore(t.TempDir())
	srv := NewServer(":0", st, "")
	ts := httptest.NewServer(withCORS(srv.httpServer.Handler))
	t.Cleanup(ts.Close)
	return ts
}

func createSession(t *testing.T, ts *httptest.Server, id string) string {
	t.Helper()
	req, err := http.NewRequest("POST", ts.URL+"/api/sessions", strings.NewReader(`{"id":"`+id+`","name":"`+id+`","max_players":2}`))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.Token
}

func deleteSession(t *testing.T, ts *httptest.Server, id, token string) int {
	t.Helper()
	req, err := http.NewRequest("DELETE", ts.URL+"/api/sessions/"+id, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("X-Player-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestDeleteSessionForbiddenWithoutCreatorToken(t *testing.T) {
	ts := newTestServer(t)
	createSession(t, ts, "sess1")

	if code := deleteSession(t, ts, "sess1", ""); code != http.StatusUnauthorized {
		t.Fatalf("no-token DELETE status = %d, want 401", code)
	}
	if code := deleteSession(t, ts, "sess1", "wrong-token"); code != http.StatusForbidden {
		t.Fatalf("wrong-token DELETE status = %d, want 403", code)
	}
	if code := deleteSession(t, ts, "missing", "any"); code != http.StatusNotFound {
		t.Fatalf("missing session DELETE status = %d, want 404", code)
	}
}

func TestDeleteSessionCreatorCanDelete(t *testing.T) {
	ts := newTestServer(t)
	token := createSession(t, ts, "room")

	if code := deleteSession(t, ts, "room", token); code != http.StatusOK {
		t.Fatalf("creator DELETE status = %d, want 200", code)
	}
	// Second delete -> session already gone -> 404
	if code := deleteSession(t, ts, "room", token); code != http.StatusNotFound {
		t.Fatalf("repeat DELETE status = %d, want 404", code)
	}
}
func TestCreateSessionSavesHostName(t *testing.T) {
	ts := newTestServer(t)

	req, _ := http.NewRequest("POST", ts.URL+"/api/sessions", strings.NewReader(`{"id":"hroom","name":"Комната","max_players":2,"host_name":"Хост Имя"}`))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}
	var out struct {
		Session struct {
			LobbyPlayers []store.LobbyPlayer `json:"lobby_players"`
		} `json:"session"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Session.LobbyPlayers) == 0 || out.Session.LobbyPlayers[0].Name != "Хост Имя" {
		t.Fatalf("expected host name 'Хост Имя', got %+v", out.Session.LobbyPlayers)
	}
}
