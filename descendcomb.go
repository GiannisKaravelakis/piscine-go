package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	firstPrint := false
	for i := 99; i >= 1; i-- {
		for j := 98; j >= 0; j-- {
			if i > j && i != j {
				if firstPrint {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}

				dec := i / 10
				up := i % 10
				dec2 := j / 10
				up2 := j % 10
				z01.PrintRune(rune(dec + '0'))
				z01.PrintRune(rune(up + '0'))
				z01.PrintRune(' ')
				z01.PrintRune(rune(dec2 + '0'))
				z01.PrintRune(rune(up2 + '0'))

				firstPrint = true
			}
		}
	}
}
