package piscine

func CountChar(str string, c rune) int {
	if len(str) < 1 {
		return 0
	}

	count := 0

	for _, ch := range str {
		if ch == c {
			count++
		}
	}

	return count
}
