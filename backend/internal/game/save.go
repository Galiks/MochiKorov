package game

import (
	"encoding/json"
	"fmt"
	"os"
)

type SaveData struct {
	Version           int          `json:"version"`
	Players           []SavePlayer `json:"players"`
	CurrentPlayer     int          `json:"current_player"`
	Market            []SaveMarket `json:"market"`
	Turn              int          `json:"turn"`
	Phase             uint8        `json:"phase"`
	DiceNumbers       []int        `json:"dice_numbers,omitempty"`
	DiceSum           int          `json:"dice_sum,omitempty"`
	DiceCount         int          `json:"dice_count,omitempty"`
	ExtraTurn         bool         `json:"extra_turn"`
	HarborBoosted     bool         `json:"harbor_boosted"`
	BuiltThisTurn     bool         `json:"built_this_turn"`
	CityHallEligible  bool         `json:"city_hall_eligible"`
	CityHallUsed      bool         `json:"city_hall_used"`
	WinnerID          *int         `json:"winner_id,omitempty"`
	SwapPending       bool         `json:"swap_pending"`
	HarborUsed        bool         `json:"harbor_used"`
	MovePending       bool         `json:"move_pending,omitempty"`
	DemolishPending   bool         `json:"demolish_pending,omitempty"`
	DemolishRemaining int          `json:"demolish_remaining,omitempty"`
	RenovatePending   bool         `json:"renovate_pending,omitempty"`
	ExhibitPending    bool         `json:"exhibit_pending,omitempty"`
	RenovatedType     string       `json:"renovated_type,omitempty"`
	DisabledCards     []string     `json:"disabled_cards,omitempty"`
}

const SaveVersion = 1

type SavePlayer struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Money            int    `json:"money"`
	Cards            []Card `json:"cards"`
	Landmarks        []Card `json:"landmarks"`
	IsHuman          bool   `json:"is_human"`
	Rerolled         bool   `json:"rerolled"`
	InvestedCoins    int    `json:"invested_coins,omitempty"`
	InvestedThisTurn bool   `json:"invested_this_turn,omitempty"`
}

type SaveMarket struct {
	Card  Card `json:"card"`
	Count int  `json:"count"`
}

func (g *Game) ToSaveData() *SaveData {
	sd := &SaveData{
		Version:           SaveVersion,
		CurrentPlayer:     g.CurrentPlayer,
		Turn:              g.Turn,
		Phase:             uint8(g.Phase),
		DiceNumbers:       g.DiceResult.Numbers,
		DiceSum:           g.DiceResult.Sum,
		DiceCount:         g.DiceCount,
		ExtraTurn:         g.ExtraTurn,
		HarborBoosted:     g.HarborBoosted,
		BuiltThisTurn:     g.builtThisTurn,
		CityHallEligible:  g.cityHallEligible,
		CityHallUsed:      g.cityHallUsed,
		SwapPending:       g.SwapPending,
		HarborUsed:        g.HarborUsed,
		MovePending:       g.MovePending,
		DemolishPending:   g.DemolishPending,
		DemolishRemaining: g.DemolishRemaining,
		RenovatePending:   g.RenovatePending,
		ExhibitPending:    g.ExhibitPending,
		RenovatedType:     g.RenovatedType,
		DisabledCards:     g.DisabledCards,
	}
	if g.winner != nil {
		winnerID := g.winner.ID
		sd.WinnerID = &winnerID
	}
	for _, p := range g.Players {
		sd.Players = append(sd.Players, SavePlayer{
			ID:               p.ID,
			Name:             p.Name,
			Money:            p.Money,
			Cards:            p.Cards,
			Landmarks:        p.Landmarks,
			IsHuman:          p.IsHuman,
			Rerolled:         p.Rerolled,
			InvestedCoins:    p.InvestedCoins,
			InvestedThisTurn: p.InvestedThisTurn,
		})
	}
	for _, m := range g.Market {
		if m.Count > 0 {
			sd.Market = append(sd.Market, SaveMarket{Card: m.Card, Count: m.Count})
		}
	}
	return sd
}

