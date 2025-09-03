package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	firstPrint := false

	for i := 0; i <= 98; i++ {
		for y := 1; y <= 99; y++ {
			if i != y && i < y {
				if firstPrint {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}

				dec := i / 10
				up := i % 10
				dec2 := y / 10
				up2 := y % 10
				z01.PrintRune(rune('0' + dec))
				z01.PrintRune(rune('0' + up))
				z01.PrintRune(rune(' '))
				z01.PrintRune(rune('0' + dec2))
				z01.PrintRune(rune('0' + up2))

				firstPrint = true
			}
		}
	}
	z01.PrintRune('\n')
}
