package game

import (
	"fmt"
	"sort"
	"sync"

	"mochi_korov/internal/metrics"
)

type Phase uint8

const (
	PhaseRoll Phase = iota
	PhaseIncome
	PhaseBuy
)

type Game struct {
	mu                sync.Mutex
	Players           []*Player
	CurrentPlayer     int
	Phase             Phase
	Market            []MarketCard
	Turn              int
	DiceResult        DiceResult
	DiceCount         int
	ExtraTurn         bool
	HarborBoosted     bool
	SwapPending       bool
	HarborUsed        bool
	MovePending       bool
	DemolishPending   bool
	DemolishRemaining int
	RenovatePending   bool
	ExhibitPending    bool
	RenovatedType     string
	DisabledCards     []string
	builtThisTurn     bool
	cityHallEligible  bool
	cityHallUsed      bool
	winner            *Player
}

type PlayerDef struct {
	Name    string
	IsHuman bool
}

type MarketCard struct {
	Card  Card `json:"card"`
	Count int  `json:"count"`
}

func (g *Game) IsGameOver() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.winner != nil
}

// CardDependencies maps a source card to the cards that depend on it.
// Disabling a source card disables all of its dependents.
var CardDependencies = map[string][]string{
	"vineyard":          {"winery", "fruit_veg_market"},
	"ranch":             {"cheese_factory"},
	"forest":            {"furniture_factory"},
	"mine":              {"furniture_factory"},
	"wheat_field":       {"fruit_veg_market"},
	"apple_orchard":     {"fruit_veg_market"},
	"corn_field":        {"fruit_veg_market"},
	"cafe":              {"food_warehouse", "soda_bottling_plant"},
	"family_restaurant": {"food_warehouse", "soda_bottling_plant"},
	"sushi_bar":         {"food_warehouse", "soda_bottling_plant"},
	"pizza_joint":       {"food_warehouse", "soda_bottling_plant"},
	"hamburger_stand":   {"food_warehouse", "soda_bottling_plant"},
	"french_restaurant": {"food_warehouse", "soda_bottling_plant"},
	"harbor_lm":         {"tuna_boat"},
}

// ProtectedCards cannot be disabled (they are starting cards / free landmark).
var ProtectedCards = map[string]bool{
	"wheat_field": true,
	"bakery":      true,
	"city_hall":   true,
}

