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
	mu               sync.Mutex
	Players          []*Player
	CurrentPlayer    int
	Phase            Phase
	Market           []MarketCard
	Turn             int
	DiceResult       DiceResult
	DiceCount        int
	ExtraTurn        bool
	HarborBoosted    bool
	builtThisTurn    bool
	cityHallEligible bool
	cityHallUsed     bool
	winner           *Player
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

const WinTarget = 6

func NewGame(defs []PlayerDef) *Game {
	players := make([]*Player, len(defs))
	for i, def := range defs {
		players[i] = NewPlayer(i, def.Name, def.IsHuman)
	}

	g := &Game{
		Players:       players,
		CurrentPlayer: 0,
		Phase:         PhaseRoll,
		Market:        initMarket(),
		DiceCount:     1,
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

func initMarket() []MarketCard {
	cards := AllEstablishments()
	result := make([]MarketCard, 0, len(cards))
	for _, c := range cards {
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
	if count < 1 || count > 2 {
		return DiceResult{}, fmt.Errorf("invalid dice count: %d (must be 1 or 2)", count)
	}
	player := g.Current()
	if count == 2 && !player.CanRollTwoDice() {
		count = 1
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

	redPayments := make([]pendingPayment, 0)
	blueGreenPayments := make([]pendingPayment, 0)
	purpleCards := make([]Card, 0)

	for _, player := range g.Players {
		for _, card := range player.Cards {
			activationSum := rollSum
			if !card.ActivatesOn(activationSum) {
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
				income := int(card.EffectValue)
				if card.MallEligible && active.HasShoppingMall() {
					income++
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
				if card.MallEligible && active.HasShoppingMall() {
					income++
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
				}
				if income == 0 {
					continue
				}
				if card.MallEligible && active.HasShoppingMall() {
					income++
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

	n := len(g.Players)
	if n > 0 {
		ccwOrder := make([]int, 0, n-1)
		for i := 1; i < n; i++ {
			idx := (active.ID - i + n) % n
			ccwOrder = append(ccwOrder, idx)
		}

		for _, pIdx := range ccwOrder {
			for pi := len(redPayments) - 1; pi >= 0; pi-- {
				if redPayments[pi].to.ID == pIdx {
					p := redPayments[pi]
					taken := p.from.RemoveMoney(p.amount)
					p.to.AddMoney(taken)
					log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s через %s", p.to.Name, taken, p.from.Name, p.name))
					redPayments = append(redPayments[:pi], redPayments[pi+1:]...)
				}
			}
		}
		for _, p := range redPayments {
			taken := p.from.RemoveMoney(p.amount)
			p.to.AddMoney(taken)
			log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s через %s", p.to.Name, taken, p.from.Name, p.name))
		}
	} else {
		for _, p := range redPayments {
			taken := p.from.RemoveMoney(p.amount)
			p.to.AddMoney(taken)
			log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s через %s", p.to.Name, taken, p.from.Name, p.name))
		}
	}

	for _, p := range blueGreenPayments {
		p.to.AddMoney(p.amount)
		log = append(log, fmt.Sprintf("%s получает %d монет(ы) из банка (%s)", p.to.Name, p.amount, p.name))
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
	result := make([]Card, 0)
	player := g.Current()
	for _, lm := range allLandmarkDefs() {
		if lm.ID == "city_hall" {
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
		if p.CountLandmarks() >= WinTarget {
			g.winner = p
			return p
		}
	}
	return nil
}
