package model

import (
	"cmp"
	"slices"
)

// HandType helps identify the strength cleanly
type HandType int

const (
	StraightFlush = iota
	FourOfAKind
	FullHouse
	Flush
	Straight
	ThreeOfAKind
	TwoPair
	OnePair
	HighCard
)

var IntToHandType = map[int]string{
	0: "StraightFlush",
	1: "FourOfAKind",
	2: "FullHouse",
	3: "Flush",
	4: "Straight",
	5: "ThreeOfAKind",
	6: "TwoPair",
	7: "OnePair",
	8: "HighCard",
}

type Player struct {
	ID           int
	Cards        []Card
	BestHand     []Card
	BestHandType HandType
}

func (p *Player) CardsToStringKey() string {
	slices.SortFunc(p.Cards, func(a, b Card) int {
		return cmp.Compare(a.Rank, b.Rank)
	})

	onOrOff := ""
	if p.Cards[0].Rank != p.Cards[1].Rank {
		if p.Cards[0].Suit == p.Cards[1].Suit {
			onOrOff = "on"
		} else {
			onOrOff = "off"
		}
	}
	return rankToString(p.Cards[0].Rank) + "," + rankToString(p.Cards[1].Rank) + onOrOff
}
