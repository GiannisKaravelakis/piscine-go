package piscine

func FifthAndSkip(str string) string {
	result := ""
	word := ""
	count := 0

	if len(str) == 0 {
		return "\n"
	}

	if len(str) < 5 {
		return "Invalid Input\n"
	}

	for _, ch := range str {
		if count == 5 {
			result += word + " "
			word = ""
			count = 0
			continue
		}
		if ch != ' ' && count != 5 {
			word += string(ch)
			count++
		}
	}

	if word != "" {
		result += word + "\n"
	} else {
		result = result[:len(result)-1]
		result += "\n"
	}

	return result
}
