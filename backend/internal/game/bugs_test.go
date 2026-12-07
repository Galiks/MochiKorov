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

// Bug 24.1: Business Center (Деловой центр) resolves through activation
// choices: the active player picks a target and the two cards to exchange.
func TestBusinessCenterResolvesWithChoices(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	target := g.Players[1]
	active.Cards = append(active.Cards,
		Card{ID: "business_center", Name: "Деловой центр", Color: ColorPurple, Numbers: []int{6}, Price: 8, EffectType: EffectSwapCard},
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	target.Cards = append(target.Cards,
		Card{ID: "forest", Name: "Лес", Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1},
	)
	setDice(g, 6)
	g.Phase = PhaseIncome

	targetID := target.ID
	log := g.ActivateCardsWithChoices(ActivationChoices{
		BusinessTargetID:   &targetID,
		BusinessTakeCardID: "forest",
		BusinessGiveCardID: "bakery",
	})

	if active.CountCardsByID("forest") == 0 {
		t.Fatalf("active player should take forest, log: %v", log)
	}
	if target.CountCardsByID("bakery") == 0 {
		t.Fatalf("target player should receive bakery, log: %v", log)
	}
}

func TestDoSwapExchangesCards(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	target := g.Players[1]
	active.Cards = append(active.Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	target.Cards = append(target.Cards,
		Card{ID: "forest", Name: "Лес", Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1},
	)
	g.SwapPending = true
	g.Phase = PhaseBuy

	if err := g.DoSwap("bakery", 1, "forest"); err != nil {
		t.Fatalf("DoSwap failed: %v", err)
	}
	if g.SwapPending {
		t.Fatal("SwapPending should be cleared after swap")
	}
	if active.CountCardsByID("forest") == 0 {
		t.Fatalf("active player should now own forest, cards: %v", active.Cards)
	}
	if target.CountCardsByID("bakery") == 0 {
		t.Fatalf("target player should now own bakery, cards: %v", target.Cards)
	}
}

// Bug 24.2: Harbor expansion cards are registered and available in the market.
func TestHarborExpansionCardsAvailable(t *testing.T) {
	want := []string{"flower_orchard", "mackerel_boat", "flower_shop", "sushi_bar", "pizza_joint", "hamburger_stand", "publisher"}
	g := newTestGame()
	have := map[string]bool{}
	for _, m := range g.Market {
		have[m.Card.ID] = true
	}
	for _, id := range want {
		if !have[id] {
			t.Fatalf("expected Harbor expansion card %s in market", id)
		}
	}

	// Airport landmark is available to buy.
	found := false
	for _, lm := range AllLandmarks() {
		if lm.ID == "airport" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected airport landmark to be registered")
	}
}

func TestDoSwapRejectsPurpleAndInvalid(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	target := g.Players[1]
	active.Cards = append(active.Cards,
		Card{ID: "stadium", Name: "Стадион", Color: ColorPurple, Numbers: []int{6}, Price: 6, EffectType: EffectPerPlayer, EffectValue: 2},
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	target.Cards = append(target.Cards,
		Card{ID: "forest", Name: "Лес", Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1},
	)
	g.SwapPending = true

	// Purple card cannot be given.
	if err := g.DoSwap("stadium", 1, "forest"); err == nil {
		t.Fatal("expected error swapping a purple card")
	}
	// Swap without pending must be rejected.
	g.SwapPending = false
	if err := g.DoSwap("bakery", 1, "forest"); err == nil {
		t.Fatal("expected error when no swap pending")
	}
}

// Bug 24.2: Sushi Bar (Harbor) takes money from the active player on roll 1.
func TestSushiBarTakesFromActive(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot := g.Players[1]
	human.Money = 10
	bot.Money = 10
	bot.Landmarks = append(bot.Landmarks,
		Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark},
	)
	bot.Cards = append(bot.Cards,
		Card{ID: "sushi_bar", Name: "Суши-бар", Color: ColorRed, Numbers: []int{1}, Price: 2, EffectType: EffectFromActive, EffectValue: 3, MallEligible: true},
	)
	setDice(g, 1)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if human.Money != 7 {
		t.Fatalf("active should pay 3 to sushi bar, got %d (started 10)", human.Money)
	}
	if bot.Money != 13 {
		t.Fatalf("sushi bar owner should gain 3, got %d (started 10)", bot.Money)
	}
}

// Bug 24.1: Tuna Boat pays the sum of its separate two-dice roll, shared by
// all of the owner's tuna boats (requires Harbor).
func TestTunaBoatSeparateRollIncome(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark},
	)
	player.Cards = append(player.Cards,
		Card{ID: "tuna_boat", Name: "Тунцовое судно", Color: ColorBlue, Numbers: []int{12, 13, 14}, Price: 5, EffectType: EffectHarborBank, EffectValue: 1},
		Card{ID: "mackerel_boat", Name: "Скумбриевое судно", Color: ColorBlue, Numbers: []int{8}, Price: 2, EffectType: EffectHarborBank, EffectValue: 3},
		Card{ID: "mackerel_boat", Name: "Скумбриевое судно", Color: ColorBlue, Numbers: []int{8}, Price: 2, EffectType: EffectHarborBank, EffectValue: 3},
	)
	setDice(g, 12)
	g.Phase = PhaseIncome

	g.activateCardsWithChoicesUsingRoll(ActivationChoices{}, func(count int) (DiceResult, error) {
		if count != 2 {
			t.Fatalf("Tuna Boat should roll two separate dice, got count %d", count)
		}
		return DiceResult{Numbers: []int{4, 3}, Sum: 7}, nil
	})

	// The separate roll pays its total (7) once per tuna boat activation.
	if player.Money != 7 {
		t.Fatalf("expected 7 coins from tuna boat separate roll, got %d", player.Money)
	}
}

