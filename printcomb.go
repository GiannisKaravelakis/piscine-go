package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	firstPrint := false

	for i := 0; i < 1000; i++ {

		hun := i / 100
		up := i % 100
		dec := up / 10
		up = up % 10

		if hun < dec && dec < up {
			if firstPrint {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			z01.PrintRune(rune('0' + hun))
			z01.PrintRune(rune('0' + dec))
			z01.PrintRune(rune('0' + up))

			firstPrint = true
		}

	}
	z01.PrintRune('\n')
}
