package piscine

func StrRev(s string) string {
	c := StrLen(s) - 1

	srune := []rune(s)
	res := ""

	for i := c; i >= 0; i-- {
		res += string(srune[i])
	}

	result := string(res)

	return result
}
