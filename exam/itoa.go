package piscine

func Itoa(n int) string {
	reverseResult := ""
	result := ""
	var uintn uint

	if n == 0 {
		return "0"
	}

	if n < 0 {
		result += "-"
		uintn = uint(-n)
	} else {
		uintn = uint(n)
	}

	for uintn != 0 {
		reverseResult += string(rune(uintn%10) + '0')
		uintn /= 10
	}

	for i := len(reverseResult) - 1; i >= 0; i-- {
		result += string(reverseResult[i])
	}

	return result
}