// Bug 24.1: Tuna Boat yields nothing without the Harbor landmark.
func TestTunaBoatRequiresHarbor(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "tuna_boat", Name: "Тунцовое судно", Color: ColorBlue, Numbers: []int{12, 13, 14}, Price: 5, EffectType: EffectPerBoat, EffectValue: 2},
	)
	setDice(g, 12)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 0 {
		t.Fatalf("tuna boat without harbor should yield nothing, got %d", player.Money)
	}
}

// Bug 24.1: Winery (Винный завод) gives 6 coins per vineyard on a 9 roll.
func TestWineryPerVineyard(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "winery", Name: "Винный завод", Color: ColorGreen, Numbers: []int{9}, Price: 3, EffectType: EffectPerVineyard, EffectValue: 6},
		Card{ID: "vineyard", Name: "Виноградник", Color: ColorBlue, Numbers: []int{7}, Price: 3, EffectType: EffectFromBank, EffectValue: 3},
		Card{ID: "vineyard", Name: "Виноградник", Color: ColorBlue, Numbers: []int{7}, Price: 3, EffectType: EffectFromBank, EffectValue: 3},
	)
	setDice(g, 9)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	// 6 coins * 2 vineyards = 12.
	if player.Money != 12 {
		t.Fatalf("expected 12 coins from winery (6x2 vineyards), got %d", player.Money)
	}
}

// Bug 24.1: Loan Office pays 2 coins to the bank on activation.
func TestLoanOfficePaysBank(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Money = 10
	player.Cards = append(player.Cards,
		Card{ID: "loan_office", Name: "Ломбард", Color: ColorGreen, Numbers: []int{5, 6}, Price: 0, EffectType: EffectPayBank, EffectValue: 2},
	)
	setDice(g, 5)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 8 {
		t.Fatalf("loan office should pay 2 to bank, got %d (started 10)", player.Money)
	}
}

// Bug 24.1: Park redistributes coins evenly.
func TestParkRedistributesCoins(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	g.Players[0].Money = 2
	g.Players[1].Money = 8
	g.Players[2].Money = 8
	player.Cards = append(player.Cards,
		Card{ID: "park", Name: "Парк", Color: ColorPurple, Numbers: []int{11, 12, 13}, Price: 3, EffectType: EffectRedistribute},
	)
	setDice(g, 12)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	// Total 18 / 3 = 6 each.
	for _, p := range g.Players {
		if p.Money != 6 {
			t.Fatalf("expected 6 coins each after park, got %d", p.Money)
		}
	}
}

// Bug 24.1: Food Warehouse gives 2 coins per restaurant on a 12-13 roll.
func TestFoodWarehousePerRestaurant(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "food_warehouse", Name: "Продовольственный склад", Color: ColorGreen, Numbers: []int{12, 13}, Price: 2, EffectType: EffectPerRestaurant, EffectValue: 2},
		Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1},
		Card{ID: "pizza_joint", Name: "Пиццерия", Color: ColorRed, Numbers: []int{7}, Price: 1, EffectType: EffectFromActive, EffectValue: 1},
	)
	setDice(g, 12)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	// 2 coins * 2 restaurants = 4.
	if player.Money != 4 {
		t.Fatalf("expected 4 coins from food warehouse (2x2 restaurants), got %d", player.Money)
	}
}

