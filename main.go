package main

import (
	"cmp"
	"fmt"
	"slices"

	"poker/m/v2/internal/data"
	"poker/m/v2/internal/eval"
	"poker/m/v2/internal/model"
)

const (
	saveFile = "poker_tracker.json"
)

type HoleCardStat struct {
	key         string
	winLossDraw []int // win, loss, draw
	winPercent  float64
}

func main() {
	tracker, err := data.LoadTracker(saveFile)
	if err != nil {
		fmt.Printf("Error loading tracker: %v\nStarting fresh...\n", err)
		tracker = data.NewTracker()
	} else {
		fmt.Println("Loaded existing tracker from disk")
	}

	// Optional: show current stats before continuing
	fmt.Printf("Current unique hole cards: %d\n", len(tracker.HoleCards))
	fmt.Printf("Current unique flop combos: %d\n", len(tracker.FlopCards))

	for batch := 0; batch < 10000000; batch++ {
		for i := 0; i < 100000; i++ {
			if i%100000 == 0 {
				fmt.Println("Iterations:", i)
			}
			GameLoop(tracker)
		}
		// Final save
		if err := data.SaveTracker(tracker, saveFile); err != nil {
			fmt.Printf("Final save failed: %v\n", err)
		} else {
			fmt.Println("Simulation complete. Final progress saved.")
		}

		var holeCards []HoleCardStat
		for k, v := range tracker.FlopCards {
			holeCards = append(holeCards, HoleCardStat{
				key:         k,
				winLossDraw: v,
				winPercent:  float64(v[0]) / float64(v[0]+v[1]+v[2]) * 100,
			})
		}
		slices.SortFunc(holeCards, func(a, b HoleCardStat) int {
			return cmp.Compare(a.winPercent, b.winPercent)
		})

		for _, stat := range holeCards {
			fmt.Printf("Flop Cards: %s, Wins: %d, Losses: %d, Draws: %d WinPercent: %f\n", stat.key, stat.winLossDraw[0], stat.winLossDraw[1], stat.winLossDraw[2], stat.winPercent)
		}
		fmt.Println("Total Unique Flop Cards:", len(holeCards))
		var fullwinners []HoleCardStat
		for _, card := range holeCards {
			if card.winPercent == 100 {
				fullwinners = append(fullwinners, card)
			}
		}
		fmt.Println("Total Full Winner Hole Cards:", len(fullwinners))
	}
}

func GameLoop(tracker *data.Tracker) {
	p1 := model.Player{ID: 1}
	p2 := model.Player{ID: 2}
	p3 := model.Player{ID: 3}
	p4 := model.Player{ID: 4}
	p5 := model.Player{ID: 5}
	p6 := model.Player{ID: 6}
	players := []*model.Player{&p1, &p2, &p3, &p4, &p5, &p6}
	deck := model.NewDeck()
	deck.Shuffle()
	deck = dealHole(players, deck)

	var table []model.Card
	// flop
	deck = dealToTable(&table, deck)
	deck = dealToTable(&table, deck)
	deck = dealToTable(&table, deck)
	// turn
	deck = dealToTable(&table, deck)
	// river
	deck = dealToTable(&table, deck)
	eval.CalculateBestHands(players, table)
	winners, losers := eval.DetermineWinners(players)
	tracker.TrackWinLossDraw(winners, losers, table)
}

func dealHole(players []*model.Player, deck []model.Card) []model.Card {
	for _, player := range players {
		for range 2 {
			player.Cards = append(player.Cards, deck[0])
			deck = deck[1:]
		}
	}
	return deck
}

func dealToTable(table *[]model.Card, deck []model.Card) []model.Card {
	*table = append(*table, deck[0])
	return deck[1:]
}
