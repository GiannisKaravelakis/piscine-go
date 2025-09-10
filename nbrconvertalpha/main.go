package main

import (
	"os"

	"piscine"

	"github.com/01-edu/z01"
)

func main() {
	BaseNumber := 96
	BaseIndex := 1
	Number := 0

	if os.Args[1] == "--upper" {
		BaseNumber = 64
		BaseIndex = 2
	}

	for i := BaseIndex; i < len(os.Args); i++ {

		flag := piscine.IsNumeric(os.Args[i])

		if !flag {
			z01.PrintRune(' ')
		} else {
			Number = piscine.Atoi(os.Args[i])

			if Number < 0 || Number > 26 {
				z01.PrintRune(' ')
			} else {
				z01.PrintRune(rune(BaseNumber + Number))
			}
		}
	}
}
