package game

import (
	"fmt"
	"testing"
)

func newTestGame() *Game {
	return NewGame([]PlayerDef{
		{Name: "Игрок", IsHuman: true},
		{Name: "Бот 1", IsHuman: false},
		{Name: "Бот 2", IsHuman: false},
	})
}

func newTestGameNoStarterCards() *Game {
	g := NewGame([]PlayerDef{
		{Name: "Игрок", IsHuman: true},
		{Name: "Бот 1", IsHuman: false},
		{Name: "Бот 2", IsHuman: false},
	})
	for _, p := range g.Players {
		p.Cards = nil
		p.Money = 0
		p.Landmarks = nil
	}
	return g
}

func setDice(g *Game, nums ...int) {
	g.DiceResult = DiceResult{Numbers: nums}
	g.DiceResult.Sum = 0
	for _, n := range nums {
		g.DiceResult.Sum += n
	}
	g.DiceCount = len(nums)
}

func TestNewGame(t *testing.T) {
	g := newTestGame()
	if len(g.Players) != 3 {
		t.Fatalf("expected 3 players, got %d", len(g.Players))
	}
	if g.CurrentPlayer != 0 {
		t.Fatalf("expected player 0 to start, got %d", g.CurrentPlayer)
	}
	if g.Phase != PhaseRoll {
		t.Fatalf("expected PhaseRoll, got %v", g.Phase)
	}
	if g.Current().Money != 3 {
		t.Fatalf("expected player 0 to have 3 money, got %d", g.Current().Money)
	}
}

func TestNewGamePlayersStartWithWheatAndBakery(t *testing.T) {
	g := newTestGame()
	for _, p := range g.Players {
		if len(p.Cards) != 2 {
			t.Fatalf("player %s should start with 2 cards, got %d", p.Name, len(p.Cards))
		}
		hasWheat := false
		hasBakery := false
		for _, c := range p.Cards {
			if c.ID == "wheat_field" {
				hasWheat = true
			}
			if c.ID == "bakery" {
				hasBakery = true
			}
		}
		if !hasWheat || !hasBakery {
			t.Fatalf("player %s should start with wheat_field and bakery, got %v", p.Name, p.Cards)
		}
	}
}

func TestNewGamePlayersStartWithNoLandmarks(t *testing.T) {
	g := newTestGame()
	for _, p := range g.Players {
		// Players start with only the free City Hall (Ратуша) landmark.
		if len(p.Landmarks) != 1 || !p.HasCityHall() {
			t.Fatalf("player %s should start with only City Hall, got %v", p.Name, p.Landmarks)
		}
		if p.CountLandmarks() != 0 {
			t.Fatalf("City Hall must not count toward constructed landmarks, got %d", p.CountLandmarks())
		}
	}
}

func TestMarketNonEmpty(t *testing.T) {
	g := newTestGame()
	if len(g.Market) == 0 {
		t.Fatal("market should not be empty")
	}
	for _, m := range g.Market {
		if m.Count <= 0 {
			t.Fatalf("market card %s should have positive stock", m.Card.ID)
		}
	}
}

func TestRollWithOneDie(t *testing.T) {
	g := newTestGame()
	result, err := g.RollWith(1)
	if err != nil {
		t.Fatalf("RollWith(1) failed: %v", err)
	}
	if len(result.Numbers) != 1 {
		t.Fatalf("expected 1 die, got %d", len(result.Numbers))
	}
	if result.Numbers[0] < 1 || result.Numbers[0] > 6 {
		t.Fatalf("die out of range: %d", result.Numbers[0])
	}
	if result.Sum != result.Numbers[0] {
		t.Fatalf("sum mismatch: %d vs %d", result.Sum, result.Numbers[0])
	}
	if g.Phase != PhaseIncome {
		t.Fatalf("expected PhaseIncome after roll, got %v", g.Phase)
	}
}

func TestRollWithTwoDiceFallsBackToOneWithoutLandmark(t *testing.T) {
	g := newTestGame()
	result, err := g.RollWith(2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Numbers) != 1 {
		t.Fatalf("expected 1 die (fallback without landmark), got %d", len(result.Numbers))
	}
}

func TestRollWithTwoDiceWithTrainStation(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
	)
	result, err := g.RollWith(2)
	if err != nil {
		t.Fatalf("RollWith(2) with train station failed: %v", err)
	}
	if len(result.Numbers) != 2 {
		t.Fatalf("expected 2 dice, got %d", len(result.Numbers))
	}
}

func TestRollWithTwoDiceWithHarborOnlyFallsBackToOne(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks,
		Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark},
	)
	result, err := g.RollWith(2)
	if err != nil {
		t.Fatalf("RollWith(2) with harbor failed: %v", err)
	}
	if len(result.Numbers) != 1 {
		t.Fatalf("harbor is decorative: expected fallback to 1 die without train station, got %d", len(result.Numbers))
	}
}

func TestInvalidDiceCount(t *testing.T) {
	g := newTestGame()
	_, err := g.RollWith(4)
	if err == nil {
		t.Fatal("expected error for invalid dice count 4")
	}
	_, err = g.RollWith(0)
	if err == nil {
		t.Fatal("expected error for invalid dice count 0")
	}
}

func TestRollWithThreeDiceFallsBackWithoutAirport(t *testing.T) {
	g := newTestGame()
	// Without the Airport landmark, requesting 3 dice falls back to 2 (or 1 without train station).
	result, err := g.RollWith(3)
	if err != nil {
		t.Fatalf("RollWith(3) failed: %v", err)
	}
	if len(result.Numbers) > 2 {
		t.Fatalf("expected fallback to <=2 dice without airport, got %d", len(result.Numbers))
	}
}

