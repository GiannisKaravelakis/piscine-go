package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	//	length := 0
	//	if n == 0 {
	//        length++
	//    }
	//
	//    if n < 0 {
	//        n = -n
	//		length++
	//    }
	//    for n > 0 {
	//        n /= 10
	//        length++
	//    }
	//
	//
	//	for i := 0; i < length; i++ {
	//		z01.PrintRune(n[i])
	//	}
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	var digits []rune
	for n > 0 {
		digit := rune('0' + n%10)
		digits = append(digits, digit)
		n /= 10
	}

	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}
