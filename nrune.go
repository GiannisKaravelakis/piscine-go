package piscine

func NRune(s string, n int) rune {
	srunes := []rune(s)

	for index, character := range srunes {
		if index+1 == n {
			return character
		}
	}

	return 0
}