func TestRollWithThreeDiceWithAirport(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks,
		Card{ID: "airport", Name: string(LandmarkAirport), Price: 30, Type: TypeLandmark},
	)
	result, err := g.RollWith(3)
	if err != nil {
		t.Fatalf("RollWith(3) with airport failed: %v", err)
	}
	if len(result.Numbers) != 3 {
		t.Fatalf("expected 3 dice with airport, got %d", len(result.Numbers))
	}
}

func TestActivateCardsBlueFromBank(t *testing.T) {
	g := newTestGameNoStarterCards()
	g.Current().Cards = append(g.Current().Cards,
		Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	setDice(g, 1)
	g.Phase = PhaseIncome

	moneyBefore := g.Current().Money
	log := g.ActivateCards()
	if len(log) == 0 {
		t.Fatal("expected activation log")
	}
	if g.Current().Money != moneyBefore+1 {
		t.Fatalf("expected +1 money, got %d -> %d", moneyBefore, g.Current().Money)
	}
	if g.Phase != PhaseBuy {
		t.Fatalf("expected PhaseBuy after activation, got %v", g.Phase)
	}
}

func TestActivateCardsGreenOnlyForActivePlayer(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot := g.Players[1]
	human.Cards = append(human.Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	bot.Cards = append(bot.Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	setDice(g, 2)
	g.Phase = PhaseIncome
	moneyHuman := human.Money
	moneyBot := bot.Money

	_ = g.ActivateCards()

	if human.Money != moneyHuman+1 {
		t.Fatalf("active player should get green card income, got %d -> %d", moneyHuman, human.Money)
	}
	if bot.Money != moneyBot {
		t.Fatalf("non-active player should NOT get green card income, got %d -> %d", moneyBot, bot.Money)
	}
}

func TestActivateCardsRedOnlyFromActive(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot := g.Players[1]
	human.Money = 10
	bot.Money = 10
	bot.Cards = append(bot.Cards,
		Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1},
	)
	setDice(g, 3)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if human.Money != 9 {
		t.Fatalf("active player should lose 1 to bot's red card, got %d (started at 10)", human.Money)
	}
	if bot.Money != 11 {
		t.Fatalf("bot should gain 1 from active player, got %d (started at 10)", bot.Money)
	}
}

func TestActivateCardsRedNoFallbackToOtherPlayers(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot1 := g.Players[1]
	bot2 := g.Players[2]

	human.Money = 0
	bot1.Money = 10
	bot2.Money = 10

	bot1.Cards = append(bot1.Cards,
		Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 5},
	)

	setDice(g, 3)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if human.Money != 0 {
		t.Fatalf("active player should stay at 0 (no money to pay), got %d", human.Money)
	}
	if bot1.Money != 10 {
		t.Fatalf("bot should not get anything (active has no money), got %d", bot1.Money)
	}
}

func TestActivateCardsPerPlayer(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	g.Players[1].Money = 10
	g.Players[2].Money = 10
	player.Cards = append(player.Cards,
		Card{ID: "stadium", Name: "Стадион", Color: ColorPurple, Numbers: []int{6}, Price: 6, EffectType: EffectPerPlayer, EffectValue: 2},
	)
	setDice(g, 6)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 2*2 {
		t.Fatalf("expected %d money (0 start + 2*2 from stadium), got %d", 2*2, player.Money)
	}
}

func TestActivateCardsPerRanch(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "ranch", Name: "Ранчо", Color: ColorBlue, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
		Card{ID: "ranch", Name: "Ранчо", Color: ColorBlue, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
		Card{ID: "cheese_factory", Name: "Сыроварня", Color: ColorGreen, Numbers: []int{7}, Price: 5, EffectType: EffectPerRanch, EffectValue: 3},
	)
	setDice(g, 7)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 2*3 {
		t.Fatalf("expected %d money (0 start + 2*3 from 2 ranches via cheese factory), got %d", 2*3, player.Money)
	}
}

func TestActivateCardsPerGear(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "forest", Name: "Лес", Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1},
		Card{ID: "mine", Name: "Шахта", Color: ColorBlue, Numbers: []int{9}, Price: 6, EffectType: EffectFromBank, EffectValue: 5},
		Card{ID: "furniture_factory", Name: "Мебельная фабрика", Color: ColorGreen, Numbers: []int{8}, Price: 3, EffectType: EffectPerGear, EffectValue: 3},
	)
	setDice(g, 8)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 2*3 {
		t.Fatalf("expected %d money (0 start + 2*3 from forest+mine via furniture factory), got %d", 2*3, player.Money)
	}
}

func TestActivateCardsPerWheatIcon(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
		Card{ID: "apple_orchard", Name: "Яблоневый сад", Color: ColorBlue, Numbers: []int{10}, Price: 3, EffectType: EffectFromBank, EffectValue: 3},
		Card{ID: "fruit_veg_market", Name: "Фруктовый рынок", Color: ColorGreen, Numbers: []int{11, 12}, Price: 2, EffectType: EffectPerWheatIcon, EffectValue: 2},
	)
	setDice(g, 11)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 2*2 {
		t.Fatalf("expected %d money (0 start + 2*2 from wheat+apple via fruit market), got %d", 2*2, player.Money)
	}
}

func TestActivateCardsShoppingMallBonus(t *testing.T) {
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

	_ = g.ActivateCards()

	if player.Money != 2 {
		t.Fatalf("expected %d money (0 start + 1 base + 1 mall for bakery), got %d", 2, player.Money)
	}
}

func TestShoppingMallNoBonusOnNonEligible(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark},
	)
	player.Cards = append(player.Cards,
		Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, MallEligible: false},
	)
	setDice(g, 1)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 1 {
		t.Fatalf("expected %d money (0 start + 1 base, NO mall bonus for non-eligible), got %d", 1, player.Money)
	}
}

