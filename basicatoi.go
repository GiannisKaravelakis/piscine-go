package piscine

func BasicAtoi(s string) int {
	c := StrLen(s) - 1

	srune := []rune(s)
	res := ""

	for i := c; i >= 0; i-- {
		res += string(srune[i])
	}

	result := 0

	for i := 0; i <= c; i++ {
		result += int(res[i]) * (10 ^ i)
	}

	return result
}
