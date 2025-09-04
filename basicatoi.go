package piscine

func BasicAtoi(s string) int {
	c := StrLen(s) - 1

	srune := []rune(s)
	res := ""

	for i := c; i >= 0; i-- {
		res += string(srune[i])
	}

	power := 1
	result := 0
	srune = []rune(res)

	for i := 0; i <= c; i++ {
		number := (int(srune[i] - '0'))

		if i > 0 {
			for j := 0; j < i; j++ {
				power *= 10
				number *= power
			}
		}

		result += number
	}

	return result
}