func TestActivateCardsNoActivationOnWrongNumber(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Cards = append(player.Cards,
		Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	setDice(g, 6)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 0 {
		t.Fatalf("expected no change (wrong dice), got %d", player.Money)
	}
}

func TestActivationOrderRedFirst(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot := g.Players[1]

	human.Money = 5
	bot.Money = 5

	bot.Cards = append(bot.Cards,
		Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1},
	)
	human.Cards = append(human.Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)

	setDice(g, 3)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if human.Money != 5 {
		t.Fatalf("human should have 5 (lost 1 to cafe, gained 1 from bakery), got %d", human.Money)
	}
	if bot.Money != 6 {
		t.Fatalf("bot should have 6 (gained 1 from cafe), got %d", bot.Money)
	}
}

func TestActivationOrderPreventsRedIncomeFromTakingBlueIncome(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot := g.Players[1]
	human.Money = 0
	bot.Money = 0
	bot.Cards = append(bot.Cards, Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1})
	human.Cards = append(human.Cards, Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1})
	setDice(g, 3)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if human.Money != 1 {
		t.Fatalf("blue income should be paid after red activation, got human money %d", human.Money)
	}
	if bot.Money != 0 {
		t.Fatalf("red activation should not take money the player did not have before income, got bot money %d", bot.Money)
	}
}

func TestBuyCardFromMarket(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 10
	g.Phase = PhaseBuy

	idx := -1
	for i, m := range g.Market {
		if m.Card.ID == "ranch" && m.Count > 0 {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("ranch not found in market")
	}

	err := g.BuyCardFromMarket(idx)
	if err != nil {
		t.Fatalf("BuyCardFromMarket failed: %v", err)
	}

	if g.Market[idx].Count != 5 {
		t.Fatalf("expected stock to decrease by 1 (6->5), got %d", g.Market[idx].Count)
	}
	found := false
	for _, c := range player.Cards {
		if c.ID == "ranch" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("player should have ranch card")
	}
}

func TestBuyCardNotEnoughMoney(t *testing.T) {
	g := newTestGame()
	g.Players[1].Money = 0
	g.Phase = PhaseBuy
	g.EndTurn()
	g.Phase = PhaseBuy

	for i, m := range g.Market {
		if m.Card.ID == "ranch" && m.Count > 0 {
			err := g.BuyCardFromMarket(i)
			if err != nil {
				t.Fatalf("City Hall should provide the final coin before buying: %v", err)
			}
			return
		}
	}
}

func TestCityHallBonusOnlyOncePerTurn(t *testing.T) {
	g := newTestGame()
	g.Current().Money = 0
	g.applyCityHallStartBonusLocked()
	g.Phase = PhaseBuy
	idx := -1
	for i, m := range g.Market {
		if m.Card.ID == "mine" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("mine not found")
	}
	if err := g.BuyCardFromMarket(idx); err == nil {
		t.Fatal("first purchase should remain unaffordable after City Hall coin")
	}
	if g.Current().Money != 1 {
		t.Fatalf("City Hall should grant exactly one coin, got %d", g.Current().Money)
	}
	if err := g.BuyCardFromMarket(idx); err == nil {
		t.Fatal("second failed purchase should not grant another City Hall coin")
	}
	if g.Current().Money != 1 {
		t.Fatalf("City Hall paid more than once in one turn: %d", g.Current().Money)
	}
}

func TestCityHallUsesMoneyAtTurnStart(t *testing.T) {
	g := newTestGame()
	g.Phase = PhaseBuy
	g.Current().Money = 3
	g.Current().Money = 0

	idx := g.marketIdx("ranch")
	if idx < 0 {
		t.Fatal("ranch not found")
	}
	if err := g.BuyCardFromMarket(idx); err == nil {
		t.Fatal("purchase should remain unaffordable when the player became empty after turn start")
	}
	if g.Current().Money != 0 {
		t.Fatalf("City Hall should not grant a coin outside the start-of-turn condition, got %d", g.Current().Money)
	}
}

func TestCityHallBonusAppliedAtStartOfExtraTurn(t *testing.T) {
	g := newTestGame()
	g.Current().Money = 0
	g.ExtraTurn = true
	g.EndTurn()
	if g.Current().Money != 1 {
		t.Fatalf("City Hall should pay at the start of an extra turn, got %d", g.Current().Money)
	}
}

func TestBuyCardOutOfStock(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	for i := range g.Market {
		g.Market[i].Count = 0
	}

	err := g.BuyCardFromMarket(0)
	if err == nil {
		t.Fatal("expected error for out of stock")
	}
}

func TestBuyPurpleCardUnique(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	stadiumIdx := -1
	for i, m := range g.Market {
		if m.Card.ID == "stadium" && m.Count > 0 {
			stadiumIdx = i
			break
		}
	}
	if stadiumIdx < 0 {
		t.Fatal("stadium not found in market")
	}

	err := g.BuyCardFromMarket(stadiumIdx)
	if err != nil {
		t.Fatalf("first stadium buy failed: %v", err)
	}

	err = g.BuyCardFromMarket(stadiumIdx)
	if err == nil {
		t.Fatal("expected error when buying duplicate purple card")
	}
}

func TestAvailableLandmarks(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	avail := g.AvailableLandmarks()

	if len(avail) == 0 {
		t.Fatal("expected some landmarks to be available")
	}

	player.BuyLandmark(avail[0])
	avail2 := g.AvailableLandmarks()
	for _, lm := range avail2 {
		if lm.ID == avail[0].ID {
			t.Fatal("bought landmark should not appear in available")
		}
	}
}

func TestBuyLandmark(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	avail := g.AvailableLandmarks()
	if len(avail) == 0 {
		t.Fatal("no landmarks available")
	}

	err := g.BuyLandmark(avail[0].ID)
	if err != nil {
		t.Fatalf("BuyLandmark failed: %v", err)
	}

	if !player.OwnsLandmarkNamed(avail[0].Name) {
		t.Fatal("player should own purchased landmark")
	}
}

func TestBuyLandmarkDuplicate(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	avail := g.AvailableLandmarks()
	err := g.BuyLandmark(avail[0].ID)
	if err != nil {
		t.Fatalf("first BuyLandmark failed: %v", err)
	}

	err = g.BuyLandmark(avail[0].ID)
	if err == nil {
		t.Fatal("expected error when buying duplicate landmark")
	}
}

func TestEndTurn(t *testing.T) {
	g := newTestGame()
	g.CurrentPlayer = 0
	g.Phase = PhaseBuy
	turnBefore := g.Turn

	g.EndTurn()

	if g.Phase != PhaseRoll {
		t.Fatalf("expected PhaseRoll after EndTurn, got %v", g.Phase)
	}
	if g.CurrentPlayer != 1 {
		t.Fatalf("expected next player (1), got %d", g.CurrentPlayer)
	}
	if g.Turn != turnBefore+1 {
		t.Fatalf("expected turn %d, got %d", turnBefore+1, g.Turn)
	}
}

func TestEndTurnWrapAround(t *testing.T) {
	g := newTestGame()
	g.CurrentPlayer = 2
	g.Phase = PhaseBuy

	g.EndTurn()

	if g.CurrentPlayer != 0 {
		t.Fatalf("expected wrap to player 0, got %d", g.CurrentPlayer)
	}
}

func TestEndTurnExtraTurn(t *testing.T) {
	g := newTestGame()
	g.CurrentPlayer = 0
	g.Phase = PhaseBuy
	g.ExtraTurn = true

	g.EndTurn()

	if g.CurrentPlayer != 0 {
		t.Fatalf("expected same player on extra turn, got %d", g.CurrentPlayer)
	}
	if g.ExtraTurn {
		t.Fatal("ExtraTurn should be consumed after EndTurn")
	}
}

func TestCheckWin(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	target := WinTarget()
	for i := 0; i < target; i++ {
		player.Landmarks = append(player.Landmarks,
			Card{ID: fmt.Sprintf("lm_%d", i), Name: fmt.Sprintf("LM %d", i), Price: uint8(i + 1), Type: TypeLandmark},
		)
	}

	winner := g.CheckWin()
	if winner == nil {
		t.Fatal("expected a winner")
	}
	if winner.ID != player.ID {
		t.Fatalf("expected player %d to win, got %d", player.ID, winner.ID)
	}
}

func TestCheckWinNotYet(t *testing.T) {
	g := newTestGame()
	winner := g.CheckWin()
	if winner != nil {
		t.Fatal("expected no winner at game start")
	}
}

func TestRemoveMoneyPartial(t *testing.T) {
	p := NewPlayer(0, "Test", true)
	p.Money = 3

	taken := p.RemoveMoney(5)
	if taken != 3 {
		t.Fatalf("expected to take 3 (all money), got %d", taken)
	}
	if p.Money != 0 {
		t.Fatalf("expected 0 money, got %d", p.Money)
	}
}

func TestRemoveMoneyFull(t *testing.T) {
	p := NewPlayer(0, "Test", true)
	p.Money = 10

	taken := p.RemoveMoney(5)
	if taken != 5 {
		t.Fatalf("expected to take 5, got %d", taken)
	}
	if p.Money != 5 {
		t.Fatalf("expected 5 money, got %d", p.Money)
	}
}

func TestCheckDoublesExtraTurn(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
	)

	setDice(g, 3, 3)
	g.CheckDoubles()

	if !g.ExtraTurn {
		t.Fatal("should have extra turn on doubles with train station + amusement park")
	}
}

