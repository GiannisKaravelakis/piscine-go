package piscine

func IsNumeric(s string) bool {
	for _, character := range s {
		if character < 48 || character > 57 {
			return false
		}
	}

	return true
}
