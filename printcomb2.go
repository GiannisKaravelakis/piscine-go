package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	firstPrint := false

	for i := 0; i < 99; i++ {

		dec := i / 10
		up := i % 10

		for y := 0; y < 99; y++ {

			dec2 := y / 10
			up2 := y % 10

			if firstPrint {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			if i != y {
				z01.PrintRune(rune('0' + dec))
				z01.PrintRune(rune('0' + up))
				z01.PrintRune(rune(' '))
				z01.PrintRune(rune('0' + dec2))
				z01.PrintRune(rune('0' + up2))
			}
			firstPrint = true

		}
	}
	z01.PrintRune('\n')
}
