package eval

import (
	"poker/m/v2/internal/model"
)

func checkStraight(allCards []model.Card) ([]model.Card, bool) {
	// allCards is already sorted DESCENDING from the caller
	if len(allCards) < 5 {
		return nil, false
	}

	uniqueCards := []model.Card{allCards[0]}
	for i := 1; i < len(allCards); i++ {
		if allCards[i].Rank != allCards[i-1].Rank {
			uniqueCards = append(uniqueCards, allCards[i])
		}
	}

	return findStraight(uniqueCards)
}

func findStraight(cards []model.Card) ([]model.Card, bool) {
	if len(cards) < 5 {
		return nil, false
	}

	// 1. Standard straight check (sliding window)
	// Since the list is DESCENDING, the first window (starting at 0)
	// is automatically the HIGHEST straight.
	for i := 0; i <= len(cards)-5; i++ {
		// High card - Low card == 4 (e.g., 10 - 6 = 4)
		if cards[i].Rank-cards[i+4].Rank == 4 {
			return cards[i : i+5], true
		}
	}

	// 2. Check for "Wheel" (A, 5, 4, 3, 2)
	// In descending order, the Ace is at the FRONT (index 0)
	if cards[0].Rank == 14 {
		wheel := checkWheel(cards)
		if wheel != nil {
			return wheel, true
		}
	}

	return nil, false
}

func checkWheel(cards []model.Card) []model.Card {
	found := make(map[int]model.Card)

	for _, c := range cards {
		r := int(c.Rank)
		if r >= 2 && r <= 5 {
			if _, exists := found[r]; !exists {
				found[r] = c
			}
		}
	}

	if len(found) == 4 {
		// Return in descending order: 5, 4, 3, 2, A
		// (Or 14, 5, 4, 3, 2 depending on your preference, but 5-high is standard)
		return []model.Card{found[5], found[4], found[3], found[2], cards[0]}
	}
	return nil
}