// Bug 24.1: Tax Office takes half (rounded down) from opponents with 10+ coins.
func TestTaxOfficeTakesHalfFromRich(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	g.Players[1].Money = 20
	g.Players[2].Money = 8 // below threshold, untouched
	player.Cards = append(player.Cards,
		Card{ID: "tax_office", Name: "Налоговая инспекция", Color: ColorPurple, Numbers: []int{8, 9}, Price: 4, EffectType: EffectTaxHalf},
	)
	setDice(g, 8)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if g.Players[1].Money != 10 {
		t.Fatalf("rich opponent should lose half (20->10), got %d", g.Players[1].Money)
	}
	if g.Players[2].Money != 8 {
		t.Fatalf("poor opponent should be untouched, got %d", g.Players[2].Money)
	}
	if player.Money != 10 {
		t.Fatalf("tax office owner should gain 10, got %d", player.Money)
	}
}

// Bug 24.1: City Hall gives 1 coin at the start of a turn when the player has 0.
func TestCityHallGivesOneCoinWhenBroke(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Money = 0
	player.Landmarks = append(player.Landmarks,
		Card{ID: "city_hall", Name: string(LandmarkCityHall), Price: 0, Type: TypeLandmark},
	)

	g.applyCityHallStartBonusLocked()

	if player.Money != 1 {
		t.Fatalf("City Hall should grant 1 coin when broke at turn start, got %d", player.Money)
	}
}

// Card toggling: disabling the Vineyard must also disable the Winery.
func TestNormalizeDisabledCardsExpandsDependents(t *testing.T) {
	got := NormalizeDisabledCards([]string{"vineyard"})
	foundWinery := false
	for _, id := range got {
		if id == "winery" {
			foundWinery = true
		}
	}
	if !foundWinery {
		t.Fatalf("expected winery to be disabled when vineyard is, got %v", got)
	}
}

// Card toggling: protected starting cards cannot be disabled.
func TestNormalizeDisabledCardsProtectsStarters(t *testing.T) {
	got := NormalizeDisabledCards([]string{"wheat_field", "bakery", "city_hall", "ranch"})
	for _, id := range got {
		if id == "wheat_field" || id == "bakery" || id == "city_hall" {
			t.Fatalf("protected card %s should not be disabled, got %v", id, got)
		}
	}
	if len(got) == 0 {
		t.Fatalf("expected ranch (and dependents) in disabled list, got %v", got)
	}
}

// Card toggling: a disabled card is absent from the market.
func TestNewGameWithDisabledExcludesCards(t *testing.T) {
	g := NewGameWithDisabled([]PlayerDef{{Name: "A", IsHuman: true}, {Name: "B", IsHuman: false}}, []string{"vineyard"})
	for _, m := range g.Market {
		if m.Card.ID == "vineyard" || m.Card.ID == "winery" {
			t.Fatalf("disabled card %s should not be in market", m.Card.ID)
		}
	}
	// Wheat field (protected) must still be present.
	found := false
	for _, m := range g.Market {
		if m.Card.ID == "wheat_field" {
			found = true
		}
	}
	if !found {
		t.Fatal("wheat_field should remain in market")
	}
}

// Members Only Club: takes all coins from the active player with 3+ landmarks.
func TestMembersClubTakesAllCoins(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Money = 20
	// 3 constructed landmarks (price>0).
	active.Landmarks = append(active.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		Card{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark},
		Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark},
	)
	g.Players[1].Cards = append(g.Players[1].Cards,
		Card{ID: "members_club", Name: "Закрытый клуб", Color: ColorRed, Numbers: []int{12, 13, 14}, Price: 4, EffectType: EffectTakeAllCoins},
	)
	setDice(g, 12)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if active.Money != 0 {
		t.Fatalf("active with 3+ landmarks should lose all coins, got %d", active.Money)
	}
	if g.Players[1].Money != 20 {
		t.Fatalf("members club owner should gain all coins, got %d", g.Players[1].Money)
	}
}

// Moving Company: gives a non-Major card to another player and earns 4.
func TestMovingCompanyDoMove(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	target := g.Players[1]
	active.Cards = append(active.Cards,
		Card{ID: "forest", Name: "Лес", Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1},
	)
	g.MovePending = true

	if err := g.DoMove("forest", 1, 4); err != nil {
		t.Fatalf("DoMove failed: %v", err)
	}
	if active.CountCardsByID("forest") != 0 || target.CountCardsByID("forest") != 1 {
		t.Fatal("forest should move from active to target")
	}
	if active.Money != 4 {
		t.Fatalf("active should earn 4, got %d", active.Money)
	}
	if g.MovePending {
		t.Fatal("MovePending should be cleared")
	}
}

