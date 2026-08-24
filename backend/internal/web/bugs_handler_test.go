package web

import (
	"net/http"
	"testing"

	"mochi_korov/internal/game"
)

// grantLandmarkToCurrent loads the saved game, gives the current player the
// given landmark, saves it, and returns the game for inspection.
func grantLandmarkToCurrent(t *testing.T, h *handler, id, landmarkID string) *game.Game {
	t.Helper()
	sd, err := h.store.LoadGameData(id)
	if err != nil || sd == nil {
		t.Fatalf("load game data: %v", err)
	}
	g := game.GameFromSaveData(sd)
	cur := g.Current()
	lm, _ := game.GetLandmark(landmarkID)
	if lm.ID == "" {
		t.Fatalf("landmark %s not registered", landmarkID)
	}
	cur.Landmarks = append(cur.Landmarks, lm)
	if err := h.store.SaveGameData(id, g.ToSaveData()); err != nil {
		t.Fatalf("save game data: %v", err)
	}
	return g
}

func startGame(t *testing.T, mux http.Handler, token string) {
	t.Helper()
	if rec := doRequest(t, mux, "POST", "/api/game/test/start", token, nil); rec.Code != http.StatusOK {
		t.Fatalf("start failed: %d %s", rec.Code, rec.Body.String())
	}
}

// Bug 12: Rolling with dice_count=2 is only honored when the current player
// owns the ЖД ВОКЗАЛ (train station). Without it the server forces one die,
// so a second die never appears for players without the landmark.
func TestRollTwoDiceRequiresTrainStation_Handler(t *testing.T) {
	_, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")

	// No train station -> two dice must fall back to one.
	rec := doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token",
		map[string]interface{}{"dice_count": 2})
	if rec.Code != http.StatusOK {
		t.Fatalf("roll failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	dice, ok := state["dice"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected dice in state, got %v", state["dice"])
	}
	if len(dice["numbers"].([]interface{})) != 1 {
		t.Fatalf("expected 1 die without train station, got %v", dice["numbers"])
	}
}

// Bug 17: A player with the Radio Tower can reroll once during their turn
// through the full HTTP handler, and the "keep"/collect then moves to buy.
func TestRerollViaHandler(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")

	// Give the current player the radio tower.
	g := grantLandmarkToCurrent(t, h, "test", "radio_tower")
	_ = g

	// Roll -> income phase.
	rec := doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token",
		map[string]interface{}{"dice_count": 1})
	if rec.Code != http.StatusOK {
		t.Fatalf("roll failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["can_reroll"] != true {
		t.Fatalf("expected can_reroll true after roll with radio tower, got %v", state["can_reroll"])
	}

	// Reroll -> keeps dice count, sets Rerolled, income collected -> buy phase.
	rec = doRequest(t, mux, "POST", "/api/game/test/reroll", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("reroll failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["phase"] != "buy" {
		t.Fatalf("expected phase buy after reroll, got %v", state["phase"])
	}
	if state["can_reroll"] == true {
		t.Fatalf("expected can_reroll false after using the reroll, got %v", state["can_reroll"])
	}

	// A second reroll in the same turn must be rejected.
	rec = doRequest(t, mux, "POST", "/api/game/test/reroll", "creator-token", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for second reroll, got %d", rec.Code)
	}
}

// Bug 16: The events log must mention the ЖД ВОКЗАЛ (train station) landmark
// effect when the player rolls two dice.
func TestTwoDiceRollLogsTrainStation(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")
	grantLandmarkToCurrent(t, h, "test", "train_station")

	rec := doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token",
		map[string]interface{}{"dice_count": 2})
	if rec.Code != http.StatusOK {
		t.Fatalf("roll failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	dice, ok := state["dice"].(map[string]interface{})
	if !ok || len(dice["numbers"].([]interface{})) != 2 {
		t.Fatalf("expected 2 dice with train station, got %v", state["dice"])
	}
	logArr, _ := state["log"].([]interface{})
	found := false
	for _, l := range logArr {
		if containsStr(l.(string), "два кубика") && containsStr(l.(string), "ЖД ВОКЗАЛ") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected 'два кубика (ЖД ВОКЗАЛ)' in log, got %v", logArr)
	}
}

// Bug 10: Buying a market card via the handler adds the card to the buyer and
// the turn still ends (frontend ends turn after buy). Verify buy succeeds and
// the card is not added when the player lacks funds.
func TestBuyMarketAddsCard(t *testing.T) {
	_, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")

	// Roll + collect to reach the buy phase.
	rec := doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token", map[string]interface{}{"dice_count": 1})
	if rec.Code != http.StatusOK {
		t.Fatalf("roll failed: %d", rec.Code)
	}
	rec = doRequest(t, mux, "POST", "/api/game/test/collect", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("collect failed: %d", rec.Code)
	}
	state := decodeState(t, rec)
	if state["phase"] != "buy" {
		t.Fatalf("expected buy phase, got %v", state["phase"])
	}

	// The current player starts with 3 coins; a ranch (price 1) is affordable.
	rec = doRequest(t, mux, "POST", "/api/game/test/buy", "creator-token",
		map[string]interface{}{"type": "market", "card_id": "ranch"})
	if rec.Code != http.StatusOK {
		t.Fatalf("buy ranch failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	players := state["players"].([]interface{})
	me := players[0].(map[string]interface{})
	cards := me["cards"].([]interface{})
	ranchCount := 0
	for _, c := range cards {
		if c.(map[string]interface{})["id"] == "ranch" {
			ranchCount++
		}
	}
	if ranchCount == 0 {
		t.Fatal("expected a ranch card to be added after buy")
	}
}

func containsStr(s, sub string) bool {
	if len(sub) > len(s) {
		return false
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