func TestCheckDoublesNoExtraTurnWithoutTrainStation(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
	)

	setDice(g, 3, 3)
	g.CheckDoubles()

	if g.ExtraTurn {
		t.Fatal("should NOT have extra turn without train station")
	}
}

func TestToSaveDataRoundTrip(t *testing.T) {
	g := newTestGame()
	g.Current().Money = 15
	g.Current().Cards = append(g.Current().Cards,
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	setDice(g, 3, 4)
	g.Phase = PhaseBuy

	sd := g.ToSaveData()
	restored := GameFromSaveData(sd)

	if restored.CurrentPlayer != g.CurrentPlayer {
		t.Fatalf("CurrentPlayer mismatch: %d vs %d", restored.CurrentPlayer, g.CurrentPlayer)
	}
	if restored.Turn != g.Turn {
		t.Fatalf("Turn mismatch: %d vs %d", restored.Turn, g.Turn)
	}
	if restored.Phase != g.Phase {
		t.Fatalf("Phase mismatch: %v vs %v", restored.Phase, g.Phase)
	}
	if restored.Current().Money != g.Current().Money {
		t.Fatalf("Money mismatch: %d vs %d", restored.Current().Money, g.Current().Money)
	}
	if len(restored.Current().Cards) != len(g.Current().Cards) {
		t.Fatalf("Cards count mismatch: %d vs %d", len(restored.Current().Cards), len(g.Current().Cards))
	}
	if restored.DiceResult.Sum != g.DiceResult.Sum {
		t.Fatalf("DiceSum mismatch: %d vs %d", restored.DiceResult.Sum, g.DiceResult.Sum)
	}
}

func TestFormatDice(t *testing.T) {
	result := DiceResult{Numbers: []int{3, 5}, Sum: 8}
	s := FormatDice(result)
	expected := "3, 5 (сумма: 8)"
	if s != expected {
		t.Fatalf("expected %q, got %q", expected, s)
	}
}

func TestSingleDieFormat(t *testing.T) {
	result := DiceResult{Numbers: []int{4}, Sum: 4}
	s := FormatDice(result)
	expected := "4 (сумма: 4)"
	if s != expected {
		t.Fatalf("expected %q, got %q", expected, s)
	}
}

func TestShoppingMallBonusOnRedRestaurant(t *testing.T) {
	g := newTestGameNoStarterCards()
	human := g.Players[0]
	bot := g.Players[1]

	human.Landmarks = append(human.Landmarks,
		Card{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark},
	)
	human.Money = 10
	bot.Money = 10

	bot.Cards = append(bot.Cards,
		Card{ID: "family_restaurant", Name: "Семейный ресторан", Color: ColorRed, Numbers: []int{9, 10}, Price: 3, EffectType: EffectFromActive, EffectValue: 2, MallEligible: true},
	)

	setDice(g, 9)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if human.Money != 7 {
		t.Fatalf("human should lose 3 (2+1 mall) to family restaurant, got %d (started 10)", human.Money)
	}
	if bot.Money != 13 {
		t.Fatalf("bot should gain 3 (2+1 mall) from human, got %d (started 10)", bot.Money)
	}
}

func TestCheckDoublesAutoCalled(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
	)

	setDice(g, 3, 3)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if !g.ExtraTurn {
		t.Fatal("CheckDoubles should be called automatically inside ActivateCards")
	}
}

