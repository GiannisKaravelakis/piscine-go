package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	IntTable := SplitNumber(n)
	if n >= 0 {
		for i := 0; i < len(IntTable)-1; i++ {
			for j := 0; j < len(IntTable)-i-1; j++ {
				if IntTable[j] > IntTable[j+1] {
					IntTable[j], IntTable[j+1] = IntTable[j+1], IntTable[j]
				}
			}
		}

		for _, number := range IntTable {
			z01.PrintRune(rune(number + '0'))
		}
	}
}

func SplitNumber(n int) []int {
	var IntTable []int

	if n/10 > 0 {
		IntTable = SplitNumber(n / 10)
	}

	IntTable = append(IntTable, n%10)

	return IntTable
}
