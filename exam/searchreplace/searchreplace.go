package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 4 {
		return
	}
	arg := os.Args[1]
	chCheck := ' '
	chReplace := ' '

	for i, ch := range os.Args[2] {
		if i == 0 {
			chCheck = ch
		}
	}

	for i, ch := range os.Args[3] {
		if i == 0 {
			chReplace = ch
		}
	}

	for _, ch := range arg {
		if ch == chCheck {
			z01.PrintRune(chReplace)
		} else {
			z01.PrintRune(ch)
		}
	}
	z01.PrintRune('\n')
}
