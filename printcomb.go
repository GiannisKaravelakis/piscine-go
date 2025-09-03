package PrintComb

import "github.com/01-edu/z01"

func PrintComb() {
	for i := 100; i < 1000; i++ {

		var hun int = i / 100
		var up int = i % 100
		var dec int = up / 10
		up = up % 10

		if hun < dec; dec < up {
			z01.PrintRune(hun)
			z01.PrintRune(dec)
			z01.PrintRune(up)
		}

		z01.PrintRune(' ')
		z01.PrintRune(',')
	}
	z01.PrintRune('\n')
}
