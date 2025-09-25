package piscine

func CountAlpha(s string) int {
	result := 0
	for _, ch := range s {
		if (ch > 64 && ch < 90) || (ch > 96 && ch < 123) {
			result++
		}
	}
	return result
}
