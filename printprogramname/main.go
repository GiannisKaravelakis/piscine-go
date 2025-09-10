package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	safekeep := 0

	for index, letter := range os.Args[0] {
		if letter == 47 || letter == 92 {
			safekeep = index + 1
		}
	}

	for _, character := range os.Args[0][safekeep:] {
		z01.PrintRune(rune(character))
	}
	z01.PrintRune('\n')
}
