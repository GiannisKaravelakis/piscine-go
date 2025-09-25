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

	println(calcResult)
	println(romanResult)
	/*
	   const reverseSortedPairs = Object.entries(numeralMap).sort(([, valueA], [, valueB]) => valueB - valueA);
	   const mathHistory = [];

	   	for remainingValue > 0 {
	   	    for (const [symbol, value] of reverseSortedPairs) {
	   	        const isPowerOfTen = Math.log10(value) % 1 === 0;
	   	        const negatingValue = isPowerOfTen ? value / 10 : value / 5;
	   	        const valueWithNegative = value - negatingValue;
	   	        const negatingSymbol = reverseSortedPairs.find(([, value]) => value === negatingValue)?.[0];
	   	        if (remainingValue >= value) {
	   	            remainingValue -= value;
	   	            mathHistory.push(symbol);
	   	        } else if (remainingValue >= valueWithNegative && negatingSymbol) {
	   	            remainingValue -= valueWithNegative;
	   	            mathHistory.push(negatingSymbol + symbol);
	   	        }
	   	    }
	   	}

	   return mathHistory;
	*/
}
