package piscine

func LastRune(s string) rune {
	for index, character := range s {
		if index == len(s) {
			return character
		}
	}

	return 0
}
