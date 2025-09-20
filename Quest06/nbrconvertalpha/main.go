package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	BaseNumber := 96
	BaseIndex := 1
	flagNumber := true
	isNegative := false
	if len(os.Args) > 1 {
		if os.Args[1] == "--upper" {
			BaseNumber = 64
			BaseIndex = 2
		}

		for i := BaseIndex; i < len(os.Args); i++ {

			for index, character := range os.Args[i] {
				if (character < 48 || character > 57) && flagNumber && (index != 0 && character != 45) {
					flagNumber = false
				} else if index == 0 && character == 45 {
					isNegative = true
				}
			}

			if !flagNumber {
				z01.PrintRune(' ')
			} else {
				power := 0
				result := 0

				for j := len(os.Args[i]) - 1; j >= 0; j-- {
					number := (int(os.Args[i][j] - '0'))

					if power > 0 {
						power *= 10
						number *= power
					} else {
						power = 1
					}
					result += number
				}

				if isNegative {
					result *= -1
				}

				if result < 0 || result > 26 {
					z01.PrintRune(' ')
				} else {
					z01.PrintRune(rune(BaseNumber + result))
				}
			}
		}
		z01.PrintRune('\n')
	}
}
