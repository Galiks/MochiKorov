package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mochi_korov/internal/game"
	"mochi_korov/internal/store"
)

func authRequest(method, id, token, body string) *http.Request {
	r := httptest.NewRequest(method, "/api/sessions/"+id, strings.NewReader(body))
	r.SetPathValue("id", id)
	if token != "" {
		r.Header.Set("X-Player-Token", token)
	}
	return r
}

func TestSessionDeleteRequiresCreator(t *testing.T) {
	st := store.NewFileStore(t.TempDir())
	if _, err := st.CreateSession("room", "Host", 3, "creator", "Host"); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveLobbyPlayers("room", []store.LobbyPlayer{{Name: "Host", Token: "creator"}, {Name: "Guest", Token: "member"}}); err != nil {
		t.Fatal(err)
	}
	h := &handler{store: st}

	for _, tc := range []struct {
		token string
		want  int
	}{{"", http.StatusUnauthorized}, {"bad", http.StatusForbidden}, {"member", http.StatusForbidden}} {
		w := httptest.NewRecorder()
		h.handleDeleteSession(w, authRequest("DELETE", "room", tc.token, ""))
		if w.Code != tc.want {
			t.Fatalf("token %q: status %d, want %d", tc.token, w.Code, tc.want)
		}
		if _, err := st.GetSession("room"); err != nil {
			t.Fatalf("unauthorized delete removed session: %v", err)
		}
	}
	w := httptest.NewRecorder()
	h.handleDeleteSession(w, authRequest("DELETE", "room", "creator", ""))
	if w.Code != http.StatusOK {
		t.Fatalf("creator delete status %d: %s", w.Code, w.Body.String())
	}
}

func TestSessionGameSaveAndLoadRequireTokens(t *testing.T) {
	st := store.NewFileStore(t.TempDir())
	if _, err := st.CreateSession("room", "Host", 3, "creator", "Host"); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveLobbyPlayers("room", []store.LobbyPlayer{{Name: "Host", Token: "creator"}, {Name: "Guest", Token: "member"}}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveGameData("room", &game.SaveData{Turn: 3}); err != nil {
		t.Fatal(err)
	}
	h := &handler{store: st}

	for _, tc := range []struct {
		token string
		want  int
	}{{"", http.StatusUnauthorized}, {"bad", http.StatusForbidden}, {"member", http.StatusForbidden}} {
		w := httptest.NewRecorder()
		h.handleSaveSessionGame(w, authRequest("PUT", "room", tc.token, "not-json"))
		if w.Code != tc.want {
			t.Fatalf("save token %q: status %d, want %d (%s)", tc.token, w.Code, tc.want, w.Body.String())
		}
	}
	stored, err := st.LoadGameData("room")
	if err != nil || stored.Turn != 3 {
		t.Fatalf("unauthorized save changed game data: %+v, err=%v", stored, err)
	}
	w := httptest.NewRecorder()
	h.handleSaveSessionGame(w, authRequest("PUT", "room", "creator", `{"turn":7}`))
	if w.Code != http.StatusOK {
		t.Fatalf("creator save status %d: %s", w.Code, w.Body.String())
	}

	for _, tc := range []struct {
		token string
		want  int
	}{{"", http.StatusUnauthorized}, {"bad", http.StatusForbidden}} {
		w := httptest.NewRecorder()
		h.handleLoadSessionGame(w, authRequest("GET", "room", tc.token, ""))
		if w.Code != tc.want {
			t.Fatalf("load token %q: status %d, want %d", tc.token, w.Code, tc.want)
		}
	}
	w = httptest.NewRecorder()
	h.handleLoadSessionGame(w, authRequest("GET", "room", "member", ""))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"turn":7`) {
		t.Fatalf("member load status %d: %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	h.handleLoadSessionGame(w, authRequest("GET", "missing", "", ""))
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing session should return 404 before auth, got %d", w.Code)
	}
}
