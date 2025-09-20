package piscine

func JumpOver(str string) string {
	result := ""
	if len(str) < 3 {
		return "\n"
	}
	for index, ch := range str {
		if (index+1)%3 == 0 && index != 0 {
			result += string(ch)
		}
	}
	result += "\n"
	return result
}