// NormalizeDisabledCards expands a disabled list with all dependents of the
// disabled cards, removes protected cards, and returns a sorted unique list.
func NormalizeDisabledCards(disabled []string) []string {
	set := map[string]bool{}
	for _, id := range disabled {
		if !ProtectedCards[id] {
			set[id] = true
		}
	}
	changed := true
	for changed {
		changed = false
		for src, deps := range CardDependencies {
			if !set[src] {
				continue
			}
			for _, d := range deps {
				if !set[d] && !ProtectedCards[d] {
					set[d] = true
					changed = true
				}
			}
		}
	}
	result := make([]string, 0, len(set))
	for id := range set {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

func WinTarget() int {
	target := 0
	for _, lm := range AllLandmarks() {
		if lm.Price > 0 {
			target++
		}
	}
	return target
}

func NewGame(defs []PlayerDef) *Game {
	return NewGameWithDisabled(defs, nil)
}

func NewGameWithDisabled(defs []PlayerDef, disabled []string) *Game {
	players := make([]*Player, len(defs))
	for i, def := range defs {
		players[i] = NewPlayer(i, def.Name, def.IsHuman)
	}

	g := &Game{
		Players:       players,
		CurrentPlayer: 0,
		Phase:         PhaseRoll,
		Market:        initMarket(NormalizeDisabledCards(disabled)),
		DiceCount:     1,
		DisabledCards: NormalizeDisabledCards(disabled),
	}

	for _, p := range g.Players {
		if wheatField, ok := GetEstablishment("wheat_field"); ok {
			p.Cards = append(p.Cards, wheatField)
		}
		if bakery, ok := GetEstablishment("bakery"); ok {
			p.Cards = append(p.Cards, bakery)
		}
		if cityHall, ok := GetLandmark("city_hall"); ok {
			p.Landmarks = append(p.Landmarks, cityHall)
		}
	}

	return g
}

func initMarket(disabled []string) []MarketCard {
	disabledSet := map[string]bool{}
	for _, id := range disabled {
		disabledSet[id] = true
	}
	cards := AllEstablishments()
	result := make([]MarketCard, 0, len(cards))
	for _, c := range cards {
		if disabledSet[c.ID] {
			continue
		}
		stock := c.DefaultStock
		if stock == 0 {
			stock = 6
		}
		result = append(result, MarketCard{Card: c, Count: int(stock)})
	}
	return result
}

func (g *Game) Current() *Player {
	if g.CurrentPlayer < 0 || g.CurrentPlayer >= len(g.Players) {
		return nil
	}
	return g.Players[g.CurrentPlayer]
}

func (g *Game) Roll() (DiceResult, error) {
	return g.RollWith(1)
}

func (g *Game) RollWith(count int) (DiceResult, error) {
	return g.rollWith(count, false)
}

func (g *Game) RollWithHarbor(count int, useHarbor bool) (DiceResult, error) {
	return g.rollWith(count, useHarbor)
}

func (g *Game) rollWith(count int, useHarbor bool) (DiceResult, error) {
	_ = useHarbor // retained for source compatibility; Harbor is chosen at income time.
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.winner != nil {
		return DiceResult{}, fmt.Errorf("game is over")
	}
	if count < 1 || count > 3 {
		return DiceResult{}, fmt.Errorf("invalid dice count: %d (must be 1, 2 or 3)", count)
	}
	player := g.Current()
	if count == 2 && !player.CanRollTwoDice() {
		count = 1
	}
	if count == 3 && !player.CanRollThreeDice() {
		count = 2
		if !player.CanRollTwoDice() {
			count = 1
		}
	}
	result, err := RollDice(count)
	if err != nil {
		return DiceResult{}, err
	}
	g.DiceCount = count
	// Harbor is selected after the final roll, once any Radio Tower reroll is
	// complete. Keep the dice result raw until income is resolved.
	g.HarborBoosted = false
	g.DiceResult = result
	g.HarborUsed = false
	g.Phase = PhaseIncome
	return result, nil
}

func (g *Game) Reroll(indices ...[]int) (DiceResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	player := g.Current()
	if g.winner != nil {
		return DiceResult{}, fmt.Errorf("game is over")
	}
	if !player.CanReroll() || player.Rerolled {
		return DiceResult{}, fmt.Errorf("player %s cannot reroll", player.Name)
	}
	count := g.DiceCount
	if count == 0 {
		count = 1
	}
	fresh, err := RollDice(count)
	if err != nil {
		return DiceResult{}, err
	}
	result := fresh
	if len(indices) > 0 && indices[0] != nil {
		selected := map[int]bool{}
		for _, idx := range indices[0] {
			if idx >= 0 && idx < len(g.DiceResult.Numbers) {
				selected[idx] = true
			}
		}
		if len(selected) == 0 {
			return DiceResult{}, fmt.Errorf("select at least one die to reroll")
		}
		result.Numbers = append([]int(nil), g.DiceResult.Numbers...)
		for idx := range selected {
			result.Numbers[idx] = fresh.Numbers[idx]
		}
		result.Sum = 0
		for _, n := range result.Numbers {
			result.Sum += n
		}
	}
	player.Rerolled = true
	g.DiceResult = result
	return result, nil
}

type ActivationChoices struct {
	TVTargetID         *int
	BusinessTargetID   *int
	BusinessTakeCardID string
	BusinessGiveCardID string
	UseHarbor          bool
}

func (g *Game) ActivateCards() []string {
	return g.ActivateCardsWithChoices(ActivationChoices{})
}

func (g *Game) ActivateCardsWithChoices(choices ActivationChoices) []string {
	return g.activateCardsWithChoicesUsingRoll(choices, RollDice)
}

func (g *Game) activateCardsWithChoicesUsingRoll(choices ActivationChoices, rollDice func(int) (DiceResult, error)) []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Phase != PhaseIncome {
		return nil
	}
	log := make([]string, 0)
	rollSum := g.DiceResult.Sum
	if choices.UseHarbor && g.Current().HasHarbor() && len(g.DiceResult.Numbers) == 2 && rollSum >= 10 {
		g.HarborBoosted = true
		rollSum += 2
	} else {
		g.HarborBoosted = false
	}
	active := g.Current()

	// Tuna Boats activate from the main income roll (including Harbor's +2),
	// then share one separate two-die income roll among all eligible holders.
	// That special roll does not replace DiceResult or activate other cards.
	tunaBoatRoll := 0
	hasEligibleTunaBoat := false
	for _, player := range g.Players {
		if !player.HasHarbor() {
			continue
		}
		for _, card := range player.Cards {
			if card.ID == "tuna_boat" && card.ActivatesOn(rollSum) {
				hasEligibleTunaBoat = true
				break
			}
		}
		if hasEligibleTunaBoat {
			break
		}
	}
	if hasEligibleTunaBoat {
		if result, err := rollDice(2); err == nil {
			tunaBoatRoll = result.Sum
		}
	}

	type pendingPayment struct {
		from   *Player
		to     *Player
		amount int
		name   string
	}

	type aggKey struct {
		toID int
		name string
	}

	type aggregated struct {
		to     *Player
		from   *Player
		name   string
		amount int
		count  int
		isRed  bool
	}

	redPayments := make([]pendingPayment, 0)
	blueGreenPayments := make([]pendingPayment, 0)
	purpleCards := make([]Card, 0)

	for _, player := range g.Players {
		for _, card := range player.Cards {
			activationSum := rollSum
			if !card.ActivatesOn(activationSum) {
				continue
			}
			// Closed for renovation: card does not activate.
			if g.RenovatedType != "" && card.ID == g.RenovatedType {
				continue
			}

			switch card.Color {
			case ColorRed:
				if player.ID == active.ID {
					continue
				}
				if card.ID == "sushi_bar" && !player.HasHarbor() {
					continue
				}
				if card.EffectType == EffectTakeAllCoins {
					// Member's Only Club: take all of the active player's coins
					// if they have 3+ constructed landmarks.
					if active.CountLandmarks() >= 3 {
						taken := active.RemoveMoney(active.Money)
						player.AddMoney(taken)
						log = append(log, fmt.Sprintf("%s забирает все %d монет(ы) у %s через Закрытый клуб", player.Name, taken, active.Name))
					}
					continue
				}
				income := int(card.EffectValue)
				if card.MallEligible && active.HasShoppingMall() {
					income++
					log = append(log, fmt.Sprintf("%s +1 от Торгового центра (через %s)", player.Name, card.Name))
				}
				redPayments = append(redPayments, pendingPayment{
					from:   active,
					to:     player,
					amount: income,
					name:   card.Name,
				})

			case ColorBlue:
				if card.EffectType == EffectHarborBank && !player.HasHarbor() {
					continue
				}
				income := int(card.EffectValue)
				if card.ID == "tuna_boat" {
					income = tunaBoatRoll
				}
				if card.EffectType == EffectPerBoat {
					if !player.HasHarbor() {
						continue // Tuna Boat requires the Harbor landmark
					}
					income *= player.CountBoats()
				}
				if card.MallEligible && active.HasShoppingMall() {
					income++
					log = append(log, fmt.Sprintf("%s +1 от Торгового центра (через %s)", player.Name, card.Name))
				}
				if income == 0 {
					continue
				}
				blueGreenPayments = append(blueGreenPayments, pendingPayment{
					from:   nil,
					to:     player,
					amount: income,
					name:   card.Name,
				})

			case ColorGreen:
				if player.ID != active.ID {
					continue
				}
				income := int(card.EffectValue)
				switch card.EffectType {
				case EffectPerRanch:
					income *= player.CountCardsByID("ranch")
				case EffectPerGear:
					income *= player.CountGearCards()
				case EffectPerWheatIcon:
					income *= player.CountWheatIconCards()
				case EffectPerFlower:
					income *= player.CountFlowerIconCards()
				case EffectPerRed:
					income *= player.CountRedCards()
				case EffectPerBoat:
					income *= player.CountBoats()
				case EffectPerRestaurant:
					income *= player.CountRestaurants()
				case EffectPerVineyard:
					income *= player.CountVineyards()
				case EffectPerRestaurantGlobal:
					total := 0
					for _, other := range g.Players {
						total += other.CountRestaurants()
					}
					income *= total
				case EffectPayBank:
					// Loan Office: pay coins back to the bank.
					actual := player.RemoveMoney(int(card.EffectValue))
					log = append(log, fmt.Sprintf("%s платит %d монет(ы) банку (Ломбард)", player.Name, actual))
					continue
				case EffectMoveCard:
					// Moving Company: must give a non-Major card to another player.
					g.MovePending = true
					log = append(log, fmt.Sprintf("%s: Переездная компания — выберите игрока и предприятие для передачи", player.Name))
					continue
				case EffectDemolish:
					// Demolition Company: must demolish as many landmarks as copies owned.
					g.DemolishPending = true
					g.DemolishRemaining = player.CountCardsByID("demolition_company")
					log = append(log, fmt.Sprintf("%s: Снос компания — выберите достопримечательность для сноса (%d)", player.Name, g.DemolishRemaining))
					continue
				}
				if income == 0 {
					continue
				}
				if card.MallEligible && active.HasShoppingMall() {
					income++
					log = append(log, fmt.Sprintf("%s +1 от Торгового центра (через %s)", player.Name, card.Name))
				}
				if income == 0 {
					continue
				}
				blueGreenPayments = append(blueGreenPayments, pendingPayment{
					from:   nil,
					to:     player,
					amount: income,
					name:   card.Name,
				})

			case ColorPurple:
				if player.ID != active.ID {
					continue
				}
				purpleCards = append(purpleCards, card)
			}
		}
	}

	// Group repeated activations so identical cards of the same player produce a single log line.
	// Red payments are applied in counter-clockwise order starting from the active player.
	n := len(g.Players)
	if n > 0 {
		ccwOrder := make([]int, 0, n-1)
		for i := 1; i < n; i++ {
			idx := (active.ID - i + n) % n
			ccwOrder = append(ccwOrder, idx)
		}

		// Merge red payments per (to, name), preserving ccw encounter order.
		redUnique := make([]*aggregated, 0)
		redIdx := make(map[aggKey]int)
		for _, pIdx := range ccwOrder {
			for _, p := range redPayments {
				if p.to.ID != pIdx {
					continue
				}
				k := aggKey{toID: p.to.ID, name: p.name}
				if i, ok := redIdx[k]; ok {
					redUnique[i].amount += p.amount
					redUnique[i].count++
				} else {
					redIdx[k] = len(redUnique)
					redUnique = append(redUnique, &aggregated{
						to: p.to, from: p.from, name: p.name,
						amount: p.amount, count: 1, isRed: true,
					})
				}
			}
		}
		for _, a := range redUnique {
			taken := a.from.RemoveMoney(a.amount)
			a.to.AddMoney(taken)
			if a.count > 1 {
				log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s через %s (×%d)", a.to.Name, taken, a.from.Name, a.name, a.count))
			} else {
				log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s через %s", a.to.Name, taken, a.from.Name, a.name))
			}
		}
	}

	// Merge blue/green payments per (to, name), preserving first-encounter order.
	blueGreenUnique := make([]*aggregated, 0)
	blueGreenIdx := make(map[aggKey]int)
	for _, p := range blueGreenPayments {
		k := aggKey{toID: p.to.ID, name: p.name}
		if i, ok := blueGreenIdx[k]; ok {
			blueGreenUnique[i].amount += p.amount
			blueGreenUnique[i].count++
		} else {
			blueGreenIdx[k] = len(blueGreenUnique)
			blueGreenUnique = append(blueGreenUnique, &aggregated{
				to: p.to, from: p.from, name: p.name,
				amount: p.amount, count: 1, isRed: false,
			})
		}
	}
	for _, a := range blueGreenUnique {
		a.to.AddMoney(a.amount)
		if a.count > 1 {
			log = append(log, fmt.Sprintf("%s получает %d монет(ы) из банка (%s ×%d)", a.to.Name, a.amount, a.name, a.count))
		} else {
			log = append(log, fmt.Sprintf("%s получает %d монет(ы) из банка (%s)", a.to.Name, a.amount, a.name))
		}
	}

	// Purple establishments resolve after all red payments and bank income.
	for _, card := range purpleCards {
		player := active
		switch card.EffectType {
		case EffectPerPlayer:
			income := int(card.EffectValue)
			total := 0
			for _, other := range g.Players {
				if other.ID == player.ID {
					continue
				}
				total += other.RemoveMoney(income)
			}
			player.AddMoney(total)
			log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s", player.Name, total, card.Name))
		case EffectPerCupBread:
			total := 0
			for _, other := range g.Players {
				if other.ID == player.ID {
					continue
				}
				count := other.CountCardsByID("bakery") + other.CountCardsByID("cafe") + other.CountCardsByID("family_restaurant") + other.CountCardsByID("sushi_bar")
				taken := other.RemoveMoney(count * int(card.EffectValue))
				total += taken
			}
			player.AddMoney(total)
			log = append(log, fmt.Sprintf("%s получает %d монет(ы) через %s", player.Name, total, card.Name))
		case EffectStealOne:
			var target *Player
			for _, other := range g.Players {
				if other.ID == player.ID {
					continue
				}
				if choices.TVTargetID != nil && other.ID == *choices.TVTargetID {
					target = other
					break
				}
				if target == nil || other.Money > target.Money {
					target = other
				}
			}
			if target != nil {
				actual := target.RemoveMoney(int(card.EffectValue))
				player.AddMoney(actual)
				log = append(log, fmt.Sprintf("%s получает %d монет(ы) у %s через %s", player.Name, actual, target.Name, card.Name))
			}
		case EffectSwapCard:
			if choices.BusinessTargetID == nil || choices.BusinessTakeCardID == "" || choices.BusinessGiveCardID == "" {
				log = append(log, fmt.Sprintf("%s: эффект %s пропущен без выбранной пары карт", player.Name, card.Name))
				continue
			}
			var target *Player
			for _, other := range g.Players {
				if other.ID == *choices.BusinessTargetID {
					target = other
					break
				}
			}
			if target == nil || target.ID == player.ID {
				continue
			}
			ownIdx, targetIdx := -1, -1
			for i, owned := range player.Cards {
				if owned.ID == choices.BusinessGiveCardID && owned.Type != TypeLandmark && owned.Color != ColorPurple {
					ownIdx = i
					break
				}
			}
			for i, owned := range target.Cards {
				if owned.ID == choices.BusinessTakeCardID && owned.Type != TypeLandmark && owned.Color != ColorPurple {
					targetIdx = i
					break
				}
			}
			if ownIdx >= 0 && targetIdx >= 0 {
				player.Cards[ownIdx], target.Cards[targetIdx] = target.Cards[targetIdx], player.Cards[ownIdx]
				log = append(log, fmt.Sprintf("%s обменивает %s с %s у игрока %s", player.Name, choices.BusinessGiveCardID, choices.BusinessTakeCardID, target.Name))
			}
		case EffectTax:
			for _, other := range g.Players {
				if other.ID == player.ID || other.Money < 10 {
					continue
				}
				taken := other.Money / 2
				other.RemoveMoney(taken)
				player.AddMoney(taken)
			}
		case EffectTaxHalf:
			total := 0
			for _, other := range g.Players {
				if other.ID == player.ID {
					continue
				}
				if other.Money >= 10 {
					take := other.Money / 2
					total += other.RemoveMoney(take)
				}
			}
			player.AddMoney(total)
			log = append(log, fmt.Sprintf("%s забирает %d монет(ы) через Налоговую инспекцию (у игроков с 10+ монетами)", player.Name, total))
		case EffectRedistribute:
			total := 0
			for _, other := range g.Players {
				total += other.Money
			}
			share := total / len(g.Players)
			for _, other := range g.Players {
				other.Money = share
			}
			log = append(log, fmt.Sprintf("%s: Парк — все монеты разделены поровну (%d каждому)", player.Name, share))
		case EffectRenovate:
			g.RenovatePending = true
			log = append(log, fmt.Sprintf("%s: Реновация — выберите тип предприятий для закрытия", player.Name))
		case EffectInvest:
			// Tech Startup: every other player pays the owner's investment.
			if player.InvestedCoins > 0 {
				total := 0
				for _, other := range g.Players {
					if other.ID == player.ID {
						continue
					}
					total += other.RemoveMoney(player.InvestedCoins)
				}
				player.AddMoney(total)
				log = append(log, fmt.Sprintf("%s получает %d монет(ы) от Тех-стартапа (инвестиции %d×каждый)", player.Name, total, player.InvestedCoins))
			}
		case EffectExhibit:
			g.ExhibitPending = true
			log = append(log, fmt.Sprintf("%s: Выставочный зал — выберите предприятие для активации", player.Name))
		}
	}

	g.CheckDoubles()
	g.Phase = PhaseBuy
	return log
}

func (g *Game) BuyCardFromMarket(marketIndex int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Phase != PhaseBuy {
		return fmt.Errorf("cannot buy in current phase")
	}
	player := g.Current()
	if g.winner != nil {
		return fmt.Errorf("game is over")
	}
	if marketIndex < 0 || marketIndex >= len(g.Market) {
		return fmt.Errorf("invalid market index")
	}
	item := &g.Market[marketIndex]
	if item.Count <= 0 {
		return fmt.Errorf("%s is out of stock", item.Card.Name)
	}
	if !player.CanAfford(item.Card.Price) {
		return fmt.Errorf("not enough money to buy %s", item.Card.Name)
	}
	if item.Card.Color == ColorPurple && player.OwnsPurple(item.Card.ID) {
		return fmt.Errorf("you already own a %s", item.Card.Name)
	}
	item.Count--
	player.BuyCard(item.Card)
	g.builtThisTurn = true
	return nil
}

func allLandmarkDefs() []Card {
	return AllLandmarks()
}

func (g *Game) BuyLandmark(landmarkID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Phase != PhaseBuy {
		return fmt.Errorf("cannot buy in current phase")
	}
	player := g.Current()
	if g.winner != nil {
		return fmt.Errorf("game is over")
	}
	for _, lm := range allLandmarkDefs() {
		if lm.ID != landmarkID {
			continue
		}
		if lm.ID == "city_hall" {
			return fmt.Errorf("city hall is a starting landmark")
		}
		if player.OwnsLandmarkNamed(lm.Name) {
			return fmt.Errorf("%s already owns %s", player.Name, lm.Name)
		}
		if !player.CanAfford(lm.Price) {
			return fmt.Errorf("not enough money to buy %s", lm.Name)
		}
		player.BuyLandmark(lm)
		g.builtThisTurn = true
		g.checkWinLocked()
		return nil
	}
	return fmt.Errorf("unknown landmark: %s", landmarkID)
}

func (g *Game) AvailableLandmarks() []Card {
	disabledSet := map[string]bool{}
	for _, id := range g.DisabledCards {
		disabledSet[id] = true
	}
	result := make([]Card, 0)
	player := g.Current()
	for _, lm := range allLandmarkDefs() {
		if lm.ID == "city_hall" {
			continue
		}
		if disabledSet[lm.ID] {
			continue
		}
		if !player.OwnsLandmarkNamed(lm.Name) {
			result = append(result, lm)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Price < result[j].Price
	})
	return result
}

func (g *Game) AvailableMarket() []MarketCard {
	result := make([]MarketCard, 0)
	for _, item := range g.Market {
		if item.Count > 0 {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		colorOrder := map[CardColor]int{
			ColorBlue: 0, ColorGreen: 1, ColorRed: 2, ColorPurple: 3,
		}
		ci, cj := result[i].Card, result[j].Card
		if colorOrder[ci.Color] != colorOrder[cj.Color] {
			return colorOrder[ci.Color] < colorOrder[cj.Color]
		}
		if ci.Price != cj.Price {
			return ci.Price < cj.Price
		}
		return ci.Name < cj.Name
	})
	return result
}

// DoSwap performs the Business Center (Деловой центр) swap: the active player
// gives one non-purple establishment and takes one non-purple establishment
// from another player.
func (g *Game) DoSwap(giveCardID string, targetID int, takeCardID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.SwapPending {
		return fmt.Errorf("no swap pending")
	}
	if targetID < 0 || targetID >= len(g.Players) || targetID == g.CurrentPlayer {
		return fmt.Errorf("invalid swap target")
	}
	active := g.Current()
	target := g.Players[targetID]

	swapable := func(c Card) bool {
		return !c.IsLandmark() && c.Color != ColorPurple
	}

	gi := -1
	for i, c := range active.Cards {
		if c.ID == giveCardID && swapable(c) {
			gi = i
			break
		}
	}
	if gi < 0 {
		return fmt.Errorf("card to give not found")
	}

	ti := -1
	for i, c := range target.Cards {
		if c.ID == takeCardID && swapable(c) {
			ti = i
			break
		}
	}
	if ti < 0 {
		return fmt.Errorf("card to take not found")
	}

	give := active.Cards[gi]
	take := target.Cards[ti]
	active.Cards[gi] = take
	target.Cards[ti] = give
	g.SwapPending = false
	return nil
}

// DoMove performs the Moving Company action: the active player gives a
// non-Major establishment to another player and receives coins from the bank.
func (g *Game) DoMove(giveCardID string, targetID int, reward int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.MovePending {
		return fmt.Errorf("no move pending")
	}
	if targetID < 0 || targetID >= len(g.Players) || targetID == g.CurrentPlayer {
		return fmt.Errorf("invalid move target")
	}
	active := g.Current()
	target := g.Players[targetID]

	gi := -1
	for i, c := range active.Cards {
		if c.ID == giveCardID && !c.IsLandmark() && c.Color != ColorPurple {
			gi = i
			break
		}
	}
	if gi < 0 {
		return fmt.Errorf("card to give not found")
	}
	give := active.Cards[gi]
	active.Cards = append(active.Cards[:gi], active.Cards[gi+1:]...)
	target.Cards = append(target.Cards, give)
	active.AddMoney(reward)
	g.MovePending = false
	return nil
}

// DoDemolish performs the Demolition Company action: the active player
// demolishes one constructed landmark (not City Hall) and receives coins.
// Each copy of the Demolition Company requires one demolition.
func (g *Game) DoDemolish(landmarkID string, reward int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.DemolishPending {
		return fmt.Errorf("no demolish pending")
	}
	active := g.Current()
	li := -1
	for i, lm := range active.Landmarks {
		if lm.ID == landmarkID && lm.ID != "city_hall" {
			li = i
			break
		}
	}
	if li < 0 {
		return fmt.Errorf("landmark not found or cannot be demolished")
	}
	active.Landmarks = append(active.Landmarks[:li], active.Landmarks[li+1:]...)
	active.AddMoney(reward)
	g.DemolishRemaining--
	if g.DemolishRemaining <= 0 {
		g.DemolishPending = false
	}
	return nil
}

// DoRenovate performs the Renovation Company action: the chosen establishment
// type is closed for renovation for everyone; the owner earns 1 coin per such
// building from each player.
func (g *Game) DoRenovate(cardTypeID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.RenovatePending {
		return fmt.Errorf("no renovation pending")
	}
	if _, ok := GetEstablishment(cardTypeID); !ok {
		return fmt.Errorf("unknown establishment type")
	}
	active := g.Current()
	g.RenovatedType = cardTypeID
	earned := 0
	for _, other := range g.Players {
		count := other.CountCardsByID(cardTypeID)
		if count > 0 {
			paid := other.RemoveMoney(count)
			earned += paid
		}
	}
	active.AddMoney(earned)
	g.RenovatePending = false
	return nil
}

// DoInvest places one coin on the player's Tech Startup (investments).
// Only one investment per turn.
func (g *Game) DoInvest() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	active := g.Current()
	if active.CountCardsByID("tech_startup") == 0 {
		return fmt.Errorf("no tech startup")
	}
	if active.InvestedThisTurn {
		return fmt.Errorf("already invested this turn")
	}
	if active.Money <= 0 {
		return fmt.Errorf("not enough money to invest")
	}
	active.Money--
	active.InvestedCoins++
	active.InvestedThisTurn = true
	return nil
}

