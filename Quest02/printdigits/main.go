package main

import "github.com/01-edu/z01"

func main() {
	var theRunes string = "0123456789"

	for i := 0; i <= 9; i++ {
		z01.PrintRune(rune(theRunes[i]))
	}

	z01.PrintRune('\n')
}
