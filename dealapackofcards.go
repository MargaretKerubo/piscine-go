package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := 12 / players

	for p := 1; p <= 4; p++ {
		fmt.Printf("Player %d: ", p)
		for i := 0; i < cardsPerPlayer; i++ {
			fmt.Printf("%d", deck[(p-1)*cardsPerPlayer+i])
			if i != cardsPerPlayer-1 {
				fmt.Printf(", ")
			}
			fmt.Printf("\n")
		}
	}
}
