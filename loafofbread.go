package piscine

func LoafOfBread(str string) string {
	result1 := ""
	if len(str) < 5 {
		return "Invalid Output"
	}
	for _, ch := range str {
		if ch != ' ' {
			result1 += string(ch)
		}
	}
	result2 := ""
	for i, ch := range result1 {
		if i+1%6 == 0 && i != 0 {
			result2 += " "
		} else {
			result2 += string(ch)
		}
	}
	result2 += "\n"
	return result2
}
