package main

import (
	"fmt"

	"github.com/eboyden42/go-dutch/pkgs/deck"
)

func main() {
	deck := deck.NewDeckWithJokers()
	fmt.Println(deck.Head(10))
	deck.Shuffle()
	fmt.Println(deck.Head(10))
}
