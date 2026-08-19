package game

import (
	"fmt"
	"math/rand"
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
	mu            sync.Mutex
	Players       []*Player
	CurrentPlayer int
	Phase         Phase
	Market        []MarketCard
	Turn          int
	DiceResult    DiceResult
	DiceCount     int
	ExtraTurn     bool
	winner        *Player
}

type PlayerDef struct {
	Name    string
	IsHuman bool
}

type MarketCard struct {
	Card  Card `json:"card"`
	Count int  `json:"count"`
}

func WinTarget() int {
	return len(AllLandmarks())
}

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
		wheatField, _ := GetEstablishment("wheat_field")
		bakery, _ := GetEstablishment("bakery")
		p.Cards = append(p.Cards, wheatField, bakery)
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
	g.mu.Lock()
	defer g.mu.Unlock()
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
	g.DiceResult = result
	g.Phase = PhaseIncome
	return result, nil
}

func (g *Game) Reroll() (DiceResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	player := g.Current()
	if !player.CanReroll() || player.Rerolled {
		return DiceResult{}, fmt.Errorf("player %s cannot reroll", player.Name)
	}
	count := g.DiceCount
	if count == 0 {
		count = 1
	}
	result, err := RollDice(count)
	if err != nil {
		return DiceResult{}, err
	}
	player.Rerolled = true
	g.DiceResult = result
	return result, nil
}

func (g *Game) ActivateCards() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	log := make([]string, 0)
	rollSum := g.DiceResult.Sum
	active := g.Current()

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

	for _, player := range g.Players {
		for _, card := range player.Cards {
			if !card.ActivatesOn(rollSum) {
				continue
			}

			switch card.Color {
			case ColorRed:
				if player.ID == active.ID {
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
				income := int(card.EffectValue)
				if card.MallEligible && active.HasShoppingMall() {
					income++
					log = append(log, fmt.Sprintf("%s +1 от Торгового центра (через %s)", player.Name, card.Name))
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
					log = append(log, fmt.Sprintf("%s получает %d монет(ы) от %s (каждый платит по %d)", player.Name, total, card.Name, income))

				case EffectStealOne:
					if len(g.Players) <= 1 {
						continue
					}
					targets := make([]*Player, 0)
					for _, other := range g.Players {
						if other.ID != player.ID {
							targets = append(targets, other)
						}
					}
					target := targets[rand.Intn(len(targets))]
					income := int(card.EffectValue)
					actual := target.RemoveMoney(income)
					player.AddMoney(actual)
					log = append(log, fmt.Sprintf("%s крадёт %d монет(ы) у %s через %s", player.Name, actual, target.Name, card.Name))

				case EffectSwapCard:
					log = append(log, fmt.Sprintf("%s: эффект %s (обмен предприятиями) — требует выбора игрока", player.Name, card.Name))
				}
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
	for _, lm := range allLandmarkDefs() {
		if lm.ID != landmarkID {
			continue
		}
		if player.OwnsLandmarkNamed(lm.Name) {
			return fmt.Errorf("%s already owns %s", player.Name, lm.Name)
		}
		if !player.CanAfford(lm.Price) {
			return fmt.Errorf("not enough money to buy %s", lm.Name)
		}
		player.BuyLandmark(lm)
		g.checkWinLocked()
		return nil
	}
	return fmt.Errorf("unknown landmark: %s", landmarkID)
}

func (g *Game) AvailableLandmarks() []Card {
	result := make([]Card, 0)
	player := g.Current()
	for _, lm := range allLandmarkDefs() {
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
	g.Phase = PhaseRoll
	g.Current().ResetReroll()
	metrics.TurnsTotal.Inc()

	if g.ExtraTurn {
		g.ExtraTurn = false
		return
	}

	g.CurrentPlayer = (g.CurrentPlayer + 1) % len(g.Players)
	g.Turn++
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
	for _, p := range g.Players {
		if p.CountLandmarks() >= WinTarget() {
			g.winner = p
			return p
		}
	}
	return nil
}
