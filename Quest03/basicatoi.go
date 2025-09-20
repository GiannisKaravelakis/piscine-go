package piscine

func BasicAtoi(s string) int {
	c := StrLen(s) - 1

	power := 0
	result := 0
	srune := []rune(s)

	for i := c; i >= 0; i-- {
		number := (int(srune[i] - '0'))

		if power > 0 {
			power *= 10
			number *= power
		} else {
			power = 1
		}

		result += number
	}

	return result
}