func GameFromSaveData(sd *SaveData) *Game {
	// Version 0 (legacy) and current SaveVersion share the same structure.
	// A legacy roll-phase save was written after the turn-start boundary in the
	// old format, so mark that boundary handled to prevent City Hall paying a
	// second time when the save is resumed.
	players := make([]*Player, len(sd.Players))
	for i, sp := range sd.Players {
		landmarks := sp.Landmarks
		if !hasLandmark(landmarks, LandmarkCityHall) {
			cityHall, ok := GetLandmark("city_hall")
			if ok {
				landmarks = append(append([]Card(nil), landmarks...), cityHall)
			}
		}
		players[i] = &Player{
			ID:               sp.ID,
			Name:             sp.Name,
			Money:            sp.Money,
			Cards:            sp.Cards,
			Landmarks:        landmarks,
			IsHuman:          sp.IsHuman,
			Rerolled:         sp.Rerolled,
			InvestedCoins:    sp.InvestedCoins,
			InvestedThisTurn: sp.InvestedThisTurn,
		}
		// Migration: every player receives the free City Hall landmark.
		if !players[i].HasCityHall() {
			if cityHall, ok := GetLandmark("city_hall"); ok {
				players[i].Landmarks = append(players[i].Landmarks, cityHall)
			}
		}
	}

	full := initMarket(sd.DisabledCards)
	for fi := range full {
		full[fi].Count = 0
		for _, sm := range sd.Market {
			if full[fi].Card.ID == sm.Card.ID {
				full[fi].Count = sm.Count
				break
			}
		}
	}

	phase := PhaseRoll
	if sd.Phase <= uint8(PhaseBuy) {
		phase = Phase(sd.Phase)
	}

	diceCount := sd.DiceCount
	if diceCount == 0 {
		diceCount = 1
	}
	cityHallEligible := sd.CityHallEligible
	cityHallUsed := sd.CityHallUsed
	if sd.Version < SaveVersion && phase == PhaseRoll {
		cityHallEligible = true
		cityHallUsed = true
	}

	g := &Game{
		Players:           players,
		CurrentPlayer:     sd.CurrentPlayer,
		Phase:             phase,
		Market:            full,
		Turn:              sd.Turn,
		DiceResult:        DiceResult{Numbers: sd.DiceNumbers, Sum: sd.DiceSum},
		DiceCount:         diceCount,
		ExtraTurn:         sd.ExtraTurn,
		HarborBoosted:     sd.HarborBoosted,
		SwapPending:       sd.SwapPending,
		HarborUsed:        sd.HarborUsed,
		MovePending:       sd.MovePending,
		DemolishPending:   sd.DemolishPending,
		DemolishRemaining: sd.DemolishRemaining,
		RenovatePending:   sd.RenovatePending,
		ExhibitPending:    sd.ExhibitPending,
		RenovatedType:     sd.RenovatedType,
		DisabledCards:     sd.DisabledCards,
		builtThisTurn:     sd.BuiltThisTurn,
		cityHallEligible:  cityHallEligible,
		cityHallUsed:      cityHallUsed,
	}
	if sd.WinnerID != nil && *sd.WinnerID >= 0 && *sd.WinnerID < len(players) {
		g.winner = players[*sd.WinnerID]
	}
	return g
}

func hasLandmark(landmarks []Card, name LandmarkName) bool {
	for _, landmark := range landmarks {
		if landmark.ID == "city_hall" || landmark.Name == string(name) {
			return true
		}
	}
	return false
}

func (g *Game) Save(path string) error {
	data, err := json.MarshalIndent(g.ToSaveData(), "", "  ")
	if err != nil {
		return fmt.Errorf("save marshal: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

func LoadGame(path string) (*Game, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load read: %w", err)
	}

	var sd SaveData
	if err := json.Unmarshal(data, &sd); err != nil {
		return nil, fmt.Errorf("load unmarshal: %w", err)
	}

	return GameFromSaveData(&sd), nil
}