// Demolition Company: demolishes a landmark (not City Hall) and earns 8.
func TestDemolitionCompanyDoDemolish(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Landmarks = append(active.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
	)
	g.DemolishPending = true

	if err := g.DoDemolish("train_station", 8); err != nil {
		t.Fatalf("DoDemolish failed: %v", err)
	}
	if active.HasTrainStation() {
		t.Fatal("train station should be demolished")
	}
	if active.Money != 8 {
		t.Fatalf("active should earn 8, got %d", active.Money)
	}
	// City Hall cannot be demolished.
	if err := g.DoDemolish("city_hall", 8); err == nil {
		t.Fatal("city hall must not be demolishable")
	}
}

// Renovation Company: closes a type and earns 1 per such building.
func TestRenovationCompanyDoRenovate(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	g.Players[1].Money = 10
	g.Players[1].Cards = append(g.Players[1].Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	g.RenovatePending = true

	if err := g.DoRenovate("bakery"); err != nil {
		t.Fatalf("DoRenovate failed: %v", err)
	}
	if g.RenovatedType != "bakery" {
		t.Fatalf("expected renovated type bakery, got %s", g.RenovatedType)
	}
	if active.Money != 2 {
		t.Fatalf("active should earn 2 (1 per closed bakery), got %d", active.Money)
	}
	// Closed bakeries no longer activate.
	g.Players[1].Money = 10
	setDice(g, 2)
	g.Phase = PhaseIncome
	_ = g.ActivateCards()
	if g.Players[1].Money != 10 {
		t.Fatalf("renovated bakeries must not activate, got %d", g.Players[1].Money)
	}
}

// Tech Startup: investing and activation payout.
func TestTechStartupInvestAndPay(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Money = 10
	g.Players[1].Money = 10
	g.Players[2].Money = 10
	active.Cards = append(active.Cards,
		Card{ID: "tech_startup", Name: "Тех-стартап", Color: ColorPurple, Numbers: []int{10}, Price: 1, EffectType: EffectInvest},
	)
	g.Phase = PhaseBuy

	if err := g.DoInvest(); err != nil {
		t.Fatalf("DoInvest failed: %v", err)
	}
	if active.InvestedCoins != 1 || active.Money != 9 {
		t.Fatalf("expected 1 invested and 9 money, got invested=%d money=%d", active.InvestedCoins, active.Money)
	}

	setDice(g, 10)
	g.Phase = PhaseIncome
	_ = g.ActivateCards()

	// Each other player pays 1; active gains 2.
	if active.Money != 11 {
		t.Fatalf("expected active to gain 2 from startup, got %d", active.Money)
	}
	if g.Players[1].Money != 9 || g.Players[2].Money != 9 {
		t.Fatalf("others should each pay 1, got %d %d", g.Players[1].Money, g.Players[2].Money)
	}
}

// International Exhibit Hall: activates another card and returns to market.
func TestExhibitHallDoExhibit(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Cards = append(active.Cards,
		Card{ID: "international_exhibit_hall", Name: "Международный выставочный зал", Color: ColorPurple, Numbers: []int{10}, Price: 7, EffectType: EffectExhibit},
		Card{ID: "mine", Name: "Шахта", Color: ColorBlue, Numbers: []int{9}, Price: 6, EffectType: EffectFromBank, EffectValue: 5},
	)
	g.ExhibitPending = true
	before := 0
	for _, m := range g.Market {
		if m.Card.ID == "international_exhibit_hall" {
			before = m.Count
		}
	}

	if err := g.DoExhibit("mine"); err != nil {
		t.Fatalf("DoExhibit failed: %v", err)
	}
	if active.Money != 5 {
		t.Fatalf("active should earn 5 from mine via exhibit, got %d", active.Money)
	}
	if active.CountCardsByID("international_exhibit_hall") != 0 {
		t.Fatal("exhibit hall should be removed from hand")
	}
	after := 0
	for _, m := range g.Market {
		if m.Card.ID == "international_exhibit_hall" {
			after = m.Count
		}
	}
	if after != before+1 {
		t.Fatalf("exhibit hall should return to market (%d -> %d)", before, after)
	}
}

// Demolition Company: two copies require two demolitions.
func TestDemolitionCompanyMultipleCopies(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Cards = append(active.Cards,
		Card{ID: "demolition_company", Name: "Снос компания", Color: ColorGreen, Numbers: []int{4}, Price: 2, EffectType: EffectDemolish, EffectValue: 8},
		Card{ID: "demolition_company", Name: "Снос компания", Color: ColorGreen, Numbers: []int{4}, Price: 2, EffectType: EffectDemolish, EffectValue: 8},
	)
	active.Landmarks = append(active.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		Card{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark},
	)
	setDice(g, 4)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()
	if !g.DemolishPending || g.DemolishRemaining != 2 {
		t.Fatalf("expected pending with 2 remaining, got pending=%v remaining=%d", g.DemolishPending, g.DemolishRemaining)
	}

	if err := g.DoDemolish("train_station", 8); err != nil {
		t.Fatalf("first demolish failed: %v", err)
	}
	if !g.DemolishPending || g.DemolishRemaining != 1 {
		t.Fatalf("expected still pending with 1 remaining, got pending=%v remaining=%d", g.DemolishPending, g.DemolishRemaining)
	}
	if err := g.DoDemolish("shopping_mall", 8); err != nil {
		t.Fatalf("second demolish failed: %v", err)
	}
	if g.DemolishPending {
		t.Fatal("pending should be cleared after all demolitions")
	}
	if active.Money != 16 {
		t.Fatalf("expected 16 coins (8x2), got %d", active.Money)
	}
}

// Tech Startup: only one investment per turn.
func TestTechStartupOneInvestmentPerTurn(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Money = 10
	active.Cards = append(active.Cards,
		Card{ID: "tech_startup", Name: "Тех-стартап", Color: ColorPurple, Numbers: []int{10}, Price: 1, EffectType: EffectInvest},
	)
	g.Phase = PhaseBuy

	if err := g.DoInvest(); err != nil {
		t.Fatalf("first invest failed: %v", err)
	}
	if err := g.DoInvest(); err == nil {
		t.Fatal("second invest in the same turn must be rejected")
	}
}

// Exhibit Hall: full activation of a PerRestaurant card.
func TestExhibitHallPerRestaurantActivation(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Current()
	active.Cards = append(active.Cards,
		Card{ID: "international_exhibit_hall", Name: "Международный выставочный зал", Color: ColorPurple, Numbers: []int{10}, Price: 7, EffectType: EffectExhibit},
		Card{ID: "food_warehouse", Name: "Продовольственный склад", Color: ColorGreen, Numbers: []int{12, 13}, Price: 2, EffectType: EffectPerRestaurant, EffectValue: 2},
		Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1},
		Card{ID: "pizza_joint", Name: "Пиццерия", Color: ColorRed, Numbers: []int{7}, Price: 1, EffectType: EffectFromActive, EffectValue: 1},
	)
	g.ExhibitPending = true

	if err := g.DoExhibit("food_warehouse"); err != nil {
		t.Fatalf("DoExhibit failed: %v", err)
	}
	// Registry food_warehouse counts red cards: 2 coins * 2 red cards = 4.
	if active.Money != 4 {
		t.Fatalf("expected 4 coins from exhibit (per-restaurant), got %d", active.Money)
	}
}

