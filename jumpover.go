package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	if len(str) < 3 {
		z01.PrintRune('\n')
		return ""
	}
	for index, ch := range str {
		if index%3 == 0 && index != 0 {
			z01.PrintRune(ch)
		}
	}
	z01.PrintRune('\n')
	return ""
}
