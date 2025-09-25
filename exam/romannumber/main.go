package main

import (
	"fmt"
	"os"
)

type romanDigit struct {
	Value       int
	Symbol      string
	Calculation string
}

func main() {
	numeralMap := []romanDigit{
		{1000, "M", "M"},
		{900, "CM", "(M-C)"},
		{500, "D", "D"},
		{400, "CD", "(D-C)"},
		{100, "C", "C"},
		{90, "XC", "(C-X)"},
		{50, "L", "L"},
		{40, "XL", "(L-X)"},
		{10, "X", "X"},
		{9, "IX", "(X-I)"},
		{5, "V", "V"},
		{4, "IV", "(V-I)"},
		{1, "I", "I"},
	}

	if len(os.Args) != 2 {
		fmt.Println("ERROR: cannot convert to roman digit")
		return
	}

	arg := os.Args[1]
	number := 0

	for i := range len(arg) {
		if rune(arg[i]) < 48 || rune(arg[i]) > 57 {
			fmt.Println("ERROR: cannot convert to roman digit")
			return
		}
		number = number*10 + int(rune(arg[i])-'0')
	}

	if number >= 4000 {
		fmt.Println("ERROR: cannot convert to roman digit")
		return
	}

	var romanResult string
	var calcResult string
	first := true

	for _, digit := range numeralMap {
		for number >= digit.Value {
			number -= digit.Value
			romanResult += digit.Symbol
			if first {
				calcResult += digit.Calculation
				first = false
			} else {
				calcResult += "+" + digit.Calculation
			}
		}
	}

	fmt.Println(calcResult)
	fmt.Println(romanResult)
}
