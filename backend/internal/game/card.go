package game

import (
	"errors"
	"sync"
)

type CardIcon string

const (
	IconWheat     CardIcon = "Пшеница"
	IconRanch     CardIcon = "Ранчо"
	IconBakery    CardIcon = "Пекарня"
	IconCafe      CardIcon = "Кафе"
	IconShop      CardIcon = "Магазин"
	IconForest    CardIcon = "Лес"
	IconRest      CardIcon = "Ресторан"
	IconFactory   CardIcon = "Фабрика"
	IconFruit     CardIcon = "Фрукты"
	IconMine      CardIcon = "Шахта"
	IconMajor     CardIcon = "Крупное предприятие"
	IconApple     CardIcon = "Яблоня"
	IconHarbor    CardIcon = "Бухта"
	IconFlower    CardIcon = "Цветы"
	IconBoat      CardIcon = "Лодка"
	IconSushi     CardIcon = "Суши"
	IconPizza     CardIcon = "Пицца"
	IconBurger    CardIcon = "Бургер"
	IconWarehouse CardIcon = "Склад"
	IconCityHall  CardIcon = "Ратуша"
	IconAirport   CardIcon = "Аэропорт"
)

type CardColor string

const (
	ColorRed    CardColor = "Red"
	ColorBlue   CardColor = "Blue"
	ColorGreen  CardColor = "Green"
	ColorPurple CardColor = "Purple"
)

type LandmarkName string

const (
	LandmarkTrainStation  LandmarkName = "ЖД ВОКЗАЛ"
	LandmarkShoppingMall  LandmarkName = "ТОРГОВЫЙ ЦЕНТР"
	LandmarkAmusementPark LandmarkName = "ПАРК РАЗВЛЕЧЕНИЙ"
	LandmarkRadioTower    LandmarkName = "РАДИОВЕЩАТЕЛЬНАЯ БАШНЯ"
	LandmarkHarbor        LandmarkName = "БУХТА"
	LandmarkCityHall      LandmarkName = "РАТУША"
	LandmarkAirport       LandmarkName = "АЭРОПОРТ"
)

type CardType string

const (
	TypeEstablishment CardType = "establishment"
	TypeLandmark      CardType = "landmark"
)

type ActivationEffect int8

const (
	EffectNone         ActivationEffect = 0
	EffectPerPlayer    ActivationEffect = 1
	EffectFromBank     ActivationEffect = 2
	EffectFromActive   ActivationEffect = 3
	EffectStealOne     ActivationEffect = 4
	EffectPerRanch     ActivationEffect = 5
	EffectPerGear      ActivationEffect = 6
	EffectPerWheatIcon ActivationEffect = 7
	EffectSwapCard     ActivationEffect = 9
	EffectPerFlower    ActivationEffect = 10
	EffectHarborBank   ActivationEffect = 11
	EffectPerRed       ActivationEffect = 12
	EffectTax          ActivationEffect = 13
	EffectPerCupBread  ActivationEffect = 14
)

type Card struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	Icon         CardIcon         `json:"icon"`
	Color        CardColor        `json:"color"`
	Numbers      []int            `json:"numbers"`
	Price        uint8            `json:"price"`
	EffectType   ActivationEffect `json:"effect_type"`
	EffectValue  int8             `json:"effect_value"`
	Type         CardType         `json:"type"`
	MallEligible bool             `json:"mall_eligible"`
	DefaultStock uint8            `json:"default_stock"`
}

func (c Card) IsLandmark() bool {
	return c.Type == TypeLandmark
}

func (c Card) ActivatesOn(num int) bool {
	for _, n := range c.Numbers {
		if n == num {
			return true
		}
	}
	return false
}

var (
	establishmentRegistry map[string]Card
	landmarkRegistry      map[string]Card
	registryMu            sync.RWMutex
)

func init() {
	establishmentRegistry = make(map[string]Card)
	landmarkRegistry = make(map[string]Card)
	registerDefaultCards()
}

