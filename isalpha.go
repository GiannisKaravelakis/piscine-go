package piscine

func IsAlpha(s string) bool {
	for _, character := range s {
		if (character < 48 || (character > 57 && character < 65) || (character > 91 && character < 97) || character > 123) && s != "" {
			return false
		}
	}

	return true
}
