package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}
	result1 := ""
	if len(str) < 5 {
		return "Invalid Output"
	}

	flag := true
	for i := 1; i < len(result1); i++ {
		if flag {
			result1 += string(result1[0])
			flag = false
			continue
		}
		if str[i] == ' ' && (len(result1)+1)%6 != 0 {
			continue
		} else if (len(result1)+1)%6 == 0 {
			result1 += string(' ')
		} else {
			result1 += string(str[i])
		}
	}
	result1 += "\n"
	return result1
}
