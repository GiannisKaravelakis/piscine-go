package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	for i := 0; i < 4; i++ {
		fmt.Printf("Player %v: ", i+1)
		for j := 0; j <= 2; j++ {

			fmt.Printf("%v", deck[i*3+j])

			if j != 2 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')

	}
}
