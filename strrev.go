package piscine

func StrRev(s string) string {
	c := StrLen(s) - 1

	srune := []rune(s)
	var res rune

	for i := c; i >= 0; i-- {
		res = res + srune[i]
	}

	result := string(res)

	return result
}
