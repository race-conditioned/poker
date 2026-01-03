package eval

import (
	"cmp"
	"slices"

	"poker/m/v2/internal/model"
)

var (
	highCardCount      = 0
	onePairCount       = 0
	twoPairCount       = 0
	threeOfAKindCount  = 0
	straightCount      = 0
	flushCount         = 0
	fullHouseCount     = 0
	fourOfAKindCount   = 0
	straightFlushCount = 0
)

func CalculateBestHands(players []*model.Player, table []model.Card) {
	for i, player := range players {
		allCards := append([]model.Card{}, player.Cards...)
		allCards = append(allCards, table...)

		slices.SortFunc(allCards, func(a, b model.Card) int {
			return cmp.Compare(b.Rank, a.Rank)
		})
		straightFlushCards, straightFlush, straight, flush := checkStraightFlush(allCards)
		if straightFlush {
			printStatus(i, "Straight Flush", player.Cards, straightFlushCards, table)
			straightFlushCount++
			player.BestHand = straightFlushCards
			player.BestHandType = model.StraightFlush
			// if straightFlushCount == 1000 {
			// 	total := float64(straightFlushCount + fourOfAKindCount + fullHouseCount + flushCount + straightCount + threeOfAKindCount + twoPairCount + onePairCount + highCardCount)
			//
			// 	fmt.Println("Reached 100 Straight Flushes!")
			// 	fmt.Println("Straight Flush count:", straightFlushCount, float64(straightFlushCount*100)/total, "%")
			// 	fmt.Println("Four of a Kind count:", fourOfAKindCount, float64(fourOfAKindCount*100)/total, "%")
			// 	fmt.Println("Full House count:", fullHouseCount, float64(fullHouseCount*100)/total, "%")
			// 	fmt.Println("Flush count:", flushCount, float64(flushCount*100)/total, "%")
			// 	fmt.Println("Straight count:", straightCount, float64(straightCount*100)/total, "%")
			// 	fmt.Println("Three of a Kind count:", threeOfAKindCount, float64(threeOfAKindCount*100)/total, "%")
			// 	fmt.Println("Two Pair count:", twoPairCount, float64(twoPairCount*100)/total, "%")
			// 	fmt.Println("One Pair count:", onePairCount, float64(onePairCount*100)/total, "%")
			// 	fmt.Println("High Card count:", highCardCount, float64(highCardCount*100)/total, "%")
			// 	panic("end")
			// }
			continue
		}

		counter := make(map[model.Rank][]model.Card)
		for _, card := range allCards {
			counter[card.Rank] = append(counter[card.Rank], card)
		}

		cards, handType := checkPairings(counter)
		if handType == model.FourOfAKind {
			printStatus(i, "Four of a Kind", player.Cards, cards, table)
			fourOfAKindCount++
			player.BestHand = cards
			player.BestHandType = model.FourOfAKind

			continue
		}

		if handType == model.FullHouse {
			printStatus(i, "Full House", player.Cards, cards, table)
			fullHouseCount++
			player.BestHand = cards
			player.BestHandType = model.FullHouse
			continue
		}

		if flush {
			printStatus(i, "Flush", player.Cards, straightFlushCards, table)
			flushCount++
			player.BestHand = straightFlushCards
			player.BestHandType = model.Flush
			continue
		}

		if straight {
			printStatus(i, "Straight", player.Cards, straightFlushCards, table)
			straightCount++
			player.BestHand = straightFlushCards
			player.BestHandType = model.Straight
			continue
		}

		if handType == model.ThreeOfAKind {
			printStatus(i, "Three of a Kind", player.Cards, cards, table)
			threeOfAKindCount++
			player.BestHand = cards
			player.BestHandType = model.ThreeOfAKind
			continue
		}

		if handType == model.TwoPair {
			printStatus(i, "Two Pair", player.Cards, cards, table)
			twoPairCount++
			player.BestHand = cards
			player.BestHandType = model.TwoPair
			continue
		}

		if handType == model.OnePair {
			printStatus(i, "One Pair", player.Cards, cards, table)
			onePairCount++
			player.BestHand = cards
			player.BestHandType = model.OnePair
			continue
		}

		highCardCount++
		printStatus(i, "High Card", player.Cards, allCards[:len(allCards)-2], table)
		player.BestHand = allCards[:len(allCards)-2]
		player.BestHandType = model.HighCard
	}
}

func printStatus(index int, winType string, playerCards, cards, table []model.Card) {
	// fmt.Println("player", index+1, "has", winType, playerCards, table, cards)
}

func DetermineWinners(players []*model.Player) ([]*model.Player, []*model.Player) {
	if len(players) == 0 {
		return []*model.Player{}, []*model.Player{}
	}

	// 1. Find the best hand type present
	bestType := model.HighCard
	for _, p := range players {
		if int(p.BestHandType) < bestType {
			bestType = int(p.BestHandType)
		}
	}

	// 2. Collect all players with that best type
	var candidates []*model.Player
	var losers []*model.Player
	for _, p := range players {
		if int(p.BestHandType) == bestType {
			candidates = append(candidates, p)
		} else {
			losers = append(losers, p)
		}
	}

	// If only one remains → winner
	if len(candidates) == 1 {
		return candidates, losers
	}

	// 3. Tie-breaker: compare kickers lexicographically (highest first)
	// We assume BestHand is already sorted descending by rank for each player!
	for pos := 0; pos < 5; pos++ { // 5 kickers max
		var maxRank model.Rank = 0
		for _, p := range candidates {
			if pos < len(p.BestHand) && p.BestHand[pos].Rank > maxRank {
				maxRank = p.BestHand[pos].Rank
			}
		}

		// Keep only players who have the maximum rank at this position
		var nextCandidates []*model.Player
		for _, p := range candidates {
			if pos < len(p.BestHand) && p.BestHand[pos].Rank == maxRank {
				nextCandidates = append(nextCandidates, p)
			} else {
				losers = append(losers, p)
			}
		}

		candidates = nextCandidates

		// Early exit if we have a single winner
		if len(candidates) == 1 {
			return candidates, losers
		}

		// If nobody has a kicker at this position anymore → still tied
		if len(candidates) == 0 {
			break
		}
	}

	// If we reach here → true tie (split pot)
	// For simplicity we just return the first one
	// (In real games you'd return all tied players or handle split pot)
	return candidates, losers
}
