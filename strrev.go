package piscine

func StrRev(s string) string {
	c := StrLen(s) - 1

	srune := []byte(s)
	var res byte

	for i := c; i >= 0; i-- {
		res = res + srune[i]
	}

	result := string(res)

	return result
}
