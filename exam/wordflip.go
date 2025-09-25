package piscine

func WordFlip(str string) string {
	if len(str) == 0 {
		return "Invalid Output\n"
	}

	result := ""
	var wordSlice []string
	word := ""

	for _, ch := range str {
		if ch != ' ' {
			word += string(ch)
		} else if word != "" {
			wordSlice = append(wordSlice, word)
			word = ""
		}
	}
	if word != "" {
		wordSlice = append(wordSlice, word)
	}

	if len(wordSlice) == 0 {
		return "\n"
	}

	for i := len(wordSlice) - 1; i >= 0; i-- {
		if i != 0 {
			result += wordSlice[i] + " "
		} else {
			result += wordSlice[i] + "\n"
		}
	}

	return result
}
