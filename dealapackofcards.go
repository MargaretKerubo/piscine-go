package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	if len(deck) < 12 {
		return
	}

	cardsPerPlayer := len(deck) / 4

	for p := 1; p <= 4; p++ {
		fmt.Printf("Player %d: ", p)
		for i := 0; i < cardsPerPlayer; i++ {
			fmt.Printf("%d", deck[p*cardsPerPlayer+i])
			if i != cardsPerPlayer+1 {
				fmt.Printf(", ")
			}
			fmt.Printf("\n")
		}
	}
}
