package main

import "os"

func main() {
	args := os.Args
	IsNegative1 := false
	// var uvalue1 uint
	value1 := 0
	IsNegative2 := false
	value2 := 0
	result := 0
	PrintError := ""

	if len(args) != 4 {
		return
	}

	if rune(args[2][0]) != '+' && rune(args[2][0]) != '-' && rune(args[2][0]) != '*' && rune(args[2][0]) != '/' && rune(args[2][0]) != '%' {
		return
	}

	if rune(args[2][0]) == '/' && args[3] == "0" {
		PrintError = "No division by 0\n"
		os.Stdout.Write([]byte(PrintError))
		return
	} else if rune(args[2][0]) == '%' && args[3] == "0" {
		PrintError = "No modulo by 0\n"
		os.Stdout.Write([]byte(PrintError))
		return
	}

	for index, ch := range args[1] {
		if index == 0 && ch == '-' {
			IsNegative1 = true
		} else {
			if ch < 48 || ch > 57 {
				return
			}

			value1 = value1*10 + int(ch-'0')
		}
	}

	if value1 < 0 {
		return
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

	if value2 < 0 {
		return
	}

	if IsNegative2 {
		value2 *= -1
	}

	if rune(args[2][0]) == '+' {
		result = value1 + value2
	} else if rune(args[2][0]) == '-' {
		result = value1 - value2
	} else if rune(args[2][0]) == '*' {
		result = value1 * value2
	} else if rune(args[2][0]) == '/' {
		result = value1 / value2
	} else if rune(args[2][0]) == '%' {
		result = value1 % value2
	}

	if rune(args[2][0]) == '*' {
		if value1 >= value2 && result < value1 && IsNegative1 == IsNegative2 {
			return
		} else if value1 < value2 && result < value2 && IsNegative1 == IsNegative2 {
			return
		}
	}

	balance := 0
	ReversePrint := ""
	Print := ""

	if result < 0 {
		Print += "-"
		result *= -1
	}

	if result == 0 {
		Print = "0"
	} else {
		for result != 0 {
			balance = result % 10
			ReversePrint += string(rune(balance) + '0')
			result /= 10
		}

		for i := len(ReversePrint) - 1; i >= 0; i-- {
			Print += string(ReversePrint[i])
		}
	}

	for j, ch := range Print {
		if j == 0 && ch == '-' {
			continue
		} else if ch < 48 || ch > 57 {
			return
		}
	}

	Print += "\n"

	os.Stdout.Write([]byte(Print))
}