func TestCheckDoublesNotWithoutTrainStation(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
	)

	setDice(g, 4, 4)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if g.ExtraTurn {
		t.Fatal("should NOT have extra turn without train station")
	}
}

func TestTrainStationChoiceOneOrTwoDice(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
	)

	result1, err := g.RollWith(1)
	if err != nil {
		t.Fatalf("RollWith(1) with train station failed: %v", err)
	}
	if len(result1.Numbers) != 1 {
		t.Fatalf("expected 1 die with choice, got %d", len(result1.Numbers))
	}

	result2, err := g.RollWith(2)
	if err != nil {
		t.Fatalf("RollWith(2) with train station failed: %v", err)
	}
	if len(result2.Numbers) != 2 {
		t.Fatalf("expected 2 dice with choice, got %d", len(result2.Numbers))
	}
}

func TestBuyCardKeepsPhaseBuy(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	for i, m := range g.Market {
		if m.Card.ID == "ranch" && m.Count > 0 {
			_ = g.BuyCardFromMarket(i)
			break
		}
	}

	if g.Phase != PhaseBuy {
		t.Fatalf("Phase should stay PhaseBuy after buying, got %v", g.Phase)
	}
}

func TestBuyLandmarkKeepsPhaseBuy(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	avail := g.AvailableLandmarks()
	_ = g.BuyLandmark(avail[0].ID)

	if g.Phase != PhaseBuy {
		t.Fatalf("Phase should stay PhaseBuy after buying landmark, got %v", g.Phase)
	}
}

func TestRollDefaultsToOneDie(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
	)

	result, err := g.Roll()
	if err != nil {
		t.Fatalf("Roll() failed: %v", err)
	}
	if len(result.Numbers) != 1 {
		t.Fatalf("Roll() should default to 1 die, got %d", len(result.Numbers))
	}
}

func TestChainExtraTurnProtection(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Landmarks = append(player.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
	)

	g.ExtraTurn = true
	g.CheckDoubles()

	if !g.ExtraTurn {
		t.Fatal("ExtraTurn should stay true (not be overwritten by CheckDoubles)")
	}

	setDice(g, 5, 5)
	g.ExtraTurn = false
	g.CheckDoubles()

	if !g.ExtraTurn {
		t.Fatal("CheckDoubles should set ExtraTurn when not already in extra turn")
	}

	g.ExtraTurn = true
	setDice(g, 6, 6)
	g.CheckDoubles()

	if !g.ExtraTurn {
		t.Fatal("ExtraTurn should remain true")
	}
}

func TestCCWOrderRedPayments(t *testing.T) {
	g := newTestGameNoStarterCards()
	players := g.Players
	players[0].Money = 2
	players[1].Money = 0
	players[2].Money = 0

	players[1].Cards = append(players[1].Cards,
		Card{ID: "cafe", Name: "Кафе", Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1},
	)
	players[2].Cards = append(players[2].Cards,
		Card{ID: "family_restaurant", Name: "Семейный ресторан", Color: ColorRed, Numbers: []int{3}, Price: 3, EffectType: EffectFromActive, EffectValue: 2},
	)

	setDice(g, 3)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if players[2].Money != 2 {
		t.Fatalf("CCW: family_restaurant (player2) should get 2 coins (processed first), got %d", players[2].Money)
	}
	if players[1].Money != 0 {
		t.Fatalf("CCW: cafe (player1) should get 0 coins (active ran out), got %d", players[1].Money)
	}
}

func TestSaveLoadWithExtraTurn(t *testing.T) {
	g := newTestGame()
	g.ExtraTurn = true
	g.Phase = PhaseBuy

	sd := g.ToSaveData()
	if !sd.ExtraTurn {
		t.Fatal("SaveData should preserve ExtraTurn=true")
	}

	restored := GameFromSaveData(sd)
	if !restored.ExtraTurn {
		t.Fatal("restored game should preserve ExtraTurn=true")
	}
}

func TestSaveLoadWithRerolled(t *testing.T) {
	g := newTestGame()
	g.Current().Rerolled = true

	sd := g.ToSaveData()
	restored := GameFromSaveData(sd)

	if !restored.Current().Rerolled {
		t.Fatal("restored game should preserve Rerolled=true")
	}
}

