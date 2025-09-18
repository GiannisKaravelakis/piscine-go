package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	count := 1

	for i := 0; i < 4; i++ {
		fmt.Printf("Player %v: ", i+1)
		for j := 0; j <= 2; j++ {
			if i == 0 && j == 0 {
				fmt.Printf("%v", deck[i*count+j])
			} else {
				fmt.Printf("%v", deck[i*count+j-1])
			}
			if j != 2 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
		count++
	}
}
