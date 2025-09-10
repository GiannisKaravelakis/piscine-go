package piscine

import (
	"github.com/01-edu/z01"
)

func PrintNbrBase(nbr int, base string) {
	Negative := false
	var Balance uint

	if nbr < 0 {
		Negative = true
		Balance = uint(-nbr)
	} else {
		Balance = uint(nbr)
	}

	BaseType := uint(len(base))
	PositionResult := 0
	resultBack := ""

	if len(base) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	for i := 0; i < len(base)-1; i++ {
		if base[i] == 43 || base[i] == 45 {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		} else {
			for j := i + 1; j <= len(base)-1; j++ {
				if base[i] == base[j] {
					z01.PrintRune('N')
					z01.PrintRune('V')
					return
				}
			}
		}
	}

	for Balance != 0 {
		PositionResult = int(Balance % BaseType)
		Balance = Balance / BaseType

		resultBack += string(base[PositionResult])
	}

	if Negative {
		z01.PrintRune('-')
	}

	for x := len(resultBack) - 1; x >= 0; x-- {
		z01.PrintRune(rune(resultBack[x]))
	}
}

/*package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
if !isValid(base) {
z01.PrintRune('N')
z01.PrintRune('V')
return
}

baseLen := len([]rune(base))

if nbr == 0 {
	z01.PrintRune([]rune(base)[0])
	return
}

if nbr < 0 {
	z01.PrintRune('-')
	nbr = -nbr
}

var digits []rune

for nbr > 0 {
	remainder := nbr % baseLen
	digits = append(digits, rune(base[remainder]))
	nbr = nbr / baseLen
}

for i := len(digits) - 1; i >= 0; i-- {
	z01.PrintRune(digits[i])
}

}

func isValid(base string) bool {
if len(base) < 2 {
return false
}

baseRune := []rune(base)

for i := 0; i < len(baseRune); i++ {
	if baseRune[i] == '-' || baseRune[i] == '+' {
		return false
	}
}

seen := make(map[rune]bool)

for _, r := range base {
	if seen[r] {
		return false
	}
	seen[r] = true
}

return true

}*/
