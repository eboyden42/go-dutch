package card

import (
	"fmt"
	"testing"

	ass "github.com/eboyden42/go-dutch/pkgs/assertions"
)

func TestNewCard(t *testing.T) {
	tt := []struct {
		name         string
		s            Suit
		r            Rank
		expectedCard *Card
		expectedErr  error
	}{
		{
			name:         "happy path card creation",
			s:            Suit(Hearts),
			r:            Rank(Nine),
			expectedCard: &Card{Suit(Hearts), Rank(Nine)},
		},
		{
			name:        "creating a joker fails",
			s:           Suit(None),
			r:           Rank(Joker),
			expectedErr: fmt.Errorf("cannot use card.New to create a Joker, use card.NewJoker instead"),
		},
		{
			name:        "invalid suit fails",
			s:           Suit(None + 1),
			r:           Rank(Ace),
			expectedErr: fmt.Errorf("suit value %b cannot be found", byte(None+1)),
		},
		{
			name:        "invalid rank fails",
			s:           Suit(Spades),
			r:           Rank(Joker + 1),
			expectedErr: fmt.Errorf("rank value %b cannot be found", byte(Joker+1)),
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			card, err := New(tc.s, tc.r)
			AssertCardEqual(t, tc.expectedCard, card)
			ass.AssertErrorEqual(t, tc.expectedErr, err)
		})
	}
}

func TestCardString(t *testing.T) {
	tt := []struct {
		name     string
		card     *Card
		expected string
	}{
		{
			name:     "regular card happy path",
			card:     &Card{Suit(Hearts), Rank(Queen)},
			expected: "Queen of Hearts",
		},
		{
			name:     "string joker happy path",
			card:     &Card{Suit(None), Rank(Joker)},
			expected: "Joker",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.card.String()
			ass.AssertStringEqual(t, tc.expected, actual)
		})
	}
}

func TestCardEquality(t *testing.T) {
	tt := []struct {
		name     string
		card1    *Card
		card2    *Card
		expected bool
	}{
		{
			name:     "regular card happy path",
			card1:    &Card{Suit(Hearts), Rank(Queen)},
			card2:    &Card{Suit(Hearts), Rank(Queen)},
			expected: true,
		},
		{
			name:     "regular card sad path",
			card1:    &Card{Suit(Hearts), Rank(Queen)},
			card2:    &Card{Suit(Spades), Rank(Queen)},
			expected: false,
		},
		{
			name:     "joker card sad path",
			card1:    &Card{Suit(Hearts), Rank(Queen)},
			card2:    &Card{Suit(None), Rank(Joker)},
			expected: false,
		},
		{
			name:     "joker card happy path",
			card1:    &Card{Suit(None), Rank(Joker)},
			card2:    &Card{Suit(None), Rank(Joker)},
			expected: true,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.card1.Equals(tc.card2)
			if actual != tc.expected {
				t.Errorf("boolean mismatch: expected '%t', got '%t'", tc.expected, actual)
			}
		})
	}
}
