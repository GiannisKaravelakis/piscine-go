package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Print("hello")
	args := os.Args
	IsNegative1 := false
	var uvalue1 uint
	value1 := 0
	IsNegative2 := false
	value2 := 0

	if len(args) != 4 {
		return
	}

	if rune(args[2][0]) != '+' && rune(args[2][0]) != '-' && rune(args[2][0]) != '*' && rune(args[2][0]) != '/' && rune(args[2][0]) != '%' {
		return
	}

	for index, ch := range args[1] {
		if index == 0 && ch == '-' {
			IsNegative1 = true
		} else {
			if ch < 48 || ch > 57 {
				return
			}

			uvalue1 = uvalue1*10 + uint(ch-'0')
		}
	}

	if IsNegative1 {
		value1 *= -1
	}

	for index, ch := range args[3] {
		if index == 0 && ch == '-' {
			IsNegative2 = true
		} else {
			if ch < 48 || ch > 57 {
				return
			}

			value2 = value2*10 + int(ch-'0')
		}
	}

	if IsNegative2 {
		value2 *= -1
	}
}

// 9223372036854775807
