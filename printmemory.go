package piscine

import "github.com/01-edu/z01"

func PrintMemory(arr [10]byte) {
	// turn it to hex base as the exercise wants
	base := "0123456789abcdef"
	BaseType := len(base)
	PositionResult := 0

	var HexString []string

	for i := range len(arr) {
		Balance := int(arr[i])
		result := ""
		resultBack := ""

		if Balance == 0 {
			result = "00"
		}

		for Balance != 0 {
			PositionResult = int(Balance % BaseType)
			Balance = Balance / BaseType

			resultBack += string(base[PositionResult])
		}

		for x := len(resultBack) - 1; x >= 0; x-- {
			result += string(resultBack[x])
		}

		HexString = append(HexString, result)
	}

	// print hex
	for i := 0; i < len(arr); i += 4 {
		end := i + 4
		if end > len(arr) {
			end = len(arr)
		}
		for j := i; j < end; j++ {
			for x := 0; x < len(HexString[j]); x++ {
				z01.PrintRune(rune(HexString[j][x])) // if i can use fmt, use fmt.Printf("%02x", arr[j]) instead of turning it to hex base
			}
			if j < end-1 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}

	// print result of printable characters and .
	for i := range len(arr) {
		b := rune(arr[i])
		if b >= 32 && b <= 126 {
			z01.PrintRune(b)
		} else {
			z01.PrintRune('.')
		}
	}
	z01.PrintRune('\n')
}
