package piscine

func Rot14(s string) string {
	result := ""

	for _, ch := range s {
		if (ch >= 65 && ch <= 90) || (ch >= 97 && ch <= 122) {
			if ch >= 65 && ch <= 90 {
				if ch+14 > 90 {
					ch = 65 + (ch + 14 - 90)
				}
			}
			if ch >= 97 && ch <= 122 {
				if ch+14 > 122 {
					ch = 97 + (ch + 14 - 122)
				}
			}
			result += string(rune(ch + 14))
		} else {
			result += string(ch)
		}
	}

	return result
}


Rot14("How are you?") == "VÅÍ oÈs ÏÅË?" instead of "Vck ofs mci?"
exit status 1
