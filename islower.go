package piscine

func IsLower(s string) bool {
	for _, character := range s {
		if character < 97 || character > 122 {
			return false
		}
	}

	return true
}
