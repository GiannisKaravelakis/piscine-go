package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	count := 0

	for i := 1; i <= 4; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("%v", deck[i*count+j-1])
		}
		count++
	}
}