func TestBuyCardFromMarketRejectsWrongPhase(t *testing.T) {
	g := newTestGame()
	g.Current().Money = 100
	g.Phase = PhaseRoll

	for i, m := range g.Market {
		if m.Card.ID == "ranch" && m.Count > 0 {
			err := g.BuyCardFromMarket(i)
			if err == nil {
				t.Fatal("should reject buy during PhaseRoll")
			}
			return
		}
	}
}

func TestBuyLandmarkRejectsWrongPhase(t *testing.T) {
	g := newTestGame()
	g.Current().Money = 100
	g.Phase = PhaseRoll

	avail := g.AvailableLandmarks()
	err := g.BuyLandmark(avail[0].ID)
	if err == nil {
		t.Fatal("should reject landmark buy during PhaseRoll")
	}
}

func TestBuyLandmarkTriggersCheckWin(t *testing.T) {
	g := newTestGame()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	target := WinTarget()
	for i := 0; i < target; i++ {
		avail := g.AvailableLandmarks()
		if len(avail) == 0 {
			break
		}
		err := g.BuyLandmark(avail[0].ID)
		if err != nil {
			t.Fatalf("BuyLandmark failed on attempt %d: %v", i, err)
		}
	}

	winner := g.CheckWin()
	if winner == nil {
		t.Fatal("CheckWin should find a winner after buying all landmarks")
	}
}

func TestActivateCardsStealOne(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	g.Players[1].Money = 10
	g.Players[2].Money = 10
	player.Cards = append(player.Cards,
		Card{ID: "tv_station", Name: "Телестанция", Color: ColorPurple, Numbers: []int{6}, Price: 7, EffectType: EffectStealOne, EffectValue: 5},
	)
	setDice(g, 6)
	g.Phase = PhaseIncome

	_ = g.ActivateCards()

	if player.Money != 5 {
		t.Fatalf("tv_station owner should steal exactly 5, got %d", player.Money)
	}
	if g.Players[1].Money+g.Players[2].Money != 15 {
		t.Fatalf("targets should total 15 after a 5-coin steal, got %d", g.Players[1].Money+g.Players[2].Money)
	}
}

func TestRerollKeepsDiceCount(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks,
		Card{ID: "radio_tower", Name: string(LandmarkRadioTower), Price: 22, Type: TypeLandmark},
	)
	g.DiceCount = 2

	result, err := g.Reroll()
	if err != nil {
		t.Fatalf("Reroll failed: %v", err)
	}
	if len(result.Numbers) != 2 {
		t.Fatalf("reroll should keep 2 dice, got %d", len(result.Numbers))
	}
	if !g.Current().Rerolled {
		t.Fatal("Rerolled should be true after reroll")
	}
}

func TestRerollRejectedWithoutRadioTower(t *testing.T) {
	g := newTestGame()
	g.DiceCount = 1
	_, err := g.Reroll()
	if err == nil {
		t.Fatal("reroll should be rejected without radio tower")
	}
}

func TestSaveDataVersion(t *testing.T) {
	g := newTestGame()
	sd := g.ToSaveData()
	if sd.Version != SaveVersion {
		t.Fatalf("expected save version %d, got %d", SaveVersion, sd.Version)
	}
}

func TestGameFromSaveDataLegacyVersion(t *testing.T) {
	legacy := &SaveData{
		Version:       0,
		Players:       []SavePlayer{{ID: 0, Name: "A", Money: 3, IsHuman: true}},
		CurrentPlayer: 0,
		Turn:          0,
		Phase:         uint8(PhaseRoll),
		DiceCount:     1,
	}
	g := GameFromSaveData(legacy)
	if g.Current() == nil {
		t.Fatal("legacy save (version 0) should load")
	}
	if g.Current().Name != "A" {
		t.Fatalf("expected player A, got %s", g.Current().Name)
	}
}

func TestAIChooseDiceCountPrefersTwoForHighNumbers(t *testing.T) {
	p := NewPlayer(0, "Bot", false)
	p.Landmarks = append(p.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
	)
	p.Cards = append(p.Cards,
		Card{ID: "cheese_factory", Name: "Сыроварня", Color: ColorGreen, Numbers: []int{7}, Price: 5, EffectType: EffectPerRanch, EffectValue: 3},
		Card{ID: "fruit_veg_market", Name: "Фруктовый рынок", Color: ColorGreen, Numbers: []int{11, 12}, Price: 2, EffectType: EffectPerWheatIcon, EffectValue: 2},
	)
	if count := aiChooseDiceCount(p); count != 2 {
		t.Fatalf("expected 2 dice for high-number cards, got %d", count)
	}
}

func TestAIChooseDiceCountPrefersOneForLowNumbers(t *testing.T) {
	p := NewPlayer(0, "Bot", false)
	p.Landmarks = append(p.Landmarks,
		Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
	)
	p.Cards = append(p.Cards,
		Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
		Card{ID: "bakery", Name: "Пекарня", Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1},
	)
	if count := aiChooseDiceCount(p); count != 1 {
		t.Fatalf("expected 1 die for low-number cards, got %d", count)
	}
}

func TestHarborSetupAndVictoryTarget(t *testing.T) {
	g := newTestGame()
	if WinTarget() != 6 {
		t.Fatalf("Harbor victory target should be six, got %d", WinTarget())
	}
	if !g.Current().HasCityHall() || g.Current().CountLandmarks() != 0 {
		t.Fatalf("City Hall should start constructed but not count toward the six landmarks")
	}
	if _, ok := GetLandmark("airport"); !ok {
		t.Fatal("Harbor setup should include Airport")
	}
	for _, id := range []string{"flower_orchard", "mackerel_boat", "tuna_boat", "flower_shop", "food_warehouse", "sushi_bar", "pizza_joint", "hamburger_stand", "publisher", "tax_office"} {
		if _, ok := GetEstablishment(id); !ok {
			t.Fatalf("missing Harbor establishment %s", id)
		}
	}
}

