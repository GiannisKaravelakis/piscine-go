package piscine

func ToUpper(s string) string {
	result := ""

	for _, character := range s {
		if character >= 97 && character <= 122 {
			result += string(character - 32)
		} else {
			result += string(character)
		}
	}

	return result
}
