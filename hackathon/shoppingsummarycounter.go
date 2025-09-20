package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	slice := []string{}
	word := ""
	for _, ch := range str {
		if ch == ' ' {
			slice = append(slice, word)
			word = ""
		} else {
			word += string(ch)
		}
	}
	slice = append(slice, word)

	result := make(map[string]int)
	for _, word := range slice {
		result[word] += 1
	}

	return result
}
