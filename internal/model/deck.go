package model

import (
	"math/rand"
)

type Deck []Card

func NewDeck() Deck {
	deck := make([]Card, 0, 52)
	for s := Clubs; s <= Spades; s++ {
		for r := Two; r <= Ace; r++ {
			deck = append(deck, Card{r, s})
		}
	}
	return deck
}

func (d *Deck) Shuffle() {
	for i := len(*d) - 1; i > 0; i-- {
		j := rand.Intn(i + 1) // random index from 0 to i
		(*d)[i], (*d)[j] = (*d)[j], (*d)[i]
	}
}
