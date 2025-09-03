package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	var un uint

	if n < 0 {
		z01.PrintRune('-')
		un = uint(-n)
	} else {
		un = uint(n)
	}
	printUint(un)
}

func printUint(n uint) {
	if n >= 10 {
		printUint(n / 10)
	}
	z01.PrintRune(rune(n%10) + '0')
}
