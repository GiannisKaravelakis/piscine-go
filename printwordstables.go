package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	oneTime := true

	for _, argument := range a {
		for _, character := range argument {
			if character == ' ' && oneTime {
				resultTable := SplitWhiteSpaces(argument)
				for _, word := range resultTable {
					for _, letter := range word {
						z01.PrintRune(letter)
					}
					z01.PrintRune('\n')
				}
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
		z01.PrintRune('\n')
	}
}
