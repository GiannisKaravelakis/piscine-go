package piscine

func LastRune(s string) rune {
	srunes := []rune(s)

	for index, character := range srunes {
		if index == len(srunes) {
			return character
		}
	}

	return 0
}
