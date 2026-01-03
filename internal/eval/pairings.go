package eval

import (
	"cmp"
	"slices"

	"poker/m/v2/internal/model"
)

func checkPairings(counter map[model.Rank][]model.Card) ([]model.Card, model.HandType) {
	var quads, trips, pairs, singles []model.Card

	// 1. Group cards by their frequency
	for _, cards := range counter {
		switch len(cards) {
		case 4:
			quads = append(quads, cards...)
		case 3:
			trips = append(trips, cards...)
		case 2:
			pairs = append(pairs, cards...)
		case 1:
			singles = append(singles, cards...)
		}
	}

	// 2. CRITICAL: Sort groups by rank descending so [0] is always the highest rank
	sortByRank := func(cards []model.Card) {
		slices.SortFunc(cards, func(a, b model.Card) int {
			return cmp.Compare(b.Rank, a.Rank)
		})
	}
	// We sort the cards themselves, but for groups, we care about the rank of the group
	// For simplicity in this helper, we'll sort the flat slices and pick from them.

	// 3. Evaluate from strongest to weakest

	// FOUR OF A KIND
	if len(quads) == 4 {
		remaining := append(trips, append(pairs, singles...)...)
		sortByRank(remaining)
		return append(quads, remaining[0]), model.FourOfAKind
	}

	// FULL HOUSE
	// Can be 3+3 (pick top 3 and top 2 of next) or 3+2
	if len(trips) >= 3 {
		sortByRank(trips)
		if len(trips) >= 6 { // Two sets of trips
			return append(trips[0:3], trips[3:5]...), model.FullHouse
		}
		if len(pairs) >= 2 { // One trip, one pair
			sortByRank(pairs)
			return append(trips[0:3], pairs[0:2]...), model.FullHouse
		}
	}

	// THREE OF A KIND
	if len(trips) == 3 {
		remaining := append(pairs, singles...)
		sortByRank(remaining)
		return append(trips, remaining[0:2]...), model.ThreeOfAKind
	}

	// TWO PAIR
	if len(pairs) >= 4 {
		sortByRank(pairs)
		remaining := append(trips, singles...) // Check if a higher card is in singles
		if len(pairs) > 4 {
			remaining = append(remaining, pairs[4:]...)
		}
		sortByRank(remaining)
		return append(pairs[0:4], remaining[0]), model.TwoPair
	}

	// PAIR
	if len(pairs) == 2 {
		remaining := append(singles, trips...) // trips shouldn't exist if we are here, but for safety
		sortByRank(remaining)
		return append(pairs, remaining[0:3]...), model.OnePair
	}

	// HIGH CARD
	all := append(singles, append(pairs, append(trips, quads...)...)...)
	sortByRank(all)
	return all[0:5], model.HighCard
}
