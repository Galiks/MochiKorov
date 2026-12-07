package cli

import (
	"bufio"
	"fmt"
	"mochi_korov/internal/game"
	"strconv"
	"strings"
)

func HumanTurn(g *game.Game, reader *bufio.Reader) {
	p := g.Current()

	count := 1
	if p.CanRollTwoDice() {
		fmt.Print("  Бросить 1 или 2 кубика? (1/2): ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "2" {
			count = 2
		}
	}

	fmt.Println("  Нажмите Enter, чтобы бросить кубики...")
	reader.ReadString('\n')

	result, err := g.RollWith(count)
	if err != nil {
		fmt.Println("  Ошибка:", err)
		return
	}
	fmt.Printf("  Выпало: %s\n", FormatDice(result))

	if p.CanReroll() && !p.Rerolled {
		fmt.Print("  Перебросить? (д/Н): ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "д" || line == "Д" || line == "y" || line == "Y" {
			result, err = g.Reroll()
			if err == nil {
				fmt.Printf("  Переброс: %s\n", FormatDice(result))
			}
		}
	}

	actLog := g.ActivateCards()
	for _, l := range actLog {
		fmt.Println("  " + l)
	}
	fmt.Printf("  Денег после дохода: %d\n", p.Money)

	if g.ExtraTurn {
		fmt.Println("  *** Дополнительный ход! ***")
	}

	for {
		fmt.Println()
		fmt.Println("  Что купить?")
		fmt.Println("  0 — ничего, пропустить")

		market := g.AvailableMarket()
		for i, item := range market {
			fmt.Printf("  %d — карта: %s (%d монет) [шт: %d]\n", i+1, item.Card.Name, item.Card.Price, item.Count)
		}

		landmarks := g.AvailableLandmarks()
		for i, lm := range landmarks {
			fmt.Printf("  %d — достопримечательность: %s (%d монет)\n", len(market)+i+1, lm.Name, lm.Price)
		}

		total := len(market) + len(landmarks)
		fmt.Printf("  Ваш выбор (0-%d): ", total)
		choice := readInt(reader)

		if choice <= 0 {
			if choice == 0 {
				fmt.Println("  Ход пропущен")
			} else {
				fmt.Println("  Неверный ввод. Ход пропущен.")
			}
			g.EndTurn()
			break
		}

		if choice >= 1 && choice <= len(market) {
			for mi := range g.Market {
				if g.Market[mi].Card.ID == market[choice-1].Card.ID && g.Market[mi].Count > 0 {
					err := g.BuyCardFromMarket(mi)
					if err != nil {
						fmt.Println("  Ошибка:", err)
					} else {
						fmt.Printf("  Куплено: %s\n", market[choice-1].Card.Name)
						g.EndTurn()
						return
					}
					break
				}
			}
			continue
		}

		lmIdx := choice - len(market) - 1
		if lmIdx >= 0 && lmIdx < len(landmarks) {
			err := g.BuyLandmark(landmarks[lmIdx].ID)
			if err != nil {
				fmt.Println("  Ошибка:", err)
				continue
			}
			fmt.Printf("  Куплено: %s\n", landmarks[lmIdx].Name)
			g.EndTurn()
			return
		}

		fmt.Println("  Неверный ввод")
	}
}

func PrintStatus(g *game.Game) {
	fmt.Println()
	fmt.Println("── СТАТУС ИГРОКОВ ──")
	for _, p := range g.Players {
		count := p.CountLandmarks()
		fmt.Printf("  %s: %d монет, карт: %d, достопримечательностей: %d/%d\n",
			p.Name, p.Money, len(p.Cards), count, game.WinTarget())
	}
	fmt.Println()
}

func FormatDice(result game.DiceResult) string {
	s := ""
	for i, n := range result.Numbers {
		if i > 0 {
			s += ", "
		}
		s += fmt.Sprintf("%d", n)
	}
	return s + fmt.Sprintf(" (сумма: %d)", result.Sum)
}

func readInt(reader *bufio.Reader) int {
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	n, err := strconv.Atoi(line)
	if err != nil {
		return -1
	}
	return n
}
