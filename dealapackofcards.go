package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	// count := 0
	for _, card := range deck {
		for i := 0; i < 4; i++ {
			//		for j := 0; j < count; j++ {
			fmt.Printf("%v", card)
		}
		//	}
	}
}
