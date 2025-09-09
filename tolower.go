package piscine

func ToLower(s string) string {
	result := ""

	for _, character := range s {
		if character >= 65 && character <= 90 {
			result += string(character + 32)
		} else {
			result += string(character)
		}
	}

	return result
}