func TestHarborOptionalBoost(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks, Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark})
	g.Current().Landmarks = append(g.Current().Landmarks, Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark})
	for attempts := 0; attempts < 100; attempts++ {
		result, err := g.RollWithHarbor(2, true)
		if err != nil {
			t.Fatalf("Harbor roll failed: %v", err)
		}
		if result.Sum >= 10 {
			if g.HarborBoosted {
				t.Fatal("Harbor must remain unselected until income resolution")
			}
			rawSum := result.Sum
			g.ActivateCardsWithChoices(ActivationChoices{UseHarbor: true})
			if !g.HarborBoosted || g.DiceResult.Sum != rawSum {
				t.Fatalf("Harbor selection should be recorded without changing raw dice, got %+v", g.DiceResult)
			}
			return
		}
	}
	t.Fatal("did not observe a qualifying two-die Harbor roll")
}

func TestTunaBoatPaysTwoDiceSumAndNotOneDie(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks, Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Type: TypeLandmark})
	player.Cards = append(player.Cards, Card{ID: "tuna_boat", Name: "Лодка для ловли тунца", Color: ColorBlue, Numbers: []int{12, 13, 14}, EffectType: EffectHarborBank, EffectValue: 1})

	setDice(g, 6, 6)
	g.Phase = PhaseIncome
	g.activateCardsWithChoicesUsingRoll(ActivationChoices{}, func(count int) (DiceResult, error) {
		if count != 2 {
			t.Fatalf("Tuna Boat should roll two separate dice, got count %d", count)
		}
		return DiceResult{Numbers: []int{2, 4}, Sum: 6}, nil
	})
	if player.Money != 6 {
		t.Fatalf("Tuna Boat should pay its separate roll total, got %d", player.Money)
	}

	g.Phase = PhaseIncome
	setDice(g, 6)
	before := player.Money
	g.ActivateCards()
	if player.Money != before {
		t.Fatalf("Tuna Boat should not pay for a one-die result, got %d -> %d", before, player.Money)
	}
}

func TestTunaBoatUsesHarborBoostAndOneSharedSpecialRoll(t *testing.T) {
	g := newTestGameNoStarterCards()
	first, second := g.Players[0], g.Players[1]
	for _, player := range []*Player{first, second} {
		player.Landmarks = append(player.Landmarks, Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Type: TypeLandmark})
		player.Cards = append(player.Cards, Card{ID: "mackerel_boat", Name: "Mackerel Boat", Color: ColorBlue, Numbers: []int{8}, EffectType: EffectHarborBank, EffectValue: 3})
	}
	first.Cards = append(first.Cards,
		Card{ID: "tuna_boat", Name: "Tuna Boat", Color: ColorBlue, Numbers: []int{12, 13, 14}, EffectType: EffectHarborBank, EffectValue: 1},
		Card{ID: "tuna_boat", Name: "Tuna Boat", Color: ColorBlue, Numbers: []int{12, 13, 14}, EffectType: EffectHarborBank, EffectValue: 1},
	)
	second.Cards = append(second.Cards, Card{ID: "tuna_boat", Name: "Tuna Boat", Color: ColorBlue, Numbers: []int{12, 13, 14}, EffectType: EffectHarborBank, EffectValue: 1})
	setDice(g, 5, 5) // raw 10 becomes an activation sum of 12 with Harbor.
	g.Phase = PhaseIncome
	calls := 0
	g.activateCardsWithChoicesUsingRoll(ActivationChoices{UseHarbor: true}, func(count int) (DiceResult, error) {
		calls++
		if count != 2 {
			t.Fatalf("special Tuna Boat roll requested %d dice", count)
		}
		return DiceResult{Numbers: []int{3, 5}, Sum: 8}, nil
	})
	if calls != 1 {
		t.Fatalf("expected one shared special roll, got %d", calls)
	}
	if first.Money != 16 || second.Money != 8 {
		t.Fatalf("each Tuna Boat should pay the shared roll total: first=%d second=%d", first.Money, second.Money)
	}
	if g.DiceResult.Sum != 10 || !g.HarborBoosted {
		t.Fatalf("special roll should not replace main roll: dice=%+v HarborBoosted=%v", g.DiceResult, g.HarborBoosted)
	}
}

func TestTunaBoatDoesNotTriggerFromHarborSpecialRoll(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks, Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Type: TypeLandmark})
	player.Cards = append(player.Cards,
		Card{ID: "tuna_boat", Name: "Tuna Boat", Color: ColorBlue, Numbers: []int{12, 13, 14}, EffectType: EffectHarborBank, EffectValue: 1},
		Card{ID: "mackerel_boat", Name: "Mackerel Boat", Color: ColorBlue, Numbers: []int{8}, EffectType: EffectHarborBank, EffectValue: 3},
	)
	setDice(g, 6, 6)
	g.Phase = PhaseIncome
	calls := 0
	g.activateCardsWithChoicesUsingRoll(ActivationChoices{}, func(int) (DiceResult, error) {
		calls++
		return DiceResult{Numbers: []int{4, 4}, Sum: 8}, nil
	})
	if calls != 1 {
		t.Fatalf("expected one special roll, got %d", calls)
	}
	if player.Money != 8 {
		t.Fatalf("special roll must not activate Mackerel Boat; expected Tuna Boat's 8 only, got %d", player.Money)
	}
}

