package piscine

import "github.com/01-edu/z01"

type Values struct {
	Value     int
	Character rune
}

func PrintNbrBase(nbr int, base string) {
	CharTable := [][]int
	BaseType := len(base)
	Negative := false
	Balance := nbr
	PositionResult :=0
	counter := 0
	power := 1

	if nbr < 0 {
		Negative = true
		nbr *= -1
	}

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
			for j := i + 1; j < len(base)-1; j++ {
				if base[i] == base[j] {
					z01.PrintRune('N')
					z01.PrintRune('V')
					return
				}
			}
		}

		newCharLine := (i, )//Values{i, rune(base[i])}
		CharTable = append(CharTable, newCharLine)
		CharTable = append(CharTable, newCharLine)
	}

	for Balance != 0 {
		for Balance - PositionResult > 0{

		}
	}
}
