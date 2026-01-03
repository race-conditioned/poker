package model

import (
	"cmp"
	"slices"
	"strconv"
)

type (
	Suit int
	Rank int
)

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

const (
	Two Rank = iota + 2
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

type Card struct {
	Rank Rank
	Suit Suit
}

func (c Card) String() string {
	suitStrings := []string{"♣", "♦", "♥", "♠"}
	return rankToString(c.Rank) + suitStrings[c.Suit]
}

func rankToString(r Rank) string {
	return []string{"x", "x", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"}[r]
}

func CardsToStringKey(cards []Card) string {
	suitCount := []int{0, 0, 0, 0}
	for _, c := range cards {
		suitCount[c.Suit]++
	}

	slices.Sort(suitCount)
	suitCountString := strconv.Itoa(suitCount[3]) + "," + strconv.Itoa(suitCount[2]) + "," + strconv.Itoa(suitCount[1]) + "," + strconv.Itoa(suitCount[1])

	slices.SortFunc(cards, func(a, b Card) int {
		return cmp.Compare(b.Rank, a.Rank)
	})

	rankString := ""

	for i, card := range cards {
		rankString += rankToString(card.Rank)
		if i != len(cards)-1 {
			rankString += "-"
		}
	}

	return rankString + "|" + suitCountString
}