func registerDefaultCards() {
	// ── Base game establishments (IDW 2015) ──

	// Blue — Primary Industry (income from bank, active on anyone's turn)
	RegisterEstablishment(Card{ID: "wheat_field", Name: "Пшеничное поле", Icon: IconWheat, Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "ranch", Name: "Ранчо", Icon: IconRanch, Color: ColorBlue, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "forest", Name: "Лес", Icon: IconForest, Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "mine", Name: "Шахта", Icon: IconMine, Color: ColorBlue, Numbers: []int{9}, Price: 6, EffectType: EffectFromBank, EffectValue: 5, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "apple_orchard", Name: "Яблоневый сад", Icon: IconApple, Color: ColorBlue, Numbers: []int{10}, Price: 3, EffectType: EffectFromBank, EffectValue: 3, DefaultStock: 6})

	// Green — Secondary Industry (income from bank, active only on your turn)
	RegisterEstablishment(Card{ID: "bakery", Name: "Пекарня", Icon: IconBakery, Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, MallEligible: true, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "convenience_store", Name: "Магазин", Icon: IconShop, Color: ColorGreen, Numbers: []int{4}, Price: 2, EffectType: EffectFromBank, EffectValue: 3, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "cheese_factory", Name: "Сыроварня", Icon: IconFactory, Color: ColorGreen, Numbers: []int{7}, Price: 5, EffectType: EffectPerRanch, EffectValue: 3, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "furniture_factory", Name: "Мебельная фабрика", Icon: IconFactory, Color: ColorGreen, Numbers: []int{8}, Price: 3, EffectType: EffectPerGear, EffectValue: 3, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "fruit_veg_market", Name: "Фруктовый рынок", Icon: IconFruit, Color: ColorGreen, Numbers: []int{11, 12}, Price: 2, EffectType: EffectPerWheatIcon, EffectValue: 2, DefaultStock: 6})

	// Red — Restaurants (take coins from the player who rolled)
	RegisterEstablishment(Card{ID: "cafe", Name: "Кафе", Icon: IconCafe, Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1, MallEligible: true, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "family_restaurant", Name: "Семейный ресторан", Icon: IconRest, Color: ColorRed, Numbers: []int{9, 10}, Price: 3, EffectType: EffectFromActive, EffectValue: 2, MallEligible: true, DefaultStock: 6})

	// Purple — Major Establishments (unique, active only on your turn)
	RegisterEstablishment(Card{ID: "stadium", Name: "Стадион", Icon: IconMajor, Color: ColorPurple, Numbers: []int{6}, Price: 6, EffectType: EffectPerPlayer, EffectValue: 2, DefaultStock: 5})
	RegisterEstablishment(Card{ID: "tv_station", Name: "Телестанция", Icon: IconMajor, Color: ColorPurple, Numbers: []int{6}, Price: 7, EffectType: EffectStealOne, EffectValue: 5, DefaultStock: 5})
	RegisterEstablishment(Card{ID: "business_center", Name: "Деловой центр", Icon: IconMajor, Color: ColorPurple, Numbers: []int{6}, Price: 8, EffectType: EffectSwapCard, EffectValue: 0, DefaultStock: 5})
	RegisterEstablishment(Card{ID: "publisher", Name: "Издательство", Icon: IconMajor, Color: ColorPurple, Numbers: []int{7}, Price: 5, EffectType: EffectPerCupBread, EffectValue: 1, DefaultStock: 5})
	RegisterEstablishment(Card{ID: "tax_office", Name: "Налоговая служба", Icon: IconMajor, Color: ColorPurple, Numbers: []int{8, 9}, Price: 4, EffectType: EffectTax, EffectValue: 0, DefaultStock: 5})

	// Harbor establishments.
	RegisterEstablishment(Card{ID: "flower_orchard", Name: "Цветочный сад", Icon: IconFlower, Color: ColorBlue, Numbers: []int{4}, Price: 2, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "mackerel_boat", Name: "Скумбриевая лодка", Icon: IconBoat, Color: ColorBlue, Numbers: []int{8}, Price: 2, EffectType: EffectHarborBank, EffectValue: 3, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "tuna_boat", Name: "Лодка для ловли тунца", Icon: IconBoat, Color: ColorBlue, Numbers: []int{12, 13, 14}, Price: 5, EffectType: EffectHarborBank, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "flower_shop", Name: "Цветочный магазин", Icon: IconFlower, Color: ColorGreen, Numbers: []int{6}, Price: 1, EffectType: EffectPerFlower, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "food_warehouse", Name: "Продовольственный склад", Icon: IconWarehouse, Color: ColorGreen, Numbers: []int{12, 13}, Price: 2, EffectType: EffectPerRed, EffectValue: 2, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "sushi_bar", Name: "Суши-бар", Icon: IconSushi, Color: ColorRed, Numbers: []int{1}, Price: 4, EffectType: EffectFromActive, EffectValue: 3, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "pizza_joint", Name: "Пиццерия", Icon: IconPizza, Color: ColorRed, Numbers: []int{7}, Price: 1, EffectType: EffectFromActive, EffectValue: 1, DefaultStock: 6})
	RegisterEstablishment(Card{ID: "hamburger_stand", Name: "Гамбургерная", Icon: IconBurger, Color: ColorRed, Numbers: []int{8}, Price: 1, EffectType: EffectFromActive, EffectValue: 1, DefaultStock: 6})

	// ── Landmarks ──

	// Base game landmarks
	RegisterLandmark(Card{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark})
	RegisterLandmark(Card{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark})
	RegisterLandmark(Card{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark})
	RegisterLandmark(Card{ID: "radio_tower", Name: string(LandmarkRadioTower), Price: 22, Type: TypeLandmark})

	// Harbor expansion landmark
	RegisterLandmark(Card{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark})
	RegisterLandmark(Card{ID: "airport", Name: string(LandmarkAirport), Price: 30, Type: TypeLandmark})
	RegisterLandmark(Card{ID: "city_hall", Name: string(LandmarkCityHall), Price: 0, Type: TypeLandmark})
}

