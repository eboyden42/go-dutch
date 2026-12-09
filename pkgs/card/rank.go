package card

import (
	"fmt"
	"iter"
	"maps"
)

var transateRank map[Rank]string = map[Rank]string{
	Rank(Ace):   "Ace",
	Rank(Two):   "2",
	Rank(Three): "3",
	Rank(Four):  "4",
	Rank(Five):  "5",
	Rank(Six):   "6",
	Rank(Seven): "7",
	Rank(Eight): "8",
	Rank(Nine):  "9",
	Rank(Ten):   "10",
	Rank(Jack):  "Jack",
	Rank(Queen): "Queen",
	Rank(King):  "King",
	Rank(Joker): "Joker",
}

func (r Rank) String() (string, error) {
	if val, ok := transateRank[r]; ok {
		return val, nil
	}
	return "", fmt.Errorf("failed to translate rank %b to string", byte(r))
}

func GetRanks() iter.Seq[Rank] {
	return maps.Keys(transateRank)
}

func validateRank(r Rank) error {
	if _, ok := transateRank[r]; ok {
		return nil
	}
	return fmt.Errorf("rank value %b cannot be found", byte(r))
}
