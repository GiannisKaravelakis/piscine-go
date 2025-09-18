package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	count := 1

	for i := 1; i <= 4; i++ {
		fmt.Printf("Player %v: ", i+1)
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