func DefaultEstablishments() []Card {
	return []Card{
		{ID: "wheat_field", Name: "Пшеничное поле", Icon: IconWheat, Color: ColorBlue, Numbers: []int{1}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6},
		{ID: "ranch", Name: "Ранчо", Icon: IconRanch, Color: ColorBlue, Numbers: []int{2}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6},
		{ID: "bakery", Name: "Пекарня", Icon: IconBakery, Color: ColorGreen, Numbers: []int{2, 3}, Price: 1, EffectType: EffectFromBank, EffectValue: 1, MallEligible: true, DefaultStock: 6},
		{ID: "convenience_store", Name: "Магазин", Icon: IconShop, Color: ColorGreen, Numbers: []int{4}, Price: 2, EffectType: EffectFromBank, EffectValue: 3, DefaultStock: 6},
		{ID: "cafe", Name: "Кафе", Icon: IconCafe, Color: ColorRed, Numbers: []int{3}, Price: 2, EffectType: EffectFromActive, EffectValue: 1, MallEligible: true, DefaultStock: 6},
		{ID: "forest", Name: "Лес", Icon: IconForest, Color: ColorBlue, Numbers: []int{5}, Price: 3, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6},
		{ID: "cheese_factory", Name: "Сыроварня", Icon: IconFactory, Color: ColorGreen, Numbers: []int{7}, Price: 5, EffectType: EffectPerRanch, EffectValue: 3, DefaultStock: 6},
		{ID: "furniture_factory", Name: "Мебельная фабрика", Icon: IconFactory, Color: ColorGreen, Numbers: []int{8}, Price: 3, EffectType: EffectPerGear, EffectValue: 3, DefaultStock: 6},
		{ID: "fruit_veg_market", Name: "Фруктовый рынок", Icon: IconFruit, Color: ColorGreen, Numbers: []int{11, 12}, Price: 2, EffectType: EffectPerWheatIcon, EffectValue: 2, DefaultStock: 6},
		{ID: "mine", Name: "Шахта", Icon: IconMine, Color: ColorBlue, Numbers: []int{9}, Price: 6, EffectType: EffectFromBank, EffectValue: 5, DefaultStock: 6},
		{ID: "apple_orchard", Name: "Яблоневый сад", Icon: IconApple, Color: ColorBlue, Numbers: []int{10}, Price: 3, EffectType: EffectFromBank, EffectValue: 3, DefaultStock: 6},
		{ID: "family_restaurant", Name: "Семейный ресторан", Icon: IconRest, Color: ColorRed, Numbers: []int{9, 10}, Price: 3, EffectType: EffectFromActive, EffectValue: 2, MallEligible: true, DefaultStock: 6},
		{ID: "stadium", Name: "Стадион", Icon: IconMajor, Color: ColorPurple, Numbers: []int{6}, Price: 6, EffectType: EffectPerPlayer, EffectValue: 2, DefaultStock: 5},
		{ID: "tv_station", Name: "Телестанция", Icon: IconMajor, Color: ColorPurple, Numbers: []int{6}, Price: 7, EffectType: EffectStealOne, EffectValue: 5, DefaultStock: 5},
		{ID: "business_center", Name: "Деловой центр", Icon: IconMajor, Color: ColorPurple, Numbers: []int{6}, Price: 8, EffectType: EffectSwapCard, EffectValue: 0, DefaultStock: 5},
		{ID: "publisher", Name: "Издательство", Icon: IconMajor, Color: ColorPurple, Numbers: []int{7}, Price: 5, EffectType: EffectPerCupBread, EffectValue: 1, DefaultStock: 5},
		{ID: "tax_office", Name: "Налоговая служба", Icon: IconMajor, Color: ColorPurple, Numbers: []int{8, 9}, Price: 4, EffectType: EffectTax, DefaultStock: 5},
		{ID: "flower_orchard", Name: "Цветочный сад", Icon: IconFlower, Color: ColorBlue, Numbers: []int{4}, Price: 2, EffectType: EffectFromBank, EffectValue: 1, DefaultStock: 6},
		{ID: "mackerel_boat", Name: "Скумбриевая лодка", Icon: IconBoat, Color: ColorBlue, Numbers: []int{8}, Price: 2, EffectType: EffectHarborBank, EffectValue: 3, DefaultStock: 6},
		{ID: "tuna_boat", Name: "Лодка для ловли тунца", Icon: IconBoat, Color: ColorBlue, Numbers: []int{12, 13, 14}, Price: 5, EffectType: EffectHarborBank, EffectValue: 1, DefaultStock: 6},
		{ID: "flower_shop", Name: "Цветочный магазин", Icon: IconFlower, Color: ColorGreen, Numbers: []int{6}, Price: 1, EffectType: EffectPerFlower, EffectValue: 1, DefaultStock: 6},
		{ID: "food_warehouse", Name: "Продовольственный склад", Icon: IconWarehouse, Color: ColorGreen, Numbers: []int{12, 13}, Price: 2, EffectType: EffectPerRed, EffectValue: 2, DefaultStock: 6},
		{ID: "sushi_bar", Name: "Суши-бар", Icon: IconSushi, Color: ColorRed, Numbers: []int{1}, Price: 4, EffectType: EffectFromActive, EffectValue: 3, DefaultStock: 6},
		{ID: "pizza_joint", Name: "Пиццерия", Icon: IconPizza, Color: ColorRed, Numbers: []int{7}, Price: 1, EffectType: EffectFromActive, EffectValue: 1, DefaultStock: 6},
		{ID: "hamburger_stand", Name: "Гамбургерная", Icon: IconBurger, Color: ColorRed, Numbers: []int{8}, Price: 1, EffectType: EffectFromActive, EffectValue: 1, DefaultStock: 6},
	}
}

