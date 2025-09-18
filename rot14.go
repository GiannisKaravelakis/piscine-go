package piscine

func Rot14(s string) string {
	result := ""

	for _, ch := range s {
		result += string(rune(ch - 14))
	}

	return result
}
