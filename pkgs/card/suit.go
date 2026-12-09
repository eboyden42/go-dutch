package card

import (
	"fmt"
	"iter"
	"maps"
)

var translateSuit map[Suit]string = map[Suit]string{
	Suit(Spades):   "Spades",
	Suit(Hearts):   "Hearts",
	Suit(Diamonds): "Diamonds",
	Suit(Clubs):    "Clubs",
}

func (s Suit) String() (string, error) {
	if val, ok := translateSuit[s]; ok {
		return val, nil
	}
	return "", fmt.Errorf("failed to translate suit %b to a string", byte(s))
}

func GetSuits() iter.Seq[Suit] {
	return maps.Keys(translateSuit)
}

func validateSuit(s Suit) error {
	if _, ok := translateSuit[s]; ok {
		return nil
	}
	return fmt.Errorf("suit value %b cannot be found", byte(s))
}
