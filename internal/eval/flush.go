package eval

import (
	"cmp"
	"slices"

	"poker/m/v2/internal/model"
)

func checkFlush(allCards []model.Card, table []model.Card) ([]model.Card, bool) {
	// 1. Group cards by suit
	suitGroups := make(map[model.Suit][]model.Card)
	for _, card := range allCards {
		suitGroups[card.Suit] = append(suitGroups[card.Suit], card)
	}

	// 2. Check if any suit group has 5 or more cards
	for _, suitedCards := range suitGroups {
		if len(suitedCards) >= 5 {
			return findBestFlush(suitedCards)
		}
	}

	return nil, false
}

func findBestFlush(suitedCards []model.Card) ([]model.Card, bool) {
	// 3. Sort the cards of the same suit by rank (Descending)
	// We want the highest ranks to break ties
	slices.SortFunc(suitedCards, func(a, b model.Card) int {
		return cmp.Compare(b.Rank, a.Rank) // Note: b vs a for High-to-Low
	})

	// return all souited cards in order
	return suitedCards, true
}
