package deck

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/eboyden42/go-dutch/pkgs/card"
)

func NewDeck() *Deck {
	deck := Deck([]*card.Card{})
	for r := range card.GetRanks() {
		for s := range card.GetSuits() {
			if c, err := card.New(s, r); err == nil {
				deck = append(deck, c)
			}
		}
	}
	return &deck
}

func NewDeckWithJokers() *Deck {
	deck := *NewDeck()
	for range 2 {
		deck = append(deck, card.NewJoker())
	}
	return &deck
}

func (d *Deck) String() string {
	var b strings.Builder
	for i, c := range *d {
		fmt.Fprintf(&b, "%d: %v\n", i+1, c)
	}
	return b.String()
}

func (d *Deck) Head(n int) string {
	var b strings.Builder
	for i, c := range *d {
		if i == n {
			break
		}
		fmt.Fprintf(&b, "%d: %v\n", i+1, c)
	}
	return b.String()
}

func (d *Deck) Shuffle() {
	deck := *d
	rand.Shuffle(len(*d), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
}
