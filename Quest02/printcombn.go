package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}

	var comb func(start int, depth int, arr []rune)
	comb = func(start int, depth int, arr []rune) {
		if depth == n {
			for _, r := range arr {
				z01.PrintRune(r)
			}
			if arr[0] != rune(10-n)+'0' { // check if it is not the last combination
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			return
		}

		for i := start; i <= 10-(n-depth); i++ {
			comb(i+1, depth+1, append(arr, rune(i+'0')))
		}
	}

	comb(0, 0, []rune{})

	z01.PrintRune('\n')
}
