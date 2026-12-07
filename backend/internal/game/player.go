package game

type Player struct {
	ID               int
	Name             string
	Money            int
	Cards            []Card
	Landmarks        []Card
	IsHuman          bool
	Rerolled         bool
	InvestedCoins    int
	InvestedThisTurn bool
}

func NewPlayer(id int, name string, isHuman bool) *Player {
	return &Player{
		ID:      id,
		Name:    name,
		Money:   3,
		IsHuman: isHuman,
	}
}

func (p *Player) HasLandmark(name LandmarkName) bool {
	for _, lm := range p.Landmarks {
		if lm.Name == string(name) {
			return true
		}
	}
	return false
}

func (p *Player) HasShoppingMall() bool {
	return p.HasLandmark(LandmarkShoppingMall)
}

func (p *Player) HasTrainStation() bool {
	return p.HasLandmark(LandmarkTrainStation)
}

func (p *Player) HasAmusementPark() bool {
	return p.HasLandmark(LandmarkAmusementPark)
}

func (p *Player) HasRadioTower() bool {
	return p.HasLandmark(LandmarkRadioTower)
}

func (p *Player) HasHarbor() bool {
	return p.HasLandmark(LandmarkHarbor)
}

func (p *Player) HasAirport() bool {
	return p.HasLandmark(LandmarkAirport)
}

func (p *Player) HasCityHall() bool {
	return p.HasLandmark(LandmarkCityHall)
}

func (p *Player) CanRollTwoDice() bool {
	return p.HasTrainStation()
}

func (p *Player) CanRollThreeDice() bool {
	return p.HasAirport()
}

// CountBoats returns the number of boat cards (Mackerel + Tuna boats).
func (p *Player) CountBoats() int {
	return p.CountCardsByID("mackerel_boat") + p.CountCardsByID("tuna_boat")
}

// CountRestaurants returns the number of Cup-icon restaurants.
func (p *Player) CountRestaurants() int {
	return p.CountCardsByID("cafe") +
		p.CountCardsByID("family_restaurant") +
		p.CountCardsByID("sushi_bar") +
		p.CountCardsByID("pizza_joint") +
		p.CountCardsByID("hamburger_stand")
}

func (p *Player) CanReroll() bool {
	return p.HasRadioTower()
}

func (p *Player) CountLandmarks() int {
	count := 0
	for _, lm := range p.Landmarks {
		// City Hall is a pre-constructed starting landmark and is not one of
		// the six landmarks that must be built to win Harbor.
		if lm.Price > 0 && lm.ID != "city_hall" {
			count++
		}
	}
	return count
}

func (p *Player) CountCardsByID(id string) int {
	count := 0
	for _, c := range p.Cards {
		if c.ID == id {
			count++
		}
	}
	return count
}

func (p *Player) CountGearCards() int {
	return p.CountCardsByID("forest") + p.CountCardsByID("mine")
}

func (p *Player) CountWheatIconCards() int {
	return p.CountCardsByID("wheat_field") + p.CountCardsByID("apple_orchard") +
		p.CountCardsByID("vineyard") + p.CountCardsByID("corn_field")
}

func (p *Player) CountVineyards() int {
	return p.CountCardsByID("vineyard")
}

func (p *Player) CountFlowerIconCards() int {
	count := 0
	for _, c := range p.Cards {
		if c.Icon == IconFlower {
			count++
		}
	}
	return count
}

func (p *Player) CountRedCards() int {
	count := 0
	for _, c := range p.Cards {
		if c.Color == ColorRed {
			count++
		}
	}
	return count
}

func (p *Player) CanAfford(price uint8) bool {
	return p.Money >= int(price)
}

func (p *Player) BuyCard(card Card) {
	p.Money -= int(card.Price)
	p.Cards = append(p.Cards, card)
}

func (p *Player) BuyLandmark(card Card) {
	p.Money -= int(card.Price)
	p.Landmarks = append(p.Landmarks, card)
}

func (p *Player) AddMoney(amount int) {
	p.Money += amount
}

func (p *Player) RemoveMoney(amount int) int {
	if amount > p.Money {
		actual := p.Money
		p.Money = 0
		return actual
	}
	p.Money -= amount
	return amount
}

func (p *Player) OwnsLandmarkNamed(name string) bool {
	for _, lm := range p.Landmarks {
		if lm.Name == name {
			return true
		}
	}
	return false
}

func (p *Player) OwnsPurple(cardID string) bool {
	for _, c := range p.Cards {
		if c.ID == cardID && c.Color == ColorPurple {
			return true
		}
	}
	return false
}

func (p *Player) ResetReroll() {
	p.Rerolled = false
}