// DoExhibit activates another non-Major establishment instead of the
// International Exhibit Hall, then returns the hall to the market.
func (g *Game) DoExhibit(cardID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.ExhibitPending {
		return fmt.Errorf("no exhibit pending")
	}
	card, ok := GetEstablishment(cardID)
	if !ok || card.Color == ColorPurple {
		return fmt.Errorf("invalid establishment to exhibit")
	}
	active := g.Current()

	// Activate the chosen establishment exactly as if it had activated.
	switch card.EffectType {
	case EffectFromBank:
		income := int(card.EffectValue)
		if card.MallEligible && active.HasShoppingMall() {
			income++
		}
		active.AddMoney(income)
	case EffectFromActive:
		income := int(card.EffectValue)
		if card.MallEligible && active.HasShoppingMall() {
			income++
		}
		total := 0
		for _, other := range g.Players {
			if other.ID == active.ID {
				continue
			}
			total += other.RemoveMoney(income)
		}
		active.AddMoney(total)
	case EffectPerRanch:
		active.AddMoney(int(card.EffectValue) * active.CountCardsByID("ranch"))
	case EffectPerGear:
		active.AddMoney(int(card.EffectValue) * active.CountGearCards())
	case EffectPerWheatIcon:
		active.AddMoney(int(card.EffectValue) * active.CountWheatIconCards())
	case EffectPerBoat:
		if active.HasHarbor() {
			active.AddMoney(int(card.EffectValue) * active.CountBoats())
		}
	case EffectPerRestaurant:
		active.AddMoney(int(card.EffectValue) * active.CountRestaurants())
	case EffectPerFlower:
		active.AddMoney(int(card.EffectValue) * active.CountFlowerIconCards())
	case EffectPerRed:
		active.AddMoney(int(card.EffectValue) * active.CountRedCards())
	case EffectHarborBank:
		if active.HasHarbor() {
			active.AddMoney(int(card.EffectValue))
		}
	case EffectPerVineyard:
		active.AddMoney(int(card.EffectValue) * active.CountVineyards())
	case EffectPerRestaurantGlobal:
		total := 0
		for _, other := range g.Players {
			total += other.CountRestaurants()
		}
		active.AddMoney(int(card.EffectValue) * total)
	case EffectPayBank:
		active.RemoveMoney(int(card.EffectValue))
	}

	// Remove the exhibit hall from the player and return it to the market.
	exhibitID := "international_exhibit_hall"
	for i, c := range active.Cards {
		if c.ID == exhibitID {
			active.Cards = append(active.Cards[:i], active.Cards[i+1:]...)
			break
		}
	}
	for i := range g.Market {
		if g.Market[i].Card.ID == exhibitID {
			g.Market[i].Count++
			break
		}
	}
	g.ExhibitPending = false
	return nil
}

