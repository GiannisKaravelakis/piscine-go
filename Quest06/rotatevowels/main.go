package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	containsVolew := false
	var resultRunes []rune
	var vowelRune []rune

	if len(os.Args) < 2 {
		z01.PrintRune('\n')
		return
	}
	// inserts in a slice all the characters of all arguments and into another slice all the vowels found
	for i := 1; i < len(os.Args); i++ {
		for _, character := range os.Args[i] {
			resultRunes = append(resultRunes, character)

			if IsVowel(character) {
				containsVolew = true
				vowelRune = append(vowelRune, character)
			}
		}
		if i < len(os.Args)-1 {
			resultRunes = append(resultRunes, ' ')
		}
	}

	numberOfVowels := len(vowelRune) - 1
	// if the arguments contain vowels then mirror them by using the second slice or print the result
	if containsVolew {
		for index, resultChar := range resultRunes {
			if IsVowel(resultChar) {
				resultRunes[index] = vowelRune[numberOfVowels]
				numberOfVowels--
			}

			z01.PrintRune(resultRunes[index])
		}
	} else {
		for _, resultChar := range resultRunes {
			z01.PrintRune(resultChar)
		}
	}

	z01.PrintRune('\n')
}

// func to view if a rune is a vowel or not
func IsVowel(n rune) bool {
	if n == 'A' || n == 'E' || n == 'I' || n == 'O' || n == 'U' || n == 'a' || n == 'e' || n == 'i' || n == 'o' || n == 'u' {
		return true
	}

	return false
}