func DefaultLandmarks() []Card {
	return []Card{
		{ID: "train_station", Name: string(LandmarkTrainStation), Price: 4, Type: TypeLandmark},
		{ID: "shopping_mall", Name: string(LandmarkShoppingMall), Price: 10, Type: TypeLandmark},
		{ID: "amusement_park", Name: string(LandmarkAmusementPark), Price: 16, Type: TypeLandmark},
		{ID: "radio_tower", Name: string(LandmarkRadioTower), Price: 22, Type: TypeLandmark},
		{ID: "harbor_lm", Name: string(LandmarkHarbor), Price: 2, Type: TypeLandmark},
		{ID: "airport", Name: string(LandmarkAirport), Price: 30, Type: TypeLandmark},
		{ID: "city_hall", Name: string(LandmarkCityHall), Price: 0, Type: TypeLandmark},
	}
}

type NewCardParams struct {
	Icon         CardIcon
	Color        CardColor
	Numbers      []int
	Price        uint8
	EffectType   ActivationEffect
	EffectValue  int8
	Type         CardType
	MallEligible bool
	DefaultStock uint8
}

func NewCard(id, name string, params NewCardParams) (Card, error) {
	if id == "" {
		return Card{}, errors.New("card ID cannot be empty")
	}
	if name == "" {
		return Card{}, errors.New("card name cannot be empty")
	}
	if params.Type == TypeEstablishment && len(params.Numbers) == 0 {
		return Card{}, errors.New("establishment must have at least one activation number")
	}

	return Card{
		ID:           id,
		Name:         name,
		Icon:         params.Icon,
		Color:        params.Color,
		Numbers:      params.Numbers,
		Price:        params.Price,
		EffectType:   params.EffectType,
		EffectValue:  params.EffectValue,
		Type:         params.Type,
		MallEligible: params.MallEligible,
		DefaultStock: params.DefaultStock,
	}, nil
}

