package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	count := 0

	for i := 0; i <= 3; i++ {
		fmt.Printf("Player %v:", i+1)
		for j := 1; j <= 3; j++ {
			fmt.Printf("%v", deck[i*count+j-1])
			if j != 3 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
		count++
	}
}
