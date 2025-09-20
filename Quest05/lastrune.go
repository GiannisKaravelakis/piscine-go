package piscine

func LastRune(s string) rune {
	srunes := []rune(s)
	counter := 0
	for range srunes {
		counter++
	}

	return srunes[counter-1]
}
