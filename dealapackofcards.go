package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	count := 0
	for _, card := range deck {
		count = len(deck) / 4
		for i := 0; i < 4; i++ {
			for j := 0; j < count; j++ {
				if card >= 10 {
					z01.PrintRune(rune(card/10) + '0')
					z01.PrintRune(rune(card%10) + '0')
				} else {
					z01.PrintRune(rune(card) + '0')
				}
			}
		}
	}
}