func TestRerollDoesNotActivateIncome(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Landmarks = append(player.Landmarks, Card{ID: "radio_tower", Name: string(LandmarkRadioTower), Type: TypeLandmark})
	player.Cards = append(player.Cards, Card{ID: "wheat_field", Name: "Пшеничное поле", Color: ColorBlue, Numbers: []int{1}, EffectType: EffectFromBank, EffectValue: 1})
	setDice(g, 1)
	g.Phase = PhaseIncome
	before := player.Money
	if _, err := g.Reroll(); err != nil {
		t.Fatalf("reroll failed: %v", err)
	}
	if player.Money != before || g.Phase != PhaseIncome {
		t.Fatalf("reroll should not resolve income: money %d -> %d, phase %v", before, player.Money, g.Phase)
	}
}

func TestRerollSelectedDicePreservesUnselectedDie(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks, Card{ID: "radio_tower", Name: string(LandmarkRadioTower), Price: 22, Type: TypeLandmark})
	setDice(g, 1, 1)
	g.Phase = PhaseIncome
	result, err := g.Reroll([]int{0})
	if err != nil {
		t.Fatalf("selected reroll failed: %v", err)
	}
	if result.Numbers[1] != 1 {
		t.Fatalf("unselected die changed: %v", result.Numbers)
	}
}

func TestFlowerShopCountsEveryFlowerIcon(t *testing.T) {
	g := NewGame([]PlayerDef{{Name: "A", IsHuman: true}})
	flowerOrchard, _ := GetEstablishment("flower_orchard")
	flowerShop, _ := GetEstablishment("flower_shop")
	g.Current().Cards = append(g.Current().Cards, flowerOrchard, flowerShop)
	g.DiceResult = DiceResult{Numbers: []int{6}, Sum: 6}
	g.Phase = PhaseIncome

	g.ActivateCards()

	if got := g.Current().Money; got != 5 {
		t.Fatalf("Flower Shop should pay 2 for the two owned Flower-icon establishments, got money %d", got)
	}
}

func TestLegacySaveAddsCityHallWithoutChangingVersion(t *testing.T) {
	sd := &SaveData{
		Version: 0,
		Players: []SavePlayer{{ID: 0, Name: "A", Money: 3}},
	}

	restored := GameFromSaveData(sd)
	if !restored.Players[0].HasCityHall() {
		t.Fatal("legacy save missing City Hall should receive the starting City Hall")
	}
	if got := restored.ToSaveData().Version; got != SaveVersion {
		t.Fatalf("save version changed during migration: got %d, want %d", got, SaveVersion)
	}
}

func TestAirportPaysWhenNothingWasBuilt(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks, Card{ID: "airport", Name: string(LandmarkAirport), Price: 30, Type: TypeLandmark})
	g.Current().Money = 0
	g.Phase = PhaseBuy
	g.EndTurn()
	if g.Players[0].Money != 10 {
		t.Fatalf("Airport should pay 10 when nothing is built, got %d", g.Players[0].Money)
	}
}

func TestAirportDoesNotPayAfterBuilding(t *testing.T) {
	g := newTestGame()
	g.Current().Landmarks = append(g.Current().Landmarks, Card{ID: "airport", Name: string(LandmarkAirport), Price: 30, Type: TypeLandmark})
	g.Current().Money = 10
	g.Phase = PhaseBuy
	idx := g.marketIdx("ranch")
	if idx < 0 {
		t.Fatal("ranch not found")
	}
	if err := g.BuyCardFromMarket(idx); err != nil {
		t.Fatalf("purchase failed: %v", err)
	}
	money := g.Current().Money
	g.EndTurn()
	if g.Players[0].Money != money {
		t.Fatalf("Airport paid after a build: %d -> %d", money, g.Players[0].Money)
	}
}

func TestActivateCardsAggregatesSameCard(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Money = 0
	bakery, _ := GetEstablishment("bakery")
	player.Cards = append(player.Cards, bakery, bakery, bakery)
	setDice(g, 2)
	g.Phase = PhaseIncome

	log := g.ActivateCards()

	aggFound := false
	for _, line := range log {
		if contains(line, "Пекарня") && contains(line, "×3") {
			aggFound = true
		}
	}
	if !aggFound {
		t.Fatalf("expected aggregated log line with ×3, got: %v", log)
	}
	if player.Money != 3 {
		t.Fatalf("expected 3 coins (3×1 from bakeries), got %d", player.Money)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func TestWinUntilAllLandmarksBought(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	for len(g.AvailableLandmarks()) > 0 {
		if err := g.BuyLandmark(g.AvailableLandmarks()[0].ID); err != nil {
			t.Fatalf("BuyLandmark failed: %v", err)
		}
	}
	if len(g.AvailableLandmarks()) != 0 {
		t.Fatalf("expected no landmarks left, got %d", len(g.AvailableLandmarks()))
	}
	winner := g.CheckWin()
	if winner == nil {
		t.Fatal("expected winner after buying all landmarks")
	}
}

func TestNoWinWithMostButNotAllLandmarks(t *testing.T) {
	g := newTestGameNoStarterCards()
	player := g.Current()
	player.Money = 100
	g.Phase = PhaseBuy

	landmarks := g.AvailableLandmarks()
	if len(landmarks) <= 1 {
		t.Fatalf("expected more than 1 landmark, got %d", len(landmarks))
	}
	for i := 0; i < len(landmarks)-1; i++ {
		if err := g.BuyLandmark(g.AvailableLandmarks()[0].ID); err != nil {
			t.Fatalf("BuyLandmark failed: %v", err)
		}
	}
	if w := g.CheckWin(); w != nil {
		t.Fatalf("expected NO winner with one landmark left, got %s", w.Name)
	}
}
