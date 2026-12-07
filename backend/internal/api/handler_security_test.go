package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mochi_korov/internal/store"
)

func TestPublicSessionResponsesRedactLobbyTokens(t *testing.T) {
	st := store.NewFileStore(t.TempDir())
	if _, err := st.CreateSession("room_1", "Host", 4, "secret-token", "Host"); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveLobbyPlayers("room_1", []store.LobbyPlayer{{Name: "Host", Token: "secret-token"}, {Name: "Guest", Token: "guest-secret", IsBot: true}}); err != nil {
		t.Fatal(err)
	}
	h := &handler{store: st}

	checks := []struct {
		name string
		run  func(*httptest.ResponseRecorder)
	}{
		{"list", func(w *httptest.ResponseRecorder) {
			h.handleListSessions(w, httptest.NewRequest("GET", "/api/sessions", nil))
		}},
		{"detail", func(w *httptest.ResponseRecorder) {
			r := httptest.NewRequest("GET", "/api/sessions/room_1", nil)
			r.SetPathValue("id", "room_1")
			h.handleGetSession(w, r)
		}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			check.run(w)
			if strings.Contains(w.Body.String(), "secret-token") || strings.Contains(w.Body.String(), "guest-secret") {
				t.Fatalf("response leaked a player token: %s", w.Body.String())
			}
			var sess store.Session
			if check.name == "list" {
				var envelope struct {
					Sessions []store.Session `json:"sessions"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
					t.Fatal(err)
				}
				if len(envelope.Sessions) != 1 {
					t.Fatalf("got %d sessions", len(envelope.Sessions))
				}
				sess = envelope.Sessions[0]
			} else if err := json.Unmarshal(w.Body.Bytes(), &sess); err != nil {
				t.Fatal(err)
			}
			if len(sess.LobbyPlayers) != 2 || sess.LobbyPlayers[0].Name != "Host" || sess.LobbyPlayers[1].Name != "Guest" || !sess.LobbyPlayers[1].IsBot {
				t.Fatalf("lobby visibility lost: %+v", sess.LobbyPlayers)
			}
			stored, err := st.GetSession("room_1")
			if err != nil || stored.LobbyPlayers[0].Token != "secret-token" || stored.LobbyPlayers[1].Token != "guest-secret" {
				t.Fatalf("public response mutated stored player tokens: %+v, err=%v", stored, err)
			}
		})
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/sessions", strings.NewReader(`{"id":"room_2","name":"Host","max_players":3}`))
	h.handleCreateSession(w, r)
	if w.Code != 201 || !strings.Contains(w.Body.String(), `"token":"`) || strings.Contains(strings.Split(w.Body.String(), `"token":"`)[0], "secret-token") {
		t.Fatalf("create response missing token: %s", w.Body.String())
	}
	var created struct {
		Token   string        `json:"token"`
		Session store.Session `json:"session"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Token == "" || len(created.Session.LobbyPlayers) != 1 || created.Session.LobbyPlayers[0].Token != "" {
		t.Fatalf("unexpected create response: %+v", created)
	}
}

func TestAPIRejectsUnsafeSessionAndCardSetIDs(t *testing.T) {
	h := &handler{store: store.NewFileStore(t.TempDir())}
	tests := []struct {
		path, id string
		run      func(http.ResponseWriter, *http.Request)
	}{
		{"session", `..\outside`, h.handleGetSession},
		{"card-set", `..\outside`, h.handleGetCardSet},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/", nil)
			r.SetPathValue("id", tc.id)
			tc.run(w, r)
			if w.Code != 400 {
				t.Fatalf("got status %d, want 400", w.Code)
			}
		})
	}
}
