package piscine

func Capitalize(s string) string {
	resultString := ""

	for index, character := range s {
		if index == 0 && IsAlpha(string(character)) && IsLower(string(character)) {
			resultString += ToUpper(string(character))
		} else if index != 0 {
			if IsAlpha(string(character)) && !IsAlpha(string(s[index-1])) && IsLower(string(character)) {
				resultString += ToUpper(string(character))
			} else if IsAlpha(string(character)) && IsAlpha(string(s[index-1])) && IsUpper(string(character)) {
				resultString += ToLower(string(character))
			} else {
				resultString += string(character)
			}
		} else {
			resultString += string(character)
		}
	}

	return resultString
}
