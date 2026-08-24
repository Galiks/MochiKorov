package game

import "testing"

// Bug 16: The events log must describe landmark effects when they trigger.
func TestExtraTurnLogForAmusementPark(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
	)
	setDice(g, 3, 3)
	g.Phase = PhaseIncome

	log := g.ActivateCards()
	et := g.CheckExtraTurnLog()

	if g.ExtraTurn != true {
		t.Fatalf("expected ExtraTurn on doubles with train station + amusement park")
	}
	if et == "" {
		t.Fatalf("expected a landmark-effect log line for the amusement park extra turn")
	}
	// The extra-turn log line must be present in the events log too.
	found := false
	for _, line := range append(log, et) {
		if contains(line, "дополнительный ход") && contains(line, "Парк развлечений") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected extra-turn landmark log in events, got: %v", append(log, et))
	}
}

// Bug 16: Shopping mall effect must be logged in the events.
func TestShoppingMallBonusLogged(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark},
	)
	player.Cards = append(player.Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, MallEligible: true},
	)
	setDice(g, 2)
	g.Phase = PhaseIncome

	log := g.ActivateCards()

	found := false
	for _, line := range log {
		if contains(line, "Торгового центра") || contains(line, "Торговый центр") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected shopping mall landmark effect in events log, got: %v", log)
	}
}

// Bug 17: After rolling, a player with the Radio Tower may reroll; after
// rerolling the dice they keep the (new) result and move to the buy phase.
func TestRerollKeepsResultAndMovesToBuy(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "radio_tower", Name: string(LandmarkRadioTower), Price: 22, Type: TypeLandmark},
	)
	g.DiceCount = 1
	g.DiceResult = DiceResult{Numbers: []int{1}, Sum: 1}
	g.Phase = PhaseIncome

	if !player.CanReroll() {
		t.Fatal("expected player to be able to reroll with Radio Tower")
	}

	result, err := g.Reroll()
	if err != nil {
		t.Fatalf("reroll failed: %v", err)
	}
	if len(result.Numbers) != 1 {
		t.Fatalf("expected 1 die kept after reroll, got %d", len(result.Numbers))
	}
	if !player.Rerolled {
		t.Fatal("expected Rerolled=true after reroll")
	}

	// After rerolling the player collects income (moves to buy phase) —
	// this is the "keep the current result" action. Income may be empty
	// depending on the random roll, but the phase must advance to buy.
	g.ActivateCards()
	if g.Phase != PhaseBuy {
		t.Fatalf("expected PhaseBuy after collect following reroll, got %v", g.Phase)
	}
}

// Bug 17: A player can only reroll once per turn (Rerolled flag guards it).
func TestRerollOnlyOncePerTurn(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "radio_tower", Name: string(LandmarkRadioTower), Price: 22, Type: TypeLandmark},
	)
	g.DiceCount = 1
	g.DiceResult = DiceResult{Numbers: []int{2}, Sum: 2}
	g.Phase = PhaseIncome

	if _, err := g.Reroll(); err != nil {
		t.Fatalf("first reroll failed: %v", err)
	}
	if _, err := g.Reroll(); err == nil {
		t.Fatal("expected second reroll in the same turn to be rejected")
	}
}
