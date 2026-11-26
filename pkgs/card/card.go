package card

import "fmt"

func New(s Suit, r Rank) (*Card, error) {
	if r == Rank(Joker) {
		return nil, fmt.Errorf("cannot use card.New to create a Joker, use card.NewJoker instead")
	}
	if err := validateSuit(s); err != nil {
		return nil, err
	}
	if err := validateRank(r); err != nil {
		return nil, err
	}

	return &Card{s, r}, nil
}

func NewJoker() *Card {
	return &Card{Suit(None), Rank(Joker)}
}

func (c *Card) String() string {
	rank, err := c.r.String()
	if err != nil {
		panic(err)
	}

	if c.r == Rank(Joker) {
		return rank
	}

	suit, err := c.s.String()
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("%s of %s", rank, suit)
}

func (c *Card) Equals(o *Card) bool {
	return *c == *o
}