func (g *Game) EndTurn() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.winner != nil {
		return
	}
	if !g.builtThisTurn && g.Current().HasAirport() {
		g.Current().AddMoney(10)
	}
	g.builtThisTurn = false
	g.Phase = PhaseRoll
	g.Current().ResetReroll()
	g.cityHallEligible = false
	g.cityHallUsed = false
	g.Current().InvestedThisTurn = false
	g.SwapPending = false
	g.MovePending = false
	g.DemolishPending = false
	g.DemolishRemaining = 0
	g.RenovatePending = false
	g.ExhibitPending = false
	g.HarborUsed = false
	metrics.TurnsTotal.Inc()

	if g.ExtraTurn {
		g.ExtraTurn = false
		g.applyCityHallStartBonusLocked()
		return
	}

	g.CurrentPlayer = (g.CurrentPlayer + 1) % len(g.Players)
	g.Turn++
	g.applyCityHallStartBonusLocked()
}

// applyCityHallStartBonusLocked applies City Hall's start-of-turn effect once
// when the active player has no coins. The caller must hold g.mu.
func (g *Game) applyCityHallStartBonusLocked() {
	if g.cityHallEligible {
		return
	}
	g.cityHallEligible = true
	g.cityHallUsed = false
	player := g.Current()
	if player.HasCityHall() && player.Money == 0 {
		player.AddMoney(1)
		g.cityHallUsed = true
	}
}

func (g *Game) CheckDoubles() {
	if g.ExtraTurn {
		return
	}
	if len(g.DiceResult.Numbers) == 2 && g.DiceResult.Numbers[0] == g.DiceResult.Numbers[1] {
		player := g.Current()
		if player.HasTrainStation() && player.HasAmusementPark() {
			g.ExtraTurn = true
		}
	}
}

func (g *Game) CheckExtraTurnLog() string {
	if g.DiceResult.Sum == 0 || len(g.DiceResult.Numbers) != 2 || g.DiceResult.Numbers[0] != g.DiceResult.Numbers[1] {
		return ""
	}
	p := g.Current()
	if p.HasTrainStation() && p.HasAmusementPark() {
		return fmt.Sprintf("%s получает дополнительный ход (Парк развлечений + ЖД Вокзал, дубль)", p.Name)
	}
	return ""
}

func (g *Game) CheckWin() *Player {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.checkWinLocked()
}

func (g *Game) checkWinLocked() *Player {
	if g.winner != nil {
		return g.winner
	}
	for _, p := range g.Players {
		if p.CountLandmarks() >= WinTarget() {
			g.winner = p
			return p
		}
	}
	return nil
}
