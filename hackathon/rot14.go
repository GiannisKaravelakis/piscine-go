package piscine

func Rot14(s string) string {
	result := ""

	for _, ch := range s {
		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') {
			if ch >= 'A' && ch <= 'L' {
				ch = ch + 14
			} else if ch > 'L' && ch <= 'Z' {
				ch = ch - 12
			} else if ch >= 'a' && ch <= 'l' {
				ch = ch + 14
			} else if ch > 'l' && ch <= 'z' {
				ch = ch - 12
			}
			result += string(ch)
		} else {
			result += string(ch)
		}
	}

	return result
}