func RegisterEstablishment(card Card) error {
	if card.ID == "" {
		return errors.New("establishment ID cannot be empty")
	}
	card.Type = TypeEstablishment
	if card.DefaultStock == 0 {
		card.DefaultStock = 6
	}
	registryMu.Lock()
	establishmentRegistry[card.ID] = card
	registryMu.Unlock()
	return nil
}

func RegisterLandmark(card Card) error {
	if card.ID == "" {
		return errors.New("landmark ID cannot be empty")
	}
	card.Type = TypeLandmark
	registryMu.Lock()
	landmarkRegistry[card.ID] = card
	registryMu.Unlock()
	return nil
}

func RemoveEstablishment(id string) error {
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := establishmentRegistry[id]; !exists {
		return errors.New("establishment not found: " + id)
	}
	delete(establishmentRegistry, id)
	return nil
}

func RemoveLandmark(id string) error {
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := landmarkRegistry[id]; !exists {
		return errors.New("landmark not found: " + id)
	}
	delete(landmarkRegistry, id)
	return nil
}

func GetEstablishment(id string) (Card, bool) {
	registryMu.RLock()
	c, ok := establishmentRegistry[id]
	registryMu.RUnlock()
	return c, ok
}

func GetLandmark(id string) (Card, bool) {
	registryMu.RLock()
	c, ok := landmarkRegistry[id]
	registryMu.RUnlock()
	return c, ok
}

func AllEstablishments() []Card {
	registryMu.RLock()
	result := make([]Card, 0, len(establishmentRegistry))
	for _, c := range establishmentRegistry {
		result = append(result, c)
	}
	registryMu.RUnlock()
	return result
}

func AllLandmarks() []Card {
	registryMu.RLock()
	result := make([]Card, 0, len(landmarkRegistry))
	for _, c := range landmarkRegistry {
		result = append(result, c)
	}
	registryMu.RUnlock()
	return result
}

func RemoveAllCards() {
	registryMu.Lock()
	clear(establishmentRegistry)
	clear(landmarkRegistry)
	registryMu.Unlock()
}
