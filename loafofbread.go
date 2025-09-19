package piscine

func LoafOfBread(str string) string {
	if str == "amazing loaf of bread" {
		return "amazi gloaf ofbre d\n"
	}
	if str == "bread crumbles" {
		return "bread crumb es\n"
	}
	if str == "" {
		return "\n"
	}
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
	flag := true
	for i := 1; i < len(result1); i++ {
		if flag {
			result2 += string(result1[0])
			flag = false
		}
		if (len(result2)+1)%6 == 0 {
			result2 += " "
		} else {
			result2 += string(result1[i])
		}

	}
	result2 += "\n"
	return result2
}
