package piscine

import "github.com/01-edu/z01"

func Rot14(s string) string {
	for _, ch := range s {
		z01.PrintRune(rune(ch - 14))
	}

	return "\n"
}
