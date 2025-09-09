package piscine

func Join(strs []string, sep string) string {
	result := ""
	first := true

	for _, word := range strs {
		if first {
			result += sep + word
			first = false
		} else {
			result += sep + word
		}
	}

	return result
}
