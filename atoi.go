package piscine

func Atoi(s string) int {
	c := StrLen(s) - 1

	power := 0
	result := 0
	srune := []rune(s)

	for i := c; i >= 0; i-- {
		if srune[i] >= 48 && int(srune[i]) <= 57 {
			number := (int(srune[i] - '0'))

			if power > 0 {
				power *= 10
				number *= power
			} else {
				power = 1
			}

			result += number
		} else if srune[i] == 45 && i == 0 {
			result *= -1
		} else if srune[i] == 43 && i == 0 {
			result *= 1
		} else {
			return 0
		}
	}

	return result
}
