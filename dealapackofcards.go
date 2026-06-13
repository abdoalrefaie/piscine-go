package piscine

import "fmt"

// DealAPackOfCards splits a deck of 12 cards into 4 hands of 3 cards each
// and prints each player's hand.
func DealAPackOfCards(deck []int) {
	count := 0
	for i := 0; i < 4; i++ {
		fmt.Printf("Player %d: ", i+1)
		for z := 0; z < 3; z++ {
			fmt.Printf("%d", deck[z+count])
			if z == 2 {
				count = count + 3
			} else {
				fmt.Printf(", ")
			}
		}
		fmt.Printf("\n")
	}
}
