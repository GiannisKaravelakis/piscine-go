package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	oneTime := true

	for _, argument := range a {
		for _, character := range argument {
			if character == ' ' && oneTime {
				SplitWhiteSpaces(argument)
				oneTime = false
			}
		}
		if oneTime {
			for _, character := range argument {
				z01.PrintRune(character)
			}
		} else {
			oneTime = true
		}
	}
}
