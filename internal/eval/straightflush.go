package eval

import (
	"poker/m/v2/internal/model"
)

func checkStraightFlush(allCards []model.Card) ([]model.Card, bool, bool, bool) {
	// check flush on all cards
	allSuitedCards, flush := checkFlush(allCards, nil)
	if flush {
		straightFlushCards, straight := checkStraight(allSuitedCards)
		if straight {
			return straightFlushCards, true, true, true
		}
		return allSuitedCards[:5], false, false, true
	}

	straightCards, straight := checkStraight(allCards)
	if straight {
		return straightCards, false, true, false
	}

	return allCards, false, false, false
}
