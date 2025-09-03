package PrintComb

import (
	"github.com/01-edu/z01"
)

func PrintComb() {
	for i := 100; i < 1000; i++ {

		hun := i / 100
		up := i % 100
		dec := up / 10
		up = up % 10

		if hun < dec && dec < up {
			z01.PrintRune(rune(hun))
			z01.PrintRune(rune(dec))
			z01.PrintRune(rune(up))
		}

		z01.PrintRune(' ')
		z01.PrintRune(',')
	}
	z01.PrintRune('\n')
}
