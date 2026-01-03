package data

import (
	"poker/m/v2/internal/model"
)

type Tracker struct {
	HoleCards map[string][]int
	FlopCards map[string][]int
}

func NewTracker() *Tracker {
	return &Tracker{
		HoleCards: make(map[string][]int),
		FlopCards: make(map[string][]int),
	}
}

func (cm *Tracker) TrackWinLossDraw(winners []*model.Player, losers []*model.Player, table []model.Card) {
	for _, loser := range losers {
		key := loser.CardsToStringKey()
		if v, ok := cm.HoleCards[key]; ok {
			cm.HoleCards[key] = []int{v[0], v[1] + 1, v[2]} // win, loss, draw
		} else {
			cm.HoleCards[key] = []int{0, 1, 0} // win, loss, draw
		}

		key = model.CardsToStringKey(append(loser.Cards, table[:3]...))
		if v, ok := cm.FlopCards[key]; ok {
			cm.FlopCards[key] = []int{v[0], v[1] + 1, v[2]} // win, loss, draw
		} else {
			cm.FlopCards[key] = []int{0, 1, 0} // win, loss, draw
		}
	}

	for _, winner := range winners {
		if len(winners) > 1 {
			key := winner.CardsToStringKey()
			if v, ok := cm.HoleCards[key]; ok {
				cm.HoleCards[key] = []int{v[0], v[1], v[2] + 1} // win, loss, draw
			} else {
				cm.HoleCards[key] = []int{0, 0, 1} // win, loss, draw
			}

			key = model.CardsToStringKey(append(winner.Cards, table[:3]...))
			if v, ok := cm.FlopCards[key]; ok {
				cm.FlopCards[key] = []int{v[0], v[1], v[2] + 1} // win, loss, draw
			} else {
				cm.FlopCards[key] = []int{0, 0, 1} // win, loss, draw
			}
		} else {
			if v, ok := cm.HoleCards[winner.CardsToStringKey()]; ok {
				cm.HoleCards[winner.CardsToStringKey()] = []int{v[0] + 1, v[1], v[2]} // win, loss, draw
			} else {
				cm.HoleCards[winner.CardsToStringKey()] = []int{1, 0, 0} // win, loss, draw
			}

			key := model.CardsToStringKey(append(winner.Cards, table[:3]...))
			if v, ok := cm.FlopCards[key]; ok {
				cm.FlopCards[key] = []int{v[0] + 1, v[1], v[2]} // win, loss, draw
			} else {
				cm.FlopCards[key] = []int{1, 0, 0} // win, loss, draw
			}
		}
	}
}
