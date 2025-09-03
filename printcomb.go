package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := 0; i < 1000; i++ {

		hun := i / 100
		up := i % 100
		dec := up / 10
		up = up % 10

		if hun < dec && dec < up {
			z01.PrintRune(rune('0' + hun))
			z01.PrintRune(rune('0' + dec))
			z01.PrintRune(rune('0' + up))
			if i != 789 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}

	}
	z01.PrintRune('\n')
}
