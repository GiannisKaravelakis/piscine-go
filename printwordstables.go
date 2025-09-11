package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	for _, argument := range a {
		for _, character := range argument {
			z01.PrintRune(character)
		}
		z01.PrintRune('\n')
	}
}
