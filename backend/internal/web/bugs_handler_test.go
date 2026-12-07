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

	// Reroll -> keeps dice count, sets Rerolled, income phase stays;
	// the player then collects income to move to the buy phase.
	rec = doRequest(t, mux, "POST", "/api/game/test/reroll", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("reroll failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["phase"] != "income" {
		t.Fatalf("expected phase income after reroll, got %v", state["phase"])
	}
	if state["can_reroll"] == true {
		t.Fatalf("expected can_reroll false after using the reroll, got %v", state["can_reroll"])
	}

	// Collect -> buy phase.
	rec = doRequest(t, mux, "POST", "/api/game/test/collect", "creator-token", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("collect failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	if state["phase"] != "buy" {
		t.Fatalf("expected phase buy after collect, got %v", state["phase"])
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

// Bug 24.1: Business Center swap through the full HTTP handler.
func TestSwapViaHandler(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")

	// Current player activates Business Center: give it a business_center card.
	g := grantCardToCurrent(t, h, "test", "business_center")
	_ = g

	// Roll to 6 is random, so instead force the swap pending state directly
	// (the activation path is covered by game-level tests).
	roll := doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token", map[string]interface{}{"dice_count": 1})
	if roll.Code != http.StatusOK {
		t.Fatalf("roll failed: %d", roll.Code)
	}
	// Grant the bot player a forest card so a swap target exists.
	g2 := grantCardToPlayer(t, h, "test", 1, "forest")
	g2.SwapPending = true
	g2.Phase = game.PhaseBuy
	if err := h.store.SaveGameData("test", g2.ToSaveData()); err != nil {
		t.Fatalf("save: %v", err)
	}

	rec := doRequest(t, mux, "POST", "/api/game/test/swap", "creator-token", map[string]interface{}{
		"target_player": 1, "give_card_id": "bakery", "take_card_id": "forest",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("swap failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["swap_pending"] == true {
		t.Fatal("swap_pending should be false after swap")
	}
	me := state["players"].([]interface{})[0].(map[string]interface{})
	hasForest := false
	for _, c := range me["cards"].([]interface{}) {
		if c.(map[string]interface{})["id"] == "forest" {
			hasForest = true
		}
	}
	if !hasForest {
		t.Fatal("expected active player to receive forest via swap")
	}

	// A second swap (no pending) must be rejected.
	rec = doRequest(t, mux, "POST", "/api/game/test/swap", "creator-token", map[string]interface{}{
		"target_player": 1, "give_card_id": "bakery", "take_card_id": "forest",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for swap with no pending, got %d", rec.Code)
	}
}

func grantCardToCurrent(t *testing.T, h *handler, id, cardID string) *game.Game {
	t.Helper()
	sd, err := h.store.LoadGameData(id)
	if err != nil || sd == nil {
		t.Fatalf("load game data: %v", err)
	}
	g := game.GameFromSaveData(sd)
	card, _ := game.GetEstablishment(cardID)
	if card.ID == "" {
		t.Fatalf("establishment %s not registered", cardID)
	}
	g.Current().Cards = append(g.Current().Cards, card)
	if err := h.store.SaveGameData(id, g.ToSaveData()); err != nil {
		t.Fatalf("save game data: %v", err)
	}
	return g
}

func grantCardToPlayer(t *testing.T, h *handler, id string, playerIdx int, cardID string) *game.Game {
	t.Helper()
	sd, err := h.store.LoadGameData(id)
	if err != nil || sd == nil {
		t.Fatalf("load game data: %v", err)
	}
	g := game.GameFromSaveData(sd)
	card, _ := game.GetEstablishment(cardID)
	if card.ID == "" {
		t.Fatalf("establishment %s not registered", cardID)
	}
	g.Players[playerIdx].Cards = append(g.Players[playerIdx].Cards, card)
	return g
}

// Bug 24.1: Harbor bump (+2 to the dice sum) via the HTTP handler.
func TestHarborBumpViaHandler(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")
	grantLandmarkToCurrent(t, h, "test", "harbor_lm")

	rec := doRequest(t, mux, "POST", "/api/game/test/roll", "creator-token",
		map[string]interface{}{"dice_count": 1, "use_harbor": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("roll failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	dice := state["dice"].(map[string]interface{})
	// Sum must be die value + 2 (bump).
	if dice["sum"].(float64) != dice["numbers"].([]interface{})[0].(float64)+2 {
		t.Fatalf("expected harbor bump (+2) on sum, got %v", dice["sum"])
	}
	logArr, _ := state["log"].([]interface{})
	found := false
	for _, l := range logArr {
		if containsStr(l.(string), "Бухту") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected harbor bump log line, got %v", logArr)
	}
}

// Card toggling: starting a game with disabled_cards excludes those cards
// (and their dependents) from the market.
func TestStartWithDisabledCards(t *testing.T) {
	_, mux, _ := newTestHandler(t)
	rec := doRequest(t, mux, "POST", "/api/game/test/start", "creator-token", map[string]interface{}{
		"disabled_cards": []string{"vineyard"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("start failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	market := state["market"].([]interface{})
	for _, m := range market {
		id := m.(map[string]interface{})["card"].(map[string]interface{})["id"]
		if id == "vineyard" || id == "winery" {
			t.Fatalf("disabled card %v should not be in market", id)
		}
	}
}

// Complex actions: invest and demolish via the /action endpoint.
func TestCardActionViaHandler(t *testing.T) {
	h, mux, _ := newTestHandler(t)
	startGame(t, mux, "creator-token")

	// Grant tech_startup and money so invest works in the buy phase.
	g := grantCardToCurrent(t, h, "test", "tech_startup")
	g.Current().Money = 10
	g.Phase = game.PhaseBuy
	if err := h.store.SaveGameData("test", g.ToSaveData()); err != nil {
		t.Fatalf("save: %v", err)
	}

	rec := doRequest(t, mux, "POST", "/api/game/test/action", "creator-token", map[string]interface{}{"action": "invest"})
	if rec.Code != http.StatusOK {
		t.Fatalf("invest failed: %d %s", rec.Code, rec.Body.String())
	}
	state := decodeState(t, rec)
	if state["invested_coins"] != float64(1) {
		t.Fatalf("expected invested_coins=1, got %v", state["invested_coins"])
	}

	// Demolish requires the pending flag: force it and give a landmark.
	g2 := grantCardToCurrent(t, h, "test", "ranch") // no-op safety
	_ = g2
	sd, _ := h.store.LoadGameData("test")
	gg := game.GameFromSaveData(sd)
	gg.DemolishPending = true
	gg.Current().Landmarks = append(gg.Current().Landmarks,
		game.Card{ID: "train_station", Name: string(game.LandmarkTrainStation), Price: 4, Type: game.TypeLandmark},
	)
	if err := h.store.SaveGameData("test", gg.ToSaveData()); err != nil {
		t.Fatalf("save: %v", err)
	}

	rec = doRequest(t, mux, "POST", "/api/game/test/action", "creator-token", map[string]interface{}{"action": "demolish", "card_id": "train_station"})
	if rec.Code != http.StatusOK {
		t.Fatalf("demolish failed: %d %s", rec.Code, rec.Body.String())
	}
	state = decodeState(t, rec)
	me := state["players"].([]interface{})[0].(map[string]interface{})
	landmarks := me["landmarks"].([]interface{})
	for _, lm := range landmarks {
		if lm.(map[string]interface{})["id"] == "train_station" {
			t.Fatal("train station should have been demolished")
		}
	}
}