// Publisher: takes 1 coin from each other player on a 7 roll (owner's turn only).
func TestPublisherTakesFromEach(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	g.Players[1].Money = 10
	g.Players[2].Money = 10
	player.Cards = append(player.Cards,
		Card{ID: "publisher", Name: "Издатель", Color: ColorPurple, Numbers: []int{7}, Price: 5, EffectType: EffectPerPlayer, EffectValue: 1},
	)
	setDice(g, 7)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 2 {
		t.Fatalf("publisher should earn 1 from each of 2 opponents, got %d", player.Money)
	}
	if g.Players[1].Money != 9 || g.Players[2].Money != 9 {
		t.Fatalf("opponents should each pay 1, got %d %d", g.Players[1].Money, g.Players[2].Money)
	}
}

// Purple cards activate only on their owner's turn.
func TestPurpleOnlyOnOwnersTurn(t *testing.T) {
	g := newTestGameNoStarterCards()
	active := g.Players[0]
	owner := g.Players[1]
	owner.Money = 10
	active.Money = 10
	owner.Cards = append(owner.Cards,
		Card{ID: "stadium", Name: "Стадион", Color: ColorPurple, Numbers: []int{6}, Price: 6, EffectType: EffectPerPlayer, EffectValue: 2},
	)
	setDice(g, 6)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	// Owner is not the active player: stadium must NOT activate.
	if owner.Money != 10 || active.Money != 10 {
		t.Fatalf("purple card must not activate on another player's turn, got active=%d owner=%d", active.Money, owner.Money)
	}
}
